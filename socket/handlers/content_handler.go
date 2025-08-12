package handlers

import (
	"context"
	contentdomain "tech-mmo/server/internal/domain/content"
	pb "tech-mmo/server/proto/proto"

	"nhooyr.io/websocket"
)

// HandleContentRequest sends the content catalog to the client.
func HandleContentRequest(ctx context.Context, conn *websocket.Conn, services Services) error {
	cv := contentdomain.BuildContentView(services.Content)
	return WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_Content{Content: cv}})
}
