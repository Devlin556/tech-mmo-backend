package project

import (
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"
)

// Summary builds a ProjectSummary proto from a project component.
func Summary(p *ecs.ProjectComponent) *pb.ProjectSummary {
	if p == nil {
		return nil
	}
	total, done := Totals(p)
	pct := int32(0)
	if total > 0 {
		pct = int32((done/total)*100.0 + 0.5)
	}
	return &pb.ProjectSummary{
		Id:              p.ProjectID,
		Name:            p.Name,
		Status:          p.Status,
		ProgressPercent: pct,
	}
}

// Summaries returns summaries for all projects in the world.
func Summaries(world *ecs.World) []*pb.ProjectSummary {
	if world == nil {
		return []*pb.ProjectSummary{}
	}
	items := make([]*pb.ProjectSummary, 0)
	for _, p := range world.Projects() {
		if summary := Summary(p); summary != nil {
			items = append(items, summary)
		}
	}
	return items
}

// SummariesForOwner returns summaries for projects owned by the given external owner ID.
func SummariesForOwner(world *ecs.World, ownerExternalID string) []*pb.ProjectSummary {
	if world == nil {
		return []*pb.ProjectSummary{}
	}
	items := make([]*pb.ProjectSummary, 0)
	for _, p := range world.Projects() {
		if p == nil || p.OwnerExternalID != ownerExternalID {
			continue
		}
		if summary := Summary(p); summary != nil {
			items = append(items, summary)
		}
	}
	return items
}
