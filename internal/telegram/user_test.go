package telegram

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/crypto"
	"github.com/gotd/td/rpc"
	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	"github.com/bdumitrua/application-tracker-go/internal/mailing"
)

// server answers the requests of the library without a network.
type server struct {
	requests []bin.Encoder
	answer   func(request bin.Encoder) (bin.Encoder, error)
}

func (s *server) Invoke(_ context.Context, input bin.Encoder, output bin.Decoder) error {
	s.requests = append(s.requests, input)
	answer, err := s.answer(input)
	if err != nil {
		return err
	}
	var wire bin.Buffer
	if err := answer.Encode(&wire); err != nil {
		return err
	}
	return output.Decode(&wire)
}

func usersOf(t *testing.T, answer func(request bin.Encoder) (bin.Encoder, error)) (*Users, *server) {
	t.Helper()
	u, err := NewUsers(1, "hash", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fake := &server{answer: answer}
	u.connect = func(ctx context.Context, _ int64, work func(ctx context.Context, api *tg.Client) error) error {
		return work(ctx, tg.NewClient(fake))
	}
	return u, fake
}

// allow and ignore let a post go and forget its ids.
func allow(mailing.Before) error { return nil }

func ignore([]int) error { return nil }

func dialogsPage() *tg.MessagesDialogs {
	admin := &tg.Channel{ID: 3, AccessHash: 33, Title: "Свой канал", Broadcast: true, Photo: &tg.ChatPhotoEmpty{}}
	admin.SetAdminRights(tg.ChatAdminRights{PostMessages: true})
	admin.SetUsernames([]tg.Username{{Username: "old"}, {Username: "own", Active: true}})
	silent := &tg.Channel{ID: 5, AccessHash: 55, Title: "Только чтение", Megagroup: true, Photo: &tg.ChatPhotoEmpty{}}
	silent.SetDefaultBannedRights(tg.ChatBannedRights{SendMessages: true})
	forum := &tg.Channel{ID: 1234567890, AccessHash: 12, Title: "Форум", Megagroup: true, Forum: true, Photo: &tg.ChatPhotoEmpty{}}
	dialog := func(peer tg.PeerClass, top int) tg.DialogClass { return &tg.Dialog{Peer: peer, TopMessage: top} }
	return &tg.MessagesDialogs{
		Dialogs: []tg.DialogClass{
			dialog(&tg.PeerChat{ChatID: 7}, 6), dialog(&tg.PeerChannel{ChannelID: 1234567890}, 9), dialog(&tg.PeerChannel{ChannelID: 4}, 3),
			dialog(&tg.PeerChannel{ChannelID: 3}, 2), dialog(&tg.PeerChannel{ChannelID: 5}, 2), dialog(&tg.PeerUser{UserID: 8}, 5),
		},
		Chats: []tg.ChatClass{
			&tg.Chat{ID: 7, Title: "Группа", Photo: &tg.ChatPhotoEmpty{}}, forum, admin, silent,
			&tg.Channel{ID: 4, AccessHash: 44, Title: "Чужой канал", Broadcast: true, Photo: &tg.ChatPhotoEmpty{}},
		},
		Messages: []tg.MessageClass{&tg.Message{ID: 5, PeerID: &tg.PeerUser{UserID: 8}, Date: 100}},
		Users:    []tg.UserClass{&tg.User{ID: 8, AccessHash: 88}},
	}
}

func TestMAIL_9_DialogsKeepTheOrderAndDropReadOnlyChats(t *testing.T) {
	page := dialogsPage()
	u, fake := usersOf(t, func(request bin.Encoder) (bin.Encoder, error) {
		if request.(*tg.MessagesGetDialogsRequest).OffsetID != 0 {
			return &tg.MessagesDialogsSlice{}, nil
		}
		return &tg.MessagesDialogsSlice{Count: 200, Dialogs: page.Dialogs, Chats: page.Chats, Messages: page.Messages, Users: page.Users}, nil
	})
	found, err := u.Dialogs(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, one := range found {
		name := ""
		if one.Username != nil {
			name = *one.Username
		}
		got = append(got, fmt.Sprint(one.PeerID, " ", one.Title, " ", one.Type, " ", name))
	}
	if want := []string{"-7 Группа group ", "-1001234567890 Форум forum ", "-1000000000003 Свой канал channel own"}; !slices.Equal(got, want) {
		t.Fatalf("dialogs = %q, want %q", got, want)
	}
	next := fake.requests[1].(*tg.MessagesGetDialogsRequest)
	if peer, ok := next.OffsetPeer.(*tg.InputPeerUser); !ok || peer.AccessHash != 88 || next.OffsetDate != 100 || next.OffsetID != 5 {
		t.Fatalf("next page = %v", next)
	}
	if info, err := u.root.Stat(hashesName(1)); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the file of the chats = %v, %v, want only for its owner", info, err)
	}
}

func TestMAIL_9_TopicsAreTheOpenOnes(t *testing.T) {
	topic := func(id int, title string, isClosed bool) *tg.ForumTopic {
		return &tg.ForumTopic{ID: id, Title: title, Closed: isClosed, TopMessage: id, Peer: &tg.PeerChat{}, FromID: &tg.PeerUser{}}
	}
	u, _ := usersOf(t, func(request bin.Encoder) (bin.Encoder, error) {
		if _, ok := request.(*tg.MessagesGetDialogsRequest); ok {
			return dialogsPage(), nil
		}
		return &tg.MessagesForumTopics{Count: 3, Topics: []tg.ForumTopicClass{
			topic(1, "Общее", false), topic(4, "Закрытая", true), topic(9, "Вакансии", false),
		}}, nil
	})
	found, err := u.Topics(context.Background(), 1, -1001234567890)
	if err != nil || fmt.Sprint(found) != "[{1 Общее} {9 Вакансии}]" {
		t.Fatalf("topics = %v, %v", found, err)
	}
	_, err = u.Topics(context.Background(), 1, -1000000000999)
	var refused *mailing.TelegramError
	if !errors.As(err, &refused) || refused.Code != "PEER_ID_INVALID" {
		t.Fatalf("an unknown chat = %v", err)
	}
}

func TestMAIL_6_ATextAndAnAlbumOfDocumentsGoToATopic(t *testing.T) {
	u, fake := usersOf(t, func(request bin.Encoder) (bin.Encoder, error) {
		switch request := request.(type) {
		case *tg.MessagesGetDialogsRequest:
			return dialogsPage(), nil
		case *tg.UploadSaveFilePartRequest:
			return &tg.BoolTrue{}, nil
		case *tg.MessagesUploadMediaRequest:
			media := &tg.MessageMediaDocument{}
			media.SetDocument(&tg.Document{ID: 70, AccessHash: 7})
			return media, nil
		case *tg.MessagesSendMessageRequest:
			return &tg.Updates{Updates: []tg.UpdateClass{&tg.UpdateMessageID{ID: 101, RandomID: request.RandomID}}}, nil
		case *tg.MessagesSendMultiMediaRequest:
			return &tg.Updates{Updates: []tg.UpdateClass{
				&tg.UpdateMessageID{ID: 103, RandomID: request.MultiMedia[1].RandomID},
				&tg.UpdateMessageID{ID: 102, RandomID: request.MultiMedia[0].RandomID},
			}}, nil
		}
		return nil, fmt.Errorf("unexpected request %T", request)
	})
	file := func(name string) mailing.Attachment {
		return mailing.Attachment{Name: name, Size: 1, Content: strings.NewReader("x")}
	}
	var posted []int
	err := u.Send(context.Background(), 1, mailing.Target{PeerID: -1001234567890, TopicID: 9}, []mailing.Message{
		{Text: "Привет", Entities: []mailing.Entity{{Type: mailing.Bold, Length: 6}}},
		{Text: "Подпись", Files: []mailing.Attachment{file("a.pdf"), file("b")}},
	}, allow, func(ids []int) error { posted = append(posted, ids...); return nil })
	if err != nil || !slices.Equal(posted, []int{101, 102, 103}) {
		t.Fatalf("posted = %v, %v", posted, err)
	}
	album := fake.requests[len(fake.requests)-1].(*tg.MessagesSendMultiMediaRequest)
	text := fake.requests[len(fake.requests)-2].(*tg.MessagesSendMessageRequest)
	if _, ok := text.Entities[0].(*tg.MessageEntityBold); !ok || text.ReplyTo.(*tg.InputReplyToMessage).TopMsgID != 9 {
		t.Fatalf("text = %v", text)
	}
	if album.MultiMedia[0].Message != "" || album.MultiMedia[1].Message != "Подпись" || album.Peer.(*tg.InputPeerChannel).AccessHash != 12 {
		t.Fatalf("album = %v", album)
	}
}

func TestMAIL_18_MessagesAreDeletedInAChannelAndInAGroup(t *testing.T) {
	for peer, want := range map[int64]string{
		-1000000000003: "*tg.ChannelsDeleteMessagesRequest", -7: "*tg.MessagesDeleteMessagesRequest",
	} {
		u, fake := usersOf(t, func(request bin.Encoder) (bin.Encoder, error) {
			switch request.(type) {
			case *tg.MessagesGetDialogsRequest:
				return dialogsPage(), nil
			case *tg.MessagesSendMessageRequest:
				return &tg.Updates{}, nil
			}
			return &tg.MessagesAffectedMessages{}, nil
		})
		remove := func(chat mailing.Before) error { return chat.Delete(context.Background(), []int{5}) }
		if err := u.Send(context.Background(), 1, mailing.Target{PeerID: peer}, []mailing.Message{{Text: "Привет"}}, remove, ignore); err != nil {
			t.Fatal(err)
		}
		// The post goes out after the deletion
		last := len(fake.requests) - 1
		if got := fmt.Sprintf("%T %T", fake.requests[last-1], fake.requests[last]); got != want+" *tg.MessagesSendMessageRequest" {
			t.Fatalf("requests = %s", got)
		}
	}
}

func TestMAIL_31_AStopAfterTheUploadPostsNothing(t *testing.T) {
	u, fake := usersOf(t, func(request bin.Encoder) (bin.Encoder, error) {
		if _, ok := request.(*tg.UploadSaveFilePartRequest); ok {
			return &tg.BoolTrue{}, nil
		}
		return nil, fmt.Errorf("unexpected request %T", request)
	})
	file := mailing.Attachment{Name: "cv.txt", Size: 1, Content: strings.NewReader("x")}
	stop := errors.New("the mailing is paused")
	err := u.Send(context.Background(), 1, mailing.Target{IsSelf: true}, []mailing.Message{{Files: []mailing.Attachment{file}}},
		func(mailing.Before) error { return stop }, ignore)
	if !errors.Is(err, stop) || len(fake.requests) != 1 {
		t.Fatalf("error = %v after %d requests, want the stop after the upload", err, len(fake.requests))
	}
}

func TestMAIL_30_OnlyAnAnswerOfTelegramIsAFailedPost(t *testing.T) {
	for name, test := range map[string]struct {
		answer error
		want   string
	}{
		"a refusal":                          {tgerr.New(403, "CHAT_WRITE_FORBIDDEN"), "CHAT_WRITE_FORBIDDEN"},
		"the number is known already":        {tgerr.New(500, "RANDOM_ID_DUPLICATE"), mailing.CodeLost},
		"a failure inside Telegram":          {tgerr.New(500, "RPC_SEND_FAIL"), mailing.CodeLost},
		"a timeout inside Telegram":          {tgerr.New(-503, "Timeout"), mailing.CodeLost},
		"no answer in time":                  {context.DeadlineExceeded, mailing.CodeLost},
		"an answer lost with the connection": {rpc.ErrResultLost, mailing.CodeLost},
	} {
		t.Run(name, func(t *testing.T) {
			u, _ := usersOf(t, func(bin.Encoder) (bin.Encoder, error) { return nil, test.answer })
			err := u.Send(context.Background(), 1, mailing.Target{IsSelf: true}, []mailing.Message{{Text: "Привет"}}, allow, ignore)
			var refused *mailing.TelegramError
			if !errors.As(err, &refused) || refused.Code != test.want {
				t.Fatalf("error = %v, want %s", err, test.want)
			}
		})
	}
}

func TestMAIL_30_ARefusalAfterADroppedConnectionIsUnknown(t *testing.T) {
	for name, isDropped := range map[string]bool{"the connection held": false, "the connection dropped": true} {
		t.Run(name, func(t *testing.T) {
			drops := &atomic.Int64{}
			u, fake := usersOf(t, func(bin.Encoder) (bin.Encoder, error) {
				if isDropped {
					drops.Add(1)
				}
				return nil, tgerr.New(420, "SLOWMODE_WAIT_30")
			})
			u.connect = func(ctx context.Context, _ int64, work func(ctx context.Context, api *tg.Client) error) error {
				return work(ctx, tg.NewClient(doubtRepeatedPosts(drops, fake)))
			}
			err := u.Send(context.Background(), 1, mailing.Target{IsSelf: true}, []mailing.Message{{Text: "Привет"}}, allow, ignore)
			var refused *mailing.TelegramError
			if !errors.As(err, &refused) || (refused.Code == mailing.CodeLost) != isDropped {
				t.Fatalf("error = %v, want it unknown = %v", err, isDropped)
			}
		})
	}
}

func TestMAIL_30_APostIsUnknownWhenItsIDsAreNotKept(t *testing.T) {
	u, _ := usersOf(t, func(bin.Encoder) (bin.Encoder, error) { return &tg.Updates{}, nil })
	err := u.Send(context.Background(), 1, mailing.Target{IsSelf: true}, []mailing.Message{{Text: "Привет"}}, allow,
		func([]int) error { return errors.New("the database is locked") })
	var refused *mailing.TelegramError
	if !errors.As(err, &refused) || refused.Code != mailing.CodeLost {
		t.Fatalf("error = %v, want %s", err, mailing.CodeLost)
	}
}

func TestMAIL_30_AFailureBeforeThePostIsNotUnknown(t *testing.T) {
	failure := errors.New("the connection was closed")
	u, _ := usersOf(t, func(bin.Encoder) (bin.Encoder, error) { return nil, failure })
	file := mailing.Attachment{Name: "cv.txt", Size: 1, Content: strings.NewReader("x")}
	err := u.Send(context.Background(), 1, mailing.Target{IsSelf: true}, []mailing.Message{{Files: []mailing.Attachment{file}}}, allow, ignore)
	var refused *mailing.TelegramError
	if err == nil || errors.As(err, &refused) {
		t.Fatalf("a failed upload = %v, want the error as it is", err)
	}
	ctx, stop := context.WithCancel(context.Background())
	u, fake := usersOf(t, nil)
	err = u.Send(ctx, 1, mailing.Target{IsSelf: true}, []mailing.Message{{Text: "Привет"}}, func(mailing.Before) error { stop(); return nil }, ignore)
	if !errors.Is(err, context.Canceled) || len(fake.requests) != 0 {
		t.Fatalf("a stop before the post = %v after %d requests, want the stop and none", err, len(fake.requests))
	}
}

func TestMAIL_21_and_22_RefusalsOfTelegramAreRead(t *testing.T) {
	for message, want := range map[*tgerr.Error]mailing.TelegramError{
		tgerr.New(420, "FLOOD_WAIT_180"):          {Code: "FLOOD_WAIT", Wait: 3 * time.Minute},
		tgerr.New(400, "CHANNEL_PRIVATE"):         {Code: "CHANNEL_PRIVATE"},
		tgerr.New(401, "AUTH_KEY_UNREGISTERED"):   {Code: "AUTH_KEY_UNREGISTERED", IsRevoked: true},
		tgerr.New(406, "AUTH_KEY_DUPLICATED"):     {Code: "AUTH_KEY_DUPLICATED", IsRevoked: true},
		tgerr.New(401, "SESSION_PASSWORD_NEEDED"): {Code: "SESSION_PASSWORD_NEEDED"},
	} {
		var got *mailing.TelegramError
		if err := refusal(fmt.Errorf("callback: %w", message)); !errors.As(err, &got) || *got != want {
			t.Errorf("%s = %v, want %v", message.Message, got, want)
		}
	}
}

func TestMAIL_2_ASessionFileIsPrivateAndYieldsToANewLogin(t *testing.T) {
	u, _ := usersOf(t, nil)
	name := sessionName(1)
	stored := func() string {
		t.Helper()
		data, err := u.root.ReadFile(name)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		return string(data)
	}
	save := func(file *sessionFile, data string) {
		t.Helper()
		if err := file.StoreSession(context.Background(), []byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := u.write(name, []byte("first")); err != nil {
		t.Fatal(err)
	}
	if info, err := u.root.Stat(name); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the session file = %v, %v, want only for its owner", info, err)
	}
	running := &sessionFile{users: u, name: name, known: []byte("first")}
	save(running, "first, changed")
	if got := stored(); got != "first, changed" {
		t.Fatalf("session = %q", got)
	}
	if err := u.write(name, []byte("second login")); err != nil {
		t.Fatal(err)
	}
	save(running, "first, changed again")
	if got := stored(); got != "second login" {
		t.Fatalf("session after a new login = %q", got)
	}
	if err := u.forget(name); err != nil {
		t.Fatal(err)
	}
	save(running, "first")
	if entries, err := os.ReadDir(filepath.Clean(u.root.Name())); err != nil || len(entries) != 0 {
		t.Fatalf("files after a logout = %v, %v, want none", entries, err)
	}
}

func TestMAIL_1_AMissingSessionCountsAsRevoked(t *testing.T) {
	u, _ := usersOf(t, nil)
	u.connect = u.open
	_, err := u.Profile(context.Background(), 1)
	var refused *mailing.TelegramError
	if !errors.As(err, &refused) || !refused.IsRevoked {
		t.Fatalf("error = %v, want a revoked session", err)
	}
}

func TestMAIL_37_ADamagedSessionCountsAsRevoked(t *testing.T) {
	for name, content := range map[string]string{"empty": "", "cut off": `{"Version":1,"Data":{"Config":{"BlockedM`} {
		t.Run(name, func(t *testing.T) {
			u, _ := usersOf(t, nil)
			u.connect = u.open
			write := func() {
				t.Helper()
				if err := u.write(sessionName(1), []byte(content)); err != nil {
					t.Fatal(err)
				}
			}
			write()
			_, err := u.Profile(context.Background(), 1)
			var refused *mailing.TelegramError
			if !errors.As(err, &refused) || !refused.IsRevoked {
				t.Fatalf("error = %v, want a revoked session", err)
			}
			if err := u.Logout(context.Background(), 1); err != nil {
				t.Fatalf("logout = %v, want the file deleted", err)
			}
			if _, err := u.root.Stat(sessionName(1)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the session after a logout = %v, want none", err)
			}
		})
	}
}

func TestMAIL_29_AStoppedRequestIsNeverASuccess(t *testing.T) {
	u, _ := usersOf(t, nil)
	key, stored := (crypto.Key{1}).WithID(), &session.StorageMemory{}
	saved := &session.Data{DC: 2, Addr: "127.0.0.1:1", AuthKey: key.Value[:], AuthKeyID: key.ID[:]}
	if err := (&session.Loader{Storage: stored}).Save(context.Background(), saved); err != nil {
		t.Fatal(err)
	}
	content, err := stored.LoadSession(context.Background())
	if err := errors.Join(err, u.write(sessionName(1), content)); err != nil {
		t.Fatal(err)
	}
	stopped, stop := context.WithCancel(context.Background())
	stop()
	isAsked := false
	err = u.open(stopped, 1, func(context.Context, *tg.Client) error {
		isAsked = true
		return nil
	})
	if isAsked || !errors.Is(err, context.Canceled) {
		t.Fatalf("asked = %v, error = %v, want the stop", isAsked, err)
	}
	u.connect = u.open
	if err := u.Logout(stopped, 1); err == nil {
		t.Fatal("a stopped logout succeeds")
	}
	if _, err := u.root.Stat(sessionName(1)); err != nil {
		t.Fatalf("a stopped logout deleted the session: %v", err)
	}
}

func TestMAIL_22_AFloodWaitEndsAnUpload(t *testing.T) {
	u, _ := usersOf(t, func(request bin.Encoder) (bin.Encoder, error) {
		if _, ok := request.(*tg.UploadSaveFilePartRequest); ok {
			return nil, tgerr.New(420, "FLOOD_WAIT_300")
		}
		return nil, errors.New("unexpected request")
	})
	limited, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	file := mailing.Attachment{Name: "cv.txt", Size: 5, Content: strings.NewReader("hello")}
	err := u.Send(limited, 1, mailing.Target{IsSelf: true}, []mailing.Message{{Files: []mailing.Attachment{file}}}, allow, ignore)
	var refused *mailing.TelegramError
	if !errors.As(err, &refused) || refused.Wait != 5*time.Minute {
		t.Fatalf("error = %v, want a wait of 5 minutes", err)
	}
}

func TestMAIL_2_AWrongTwoStepPasswordIsNamed(t *testing.T) {
	if err := explain(refusal(fmt.Errorf("callback: %w", auth.ErrPasswordInvalid))); !errors.Is(err, errWrongPassword) {
		t.Fatalf("error = %v", err)
	}
}
