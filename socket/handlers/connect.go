package handlers

import (
	"context"
	pb "tech-mmo/server/proto/proto"
	"tech-mmo/server/socket/transport"

	"nhooyr.io/websocket"
)

type Services = transport.Services

func WritePB(ctx context.Context, c *websocket.Conn, env *pb.Envelope) error {
	return transport.WritePB(ctx, c, env)
}
