package handlers

import (
	"context"
	"tech-mmo/server/internal/content"
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"

	"google.golang.org/protobuf/proto"
	"nhooyr.io/websocket"
)

// Using protobuf Envelope directly

type Services struct {
	World   *ecs.World
	Content *content.Store
}

func WritePB(ctx context.Context, c *websocket.Conn, env *pb.Envelope) error {
	data, err := proto.Marshal(env)
	if err != nil {
		return err
	}
	return c.Write(ctx, websocket.MessageBinary, data)
}
