package telegram

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	"github.com/bdumitrua/application-tracker-go/internal/mailing"
)

// generalTopic is the topic every forum has; a post goes there without naming it.
const generalTopic = 1

// Send posts messages one after another. All files are uploaded first: a failed upload leaves no half of a post behind.
func (u *Users) Send(ctx context.Context, userID int64, to mailing.Target, messages []mailing.Message,
	ready func(chat mailing.Before) error, posted func(ids []int) error,
) error {
	// Set while a message is on its way: the request was issued and its outcome is neither known nor kept yet
	isUnknown := false
	err := u.request(ctx, userID, func(ctx context.Context, api *tg.Client) error {
		var peer tg.InputPeerClass = &tg.InputPeerSelf{}
		if !to.IsSelf {
			var err error
			if peer, err = u.peer(ctx, api, userID, to.PeerID); err != nil {
				return err
			}
		}
		uploads := make([][]tg.InputMediaClass, len(messages))
		for i, message := range messages {
			var err error
			if uploads[i], err = upload(ctx, api, peer, message.Files); err != nil {
				return err
			}
		}
		if err := ready(&openChat{api, peer}); err != nil {
			return err
		}
		for i, message := range messages {
			if ctx.Err() != nil {
				return context.Cause(ctx)
			}
			isUnknown = true
			ids, err := post(ctx, api, peer, to.TopicID, message, uploads[i])
			if err != nil {
				isUnknown = !isRefused(err)
				return err
			}
			if err := posted(ids); err != nil {
				return err
			}
			isUnknown = false
		}
		return nil
	})
	if err != nil && isUnknown {
		slog.WarnContext(ctx, "nobody knows whether a post is out", "error", err)
		return &mailing.TelegramError{Code: mailing.CodeLost}
	}
	return err
}

// isRefused tells whether Telegram answered that a message is not posted. A failure inside Telegram says nothing about
// it, and a number that is known already means that an earlier copy of the request got through.
func isRefused(err error) bool {
	answer, ok := tgerr.As(err)
	return ok && answer.Type != "RANDOM_ID_DUPLICATE" && answer.Code >= 300 && answer.Code < 500
}

// doubtRepeatedPosts hides the refusal of a post when the connection dropped meanwhile. The library then sends the
// request again, and what Telegram answers to the second copy, such as a slow mode, may be caused by the first.
func doubtRepeatedPosts(drops *atomic.Int64, next tg.Invoker) telegram.InvokeFunc {
	return func(ctx context.Context, input bin.Encoder, output bin.Decoder) error {
		before := drops.Load()
		err := next.Invoke(ctx, input, output)
		switch input.(type) {
		case *tg.MessagesSendMessageRequest, *tg.MessagesSendMediaRequest, *tg.MessagesSendMultiMediaRequest:
			if err != nil && drops.Load() != before {
				return errors.New("the connection dropped during a post: " + err.Error())
			}
		}
		return err
	}
}

// upload sends files to Telegram as documents. The ones of an album must be stored there before they are posted.
func upload(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, files []mailing.Attachment) ([]tg.InputMediaClass, error) {
	found := make([]tg.InputMediaClass, len(files))
	for i, file := range files {
		kind, err := contentType(file)
		if err != nil {
			return nil, err
		}
		parts := &partsClient{Client: api}
		content, err := uploader.NewUploader(parts).Upload(ctx, uploader.NewUpload(file.Name, file.Content, file.Size))
		if wait := parts.wait.Load(); wait != nil {
			return nil, wait
		}
		if err != nil {
			return nil, err
		}
		media := &tg.InputMediaUploadedDocument{
			ForceFile: true, File: content, MimeType: kind,
			Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeFilename{FileName: file.Name}},
		}
		found[i] = media
		if len(files) == 1 {
			continue
		}
		stored, err := api.MessagesUploadMedia(ctx, &tg.MessagesUploadMediaRequest{Peer: peer, Media: media})
		if err != nil {
			return nil, err
		}
		if found[i], err = documentOf(stored); err != nil {
			return nil, err
		}
	}
	return found, nil
}

// partsClient ends an upload at a flood wait: the uploader of the library would sleep through it, however long it is.
type partsClient struct {
	*tg.Client
	wait atomic.Pointer[tgerr.Error]
}

// UploadSaveFilePart sends a part of a small file.
func (c *partsClient) UploadSaveFilePart(ctx context.Context, request *tg.UploadSaveFilePartRequest) (bool, error) {
	return c.stop(c.Client.UploadSaveFilePart(ctx, request))
}

// UploadSaveBigFilePart sends a part of a big file.
func (c *partsClient) UploadSaveBigFilePart(ctx context.Context, request *tg.UploadSaveBigFilePartRequest) (bool, error) {
	return c.stop(c.Client.UploadSaveBigFilePart(ctx, request))
}

func (c *partsClient) stop(isSaved bool, err error) (bool, error) {
	if refused, ok := tgerr.As(err); ok && strings.Contains(refused.Type, "WAIT") {
		c.wait.Store(refused)
		return false, errors.New("telegram asked to wait")
	}
	return isSaved, err
}

func documentOf(stored tg.MessageMediaClass) (tg.InputMediaClass, error) {
	if media, ok := stored.(*tg.MessageMediaDocument); ok {
		if document, ok := media.Document.(*tg.Document); ok {
			return &tg.InputMediaDocument{ID: document.AsInput()}, nil
		}
	}
	return nil, errors.New("telegram did not store a file")
}

