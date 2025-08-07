package matrix

import (
	"context"

	"go.uber.org/zap"
	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

func JoinRoomIfNeeded(client *mautrix.Client, roomIDStr string, logger *zap.Logger) error {
	roomID := id.RoomID(roomIDStr)

	logger.Info("Checking room membership", zap.String("room", roomIDStr))
	_, err := client.JoinedMembers(context.TODO(), roomID)
	if err != nil {
		logger.Info("Not in room or room access denied, attempting to join", zap.Error(err))

		_, err = client.JoinRoom(context.TODO(), roomID.String(), &mautrix.ReqJoinRoom{})
		if err != nil {
			return err
		}

		logger.Info("Successfully joined room", zap.String("room", roomIDStr))
	} else {
		logger.Info("Already in room", zap.String("room", roomIDStr))
	}

	return nil
}

func SetupMessageHandler(client *mautrix.Client, logger *zap.Logger, roomIDStr string, usernameStr string) {
	syncer, ok := client.Syncer.(*mautrix.DefaultSyncer)
	if !ok {
		logger.Fatal("Failed to get syncer")
	}

	syncer.OnEventType(event.EventMessage, func(ctx context.Context, evt *event.Event) {
		if evt.RoomID.String() != roomIDStr {
			return
		}
		if evt.Sender.String() == usernameStr {
			return
		}

		logger.Info("Received message",
			zap.String("room", evt.RoomID.String()),
			zap.String("sender", evt.Sender.String()),
			zap.String("type", evt.Type.String()),
			zap.String("id", evt.ID.String()),
			zap.String("body", evt.Content.AsMessage().Body))
	})
}
