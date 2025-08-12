package transport

import (
	"context"
	"tech-mmo/server/internal/content"
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"

	"google.golang.org/protobuf/proto"
	"nhooyr.io/websocket"
)

// Services that handlers can depend on (world, content, etc.).
// Logger is a minimal logging interface used by handlers.
type Logger interface {
	Debug(msg string, kv ...any)
	Info(msg string, kv ...any)
	Warn(msg string, kv ...any)
	Error(msg string, kv ...any)
}

type Services struct {
	World   *ecs.World
	Content *content.Store
	Logger  Logger
}

// WritePB writes protobuf Envelope through websocket connection.
func WritePB(ctx context.Context, c *websocket.Conn, env *pb.Envelope) error {
	data, err := proto.Marshal(env)
	if err != nil {
		return err
	}
	return c.Write(ctx, websocket.MessageBinary, data)
}
