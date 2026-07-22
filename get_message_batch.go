package botapi

import (
	"context"

	"github.com/gotd/td/telegram/peers"
	"github.com/gotd/td/tg"
)

// GetMessageBatch x
func (b *Bot) GetMessageBatch(ctx context.Context, chat ChatID, fromID, toID int) ([]*Message, error) {
	p, err := b.resolvePeer(ctx, chat)
	if err != nil {
		return nil, err
	}

	ids := make([]tg.InputMessageClass, 0, fromID-toID)
	for i := toID; i < fromID; i++ {
		ids = append(ids, &tg.InputMessageID{
			ID: i,
		})
	}

	var (
		res    tg.MessagesMessagesClass
		rpcErr error
	)

	if ch, ok := p.(peers.Channel); ok {
		res, rpcErr = b.raw.ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{
			Channel: ch.InputChannel(),
			ID:      ids,
		})
	} else {
		res, rpcErr = b.raw.MessagesGetMessages(ctx, ids)
	}

	if rpcErr != nil {
		return nil, asAPIError(rpcErr)
	}

	msgs, ok := res.AsModified()
	if !ok {
		return nil, &Error{Code: 400, Description: "Bad Request: message not found"}
	}

	out := make([]*Message, 0, len(msgs.GetMessages()))

	for _, m := range msgs.GetMessages() {
		msg, ok := m.(*tg.Message)
		if !ok {
			continue
		}

		converted, err := b.convertMessage(ctx, msg)
		if err != nil {
			return nil, err
		}

		out = append(out, converted)
	}

	return out, nil
}
