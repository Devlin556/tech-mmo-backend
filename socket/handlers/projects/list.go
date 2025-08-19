package projects

import (
	"context"
	projectdomain "tech-mmo/server/internal/domain/project"
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"
	"tech-mmo/server/socket/transport"

	"nhooyr.io/websocket"
)

func HandleList(ctx context.Context, conn *websocket.Conn, world *ecs.World) error {
	if world == nil {
		items := []*pb.ProjectSummary{}
		return transport.WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_ProjectsList{ProjectsList: &pb.ProjectsList{Items: items}}})
	}
	items := projectdomain.Summaries(world)
	return transport.WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_ProjectsList{ProjectsList: &pb.ProjectsList{Items: items}}})
}
