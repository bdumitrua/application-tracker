package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/gotd/td/constant"
	"github.com/gotd/td/tg"

	"github.com/bdumitrua/application-tracker-go/internal/mailing"
)

const pageSize = 100

// hashes are the access hashes of channels and supergroups by their id. Telegram gives them to each user with the
// dialogs and wants them back in every request about the chat.
type hashes map[int64]int64

func hashesName(userID int64) string { return strconv.FormatInt(userID, 10) + ".chats.json" }

func (u *Users) readHashes(userID int64) (hashes, error) {
	known := hashes{}
	stored, err := u.root.ReadFile(hashesName(userID))
	if errors.Is(err, os.ErrNotExist) {
		return known, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the known chats: %w", err)
	}
	if json.Valid(stored) {
		err = json.Unmarshal(stored, &known)
	}
	if err != nil || known == nil {
		// A damaged file is as good as none: the dialogs bring the chats again
		known = hashes{}
	}
	return known, nil
}

// Dialogs lists the chats the user may post to, in the order of Telegram.
func (u *Users) Dialogs(ctx context.Context, userID int64) ([]mailing.Dialog, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	var found []mailing.Dialog
	err := u.request(ctx, userID, func(ctx context.Context, api *tg.Client) (err error) {
		found, _, err = u.readDialogs(ctx, api, userID)
		return err
	})
	return found, err
}

func (u *Users) readDialogs(ctx context.Context, api *tg.Client, userID int64) ([]mailing.Dialog, hashes, error) {
	found, seen, known := []mailing.Dialog{}, map[int64]bool{}, hashes{}
	request := &tg.MessagesGetDialogsRequest{OffsetPeer: &tg.InputPeerEmpty{}, Limit: pageSize}
	for {
		answer, err := api.MessagesGetDialogs(ctx, request)
		if err != nil {
			return nil, nil, err
		}
		page, ok := answer.AsModified()
		if !ok {
			break
		}
		chats := map[int64]mailing.Dialog{}
		for _, one := range page.GetChats() {
			if channel, ok := one.(*tg.Channel); ok {
				known[channel.ID] = channel.AccessHash
			}
			if id, dialog, ok := writable(one); ok {
				chats[id] = dialog
			}
		}
		for _, one := range dialogsOf(page) {
			id := peerNumber(one.Peer)
			if dialog, ok := chats[id]; ok && !seen[id] {
				seen[id] = true
				found = append(found, dialog)
			}
		}
		_, isPart := answer.(*tg.MessagesDialogsSlice)
		next := nextPage(page)
		if !isPart || next == nil || (next.OffsetID == request.OffsetID && next.OffsetDate == request.OffsetDate) {
			break
		}
		request = next
	}
	stored, err := json.Marshal(known)
	if err != nil {
		return nil, nil, fmt.Errorf("encode the known chats: %w", err)
	}
	return found, known, u.write(hashesName(userID), stored)
}

// dialogsOf leaves out the folders of the list.
func dialogsOf(page tg.ModifiedMessagesDialogs) []*tg.Dialog {
	var found []*tg.Dialog
	for _, one := range page.GetDialogs() {
		if dialog, ok := one.(*tg.Dialog); ok {
			found = append(found, dialog)
		}
	}
	return found
}

// nextPage asks for the dialogs after the last one of a page whose message is known, or returns nil.
func nextPage(page tg.ModifiedMessagesDialogs) *tg.MessagesGetDialogsRequest {
	peers := map[int64]tg.InputPeerClass{}
	for _, one := range page.GetUsers() {
		if user, ok := one.(*tg.User); ok {
			peers[peerNumber(&tg.PeerUser{UserID: user.ID})] = user.AsInputPeer()
		}
	}
	for _, one := range page.GetChats() {
		switch chat := one.(type) {
		case *tg.Channel:
			peers[peerNumber(&tg.PeerChannel{ChannelID: chat.ID})] = chat.AsInputPeer()
		case *tg.Chat:
			peers[peerNumber(&tg.PeerChat{ChatID: chat.ID})] = chat.AsInputPeer()
		}
	}
	type place struct {
		peer int64
		id   int
	}
	dates := map[place]int{}
	for _, one := range page.GetMessages() {
		if message, ok := one.AsNotEmpty(); ok {
			dates[place{peerNumber(message.GetPeerID()), message.GetID()}] = message.GetDate()
		}
	}
	dialogs := dialogsOf(page)
	for i := len(dialogs) - 1; i >= 0; i-- {
		last := place{peerNumber(dialogs[i].Peer), dialogs[i].TopMessage}
		if date, peer := dates[last], peers[last.peer]; date != 0 && peer != nil {
			return &tg.MessagesGetDialogsRequest{ExcludePinned: true, OffsetDate: date, OffsetID: last.id, OffsetPeer: peer, Limit: pageSize}
		}
	}
	return nil
}

