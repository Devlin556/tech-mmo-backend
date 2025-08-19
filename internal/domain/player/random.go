package player

import (
	"tech-mmo/server/internal/content"
	"tech-mmo/server/internal/ecs"
	"time"

	"github.com/google/uuid"
)

// RandomFromContent creates a player with several random skills and perks.
func RandomFromContent(cs *content.Store) *ecs.PlayerComponent {
	skills := map[string]ecs.SkillState{}
	if cs != nil && len(cs.Technologies) > 0 {
		count := 3 + int(time.Now().UnixNano()%3)
		used := map[int]struct{}{}
		for len(skills) < count && len(used) < len(cs.Technologies) {
			idx := int(time.Now().UnixNano() % int64(len(cs.Technologies)))
			if _, ok := used[idx]; ok {
				idx = (idx + 1) % len(cs.Technologies)
			}
			used[idx] = struct{}{}
			slug := cs.Technologies[idx].Slug
			level := 10 + int(time.Now().UnixNano()%31)
			skills[slug] = ecs.SkillState{Level: level, XP: 0}
		}
	}
	var perks []string
	if cs != nil && len(cs.Perks) > 0 {
		want := 2
		used := map[int]struct{}{}
		for len(perks) < want && len(used) < len(cs.Perks) {
			idx := int(time.Now().UnixNano() % int64(len(cs.Perks)))
			if _, ok := used[idx]; ok {
				idx = (idx + 1) % len(cs.Perks)
			}
			used[idx] = struct{}{}
			perks = append(perks, cs.Perks[idx].Slug)
		}
	}
	return &ecs.PlayerComponent{PlayerID: uuid.NewString(), Skills: skills, Perks: perks, Motivation: 70}
}
