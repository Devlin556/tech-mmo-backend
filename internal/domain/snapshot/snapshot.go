package snapshot

import (
	playerdomain "tech-mmo/server/internal/domain/player"
	projectdomain "tech-mmo/server/internal/domain/project"
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"
)

// BuildServerSnapshot constructs a per-player snapshot of the world at a tick.
func BuildServerSnapshot(world *ecs.World, playerID ecs.EntityID, tick int64) *pb.ServerSnapshot {
	if world == nil {
		return &pb.ServerSnapshot{Tick: tick, Player: nil, Projects: []*pb.ProjectSummary{}}
	}

	pv := playerdomain.BuildPlayerView(world, playerID)
	items := []*pb.ProjectSummary{}
	if pv != nil && pv.Id != "" {
		items = projectdomain.SummariesForOwner(world, pv.Id)
	}
	return &pb.ServerSnapshot{Tick: tick, Player: pv, Projects: items}
}