// peerNumber is the id of a chat as the Bot API and the links to it write it: groups are negative, channels start with -100.
func peerNumber(peer tg.PeerClass) int64 {
	var id constant.TDLibPeerID
	switch peer := peer.(type) {
	case *tg.PeerUser:
		id.User(peer.UserID)
	case *tg.PeerChat:
		id.Chat(peer.ChatID)
	case *tg.PeerChannel:
		id.Channel(peer.ChannelID)
	}
	return int64(id)
}

// writable describes a group or a channel the user may post to.
func writable(chat tg.ChatClass) (int64, mailing.Dialog, bool) {
	switch chat := chat.(type) {
	case *tg.Chat:
		_, isAdmin := chat.GetAdminRights()
		rights, _ := chat.GetDefaultBannedRights()
		_, isMoved := chat.GetMigratedTo()
		if chat.Left || chat.Deactivated || isMoved || (!chat.Creator && !isAdmin && isSilenced(rights)) {
			return 0, mailing.Dialog{}, false
		}
		id := peerNumber(&tg.PeerChat{ChatID: chat.ID})
		return id, mailing.Dialog{PeerID: strconv.FormatInt(id, 10), Title: chat.Title, Type: mailing.Group}, true
	case *tg.Channel:
		kind, isAllowed := channelType(chat)
		if chat.Left || !isAllowed {
			return 0, mailing.Dialog{}, false
		}
		id := peerNumber(&tg.PeerChannel{ChannelID: chat.ID})
		return id, mailing.Dialog{
			PeerID: strconv.FormatInt(id, 10), Title: chat.Title, Type: kind, Username: optional(publicName(chat.Username, chat.Usernames)),
		}, true
	default:
		return 0, mailing.Dialog{}, false
	}
}

func channelType(channel *tg.Channel) (mailing.ChatType, bool) {
	admin, isAdmin := channel.GetAdminRights()
	if channel.Broadcast {
		return mailing.Channel, channel.Creator || admin.PostMessages
	}
	own, _ := channel.GetBannedRights()
	common, _ := channel.GetDefaultBannedRights()
	kind := mailing.Group
	if channel.Forum {
		kind = mailing.Forum
	}
	return kind, channel.Creator || isAdmin || (!channel.Gigagroup && !isSilenced(own) && !isSilenced(common))
}

func isSilenced(rights tg.ChatBannedRights) bool {
	return rights.ViewMessages || rights.SendMessages || rights.SendPlain
}

// peer addresses a chat; one that is not known yet is looked for in the dialogs.
func (u *Users) peer(ctx context.Context, api *tg.Client, userID, peerID int64) (tg.InputPeerClass, error) {
	id := constant.TDLibPeerID(peerID)
	if id.IsChat() {
		return &tg.InputPeerChat{ChatID: id.ToPlain()}, nil
	}
	if id.IsChannel() {
		known, err := u.readHashes(userID)
		if err != nil {
			return nil, err
		}
		hash, isKnown := known[id.ToPlain()]
		if !isKnown {
			if _, known, err = u.readDialogs(ctx, api, userID); err != nil {
				return nil, err
			}
			hash, isKnown = known[id.ToPlain()]
		}
		if isKnown {
			return &tg.InputPeerChannel{ChannelID: id.ToPlain(), AccessHash: hash}, nil
		}
	}
	return nil, &mailing.TelegramError{Code: "PEER_ID_INVALID"}
}

// Topics lists the open topics of a forum.
func (u *Users) Topics(ctx context.Context, userID, peerID int64) ([]mailing.Topic, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	found := []mailing.Topic{}
	err := u.request(ctx, userID, func(ctx context.Context, api *tg.Client) error {
		peer, err := u.peer(ctx, api, userID, peerID)
		if err != nil {
			return err
		}
		seen := map[int]bool{}
		request := &tg.MessagesGetForumTopicsRequest{Peer: peer, Limit: pageSize}
		for {
			page, err := api.MessagesGetForumTopics(ctx, request)
			if err != nil {
				return err
			}
			dates := map[int]int{}
			for _, one := range page.Messages {
				if message, ok := one.AsNotEmpty(); ok {
					dates[message.GetID()] = message.GetDate()
				}
			}
			next, hasNew := *request, false
			for _, one := range page.Topics {
				if seen[one.GetID()] {
					continue
				}
				seen[one.GetID()], hasNew = true, true
				topic, ok := one.(*tg.ForumTopic)
				if !ok {
					continue
				}
				if !topic.Closed {
					found = append(found, mailing.Topic{ID: topic.ID, Title: topic.Title})
				}
				next.OffsetDate, next.OffsetID, next.OffsetTopic = dates[topic.TopMessage], topic.TopMessage, topic.ID
				if page.OrderByCreateDate {
					next.OffsetDate = topic.Date
				}
			}
			if !hasNew || len(seen) >= page.Count {
				return nil
			}
			request = &next
		}
	})
	return found, err
}
