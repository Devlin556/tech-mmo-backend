package content

import (
	"context"
	contentdomain "tech-mmo/server/internal/domain/content"
	pb "tech-mmo/server/proto/proto"
	"tech-mmo/server/socket/transport"

	"nhooyr.io/websocket"
)

// HandleRequest sends the content catalog to the client.
func HandleRequest(ctx context.Context, conn *websocket.Conn, services transport.Services) error {
	cv := contentdomain.BuildContentView(services.Content)
	return transport.WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_Content{Content: cv}})
}
