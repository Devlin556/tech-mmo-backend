package handlers

import (
	"context"
	projectdomain "tech-mmo/server/internal/domain/project"
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"

	"nhooyr.io/websocket"
)

// HandleListProjects builds a list of project summaries and sends them to the client.
func HandleListProjects(ctx context.Context, conn *websocket.Conn, world *ecs.World) error {
	items := projectdomain.Summaries(world)
	return WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_ProjectsList{ProjectsList: &pb.ProjectsList{Items: items}}})
}
