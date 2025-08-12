package player

import (
	"sort"
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"
)

// BuildPlayerView constructs a protobuf view of a player entity.
func BuildPlayerView(world *ecs.World, playerID ecs.EntityID) *pb.PlayerView {
	p, ok := world.GetPlayer(playerID)
	if !ok || p == nil {
		return nil
	}
	skills := make(map[string]*pb.SkillVO, len(p.Skills))
	keys := make([]string, 0, len(p.Skills))
	for tech := range p.Skills {
		keys = append(keys, tech)
	}
	sort.Strings(keys)
	for _, tech := range keys {
		st := p.Skills[tech]
		skills[tech] = &pb.SkillVO{Level: int32(st.Level), Xp: st.XP}
	}
	return &pb.PlayerView{Id: p.PlayerID, Skills: skills, Perks: append([]string{}, p.Perks...)}
}