func contentType(file mailing.Attachment) (string, error) {
	if kind := mime.TypeByExtension(filepath.Ext(file.Name)); kind != "" {
		return kind, nil
	}
	head := make([]byte, 512)
	length, err := io.ReadFull(file.Content, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", fmt.Errorf("read a file: %w", err)
	}
	if _, err := file.Content.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("read a file: %w", err)
	}
	return http.DetectContentType(head[:length]), nil
}

func post(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, topicID int64, message mailing.Message, media []tg.InputMediaClass) ([]int, error) {
	var topic tg.InputReplyToClass
	if topicID > generalTopic {
		topic = &tg.InputReplyToMessage{ReplyToMsgID: int(topicID), TopMsgID: int(topicID)}
	}
	marks := entities(message.Entities)
	// The number of a message lets Telegram drop a request the library repeats after a lost connection
	numbers := make([]int64, max(1, len(media)))
	for i := range numbers {
		var err error
		if numbers[i], err = randomNumber(); err != nil {
			return nil, err
		}
	}
	var updates tg.UpdatesClass
	var err error
	switch len(media) {
	case 0:
		updates, err = api.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{
			Peer: peer, ReplyTo: topic, Message: message.Text, Entities: marks, RandomID: numbers[0],
		})
	case 1:
		updates, err = api.MessagesSendMedia(ctx, &tg.MessagesSendMediaRequest{
			Peer: peer, ReplyTo: topic, Media: media[0], Message: message.Text, Entities: marks, RandomID: numbers[0],
		})
	default:
		album := make([]tg.InputSingleMedia, len(media))
		for i := range media {
			album[i] = tg.InputSingleMedia{Media: media[i], RandomID: numbers[i]}
		}
		// Telegram shows the caption of the last document under the whole album
		album[len(album)-1].Message, album[len(album)-1].Entities = message.Text, marks
		updates, err = api.MessagesSendMultiMedia(ctx, &tg.MessagesSendMultiMediaRequest{Peer: peer, ReplyTo: topic, MultiMedia: album})
	}
	if err != nil {
		return nil, err
	}
	return messageIDs(updates, numbers), nil
}

func randomNumber() (int64, error) {
	var number [8]byte
	if _, err := rand.Read(number[:]); err != nil {
		return 0, fmt.Errorf("make a number for a message: %w", err)
	}
	return int64(binary.LittleEndian.Uint64(number[:]) >> 1), nil
}

// messageIDs finds the ids of the posted messages in the order they were sent.
func messageIDs(updates tg.UpdatesClass, numbers []int64) []int {
	var list []tg.UpdateClass
	switch updates := updates.(type) {
	case *tg.UpdateShortSentMessage:
		return []int{updates.ID}
	case *tg.Updates:
		list = updates.Updates
	case *tg.UpdatesCombined:
		list = updates.Updates
	}
	byNumber := map[int64]int{}
	for _, one := range list {
		if update, ok := one.(*tg.UpdateMessageID); ok {
			byNumber[update.RandomID] = update.ID
		}
	}
	ids := []int{}
	for _, number := range numbers {
		if id, ok := byNumber[number]; ok {
			ids = append(ids, id)
		}
	}
	return ids
}

func entities(marks []mailing.Entity) []tg.MessageEntityClass {
	var found []tg.MessageEntityClass
	for _, one := range marks {
		at, length := one.Offset, one.Length
		switch one.Type {
		case mailing.Bold:
			found = append(found, &tg.MessageEntityBold{Offset: at, Length: length})
		case mailing.Italic:
			found = append(found, &tg.MessageEntityItalic{Offset: at, Length: length})
		case mailing.Underline:
			found = append(found, &tg.MessageEntityUnderline{Offset: at, Length: length})
		case mailing.Strikethrough:
			found = append(found, &tg.MessageEntityStrike{Offset: at, Length: length})
		case mailing.Code:
			found = append(found, &tg.MessageEntityCode{Offset: at, Length: length})
		case mailing.Pre:
			found = append(found, &tg.MessageEntityPre{Offset: at, Length: length, Language: one.Language})
		case mailing.TextLink:
			found = append(found, &tg.MessageEntityTextURL{Offset: at, Length: length, URL: one.URL})
		case mailing.Blockquote:
			found = append(found, &tg.MessageEntityBlockquote{Offset: at, Length: length})
		case mailing.Spoiler:
			found = append(found, &tg.MessageEntitySpoiler{Offset: at, Length: length})
		}
	}
	return found
}

// openChat is the chat of a post that is about to go out, over the connection of the post.
type openChat struct {
	api  *tg.Client
	peer tg.InputPeerClass
}

// Self asks Telegram who is about to post: the session may have changed since the account was read.
func (c *openChat) Self(ctx context.Context) (*mailing.Profile, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	found, err := profile(ctx, c.api)
	return found, refusal(err)
}

// Delete removes messages of the chat for everyone.
func (c *openChat) Delete(ctx context.Context, messageIDs []int) error {
	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()
	var err error
	if channel, ok := c.peer.(*tg.InputPeerChannel); ok {
		_, err = c.api.ChannelsDeleteMessages(ctx, &tg.ChannelsDeleteMessagesRequest{
			Channel: &tg.InputChannel{ChannelID: channel.ChannelID, AccessHash: channel.AccessHash}, ID: messageIDs,
		})
	} else {
		_, err = c.api.MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{Revoke: true, ID: messageIDs})
	}
	return refusal(err)
}

var _ mailing.Telegram = (*Users)(nil)
