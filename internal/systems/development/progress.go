package development

import (
	"math"
	"tech-mmo/server/internal/ecs"
	"time"
)

// ProgressSystem advances project stages and applies player skill XP gains per tick.
type ProgressSystem struct {
	getAssignments func() map[ecs.EntityID]ecs.EntityID // projectID -> playerID
}

func NewProgressSystem(getAssignments func() map[ecs.EntityID]ecs.EntityID) *ProgressSystem {
	return &ProgressSystem{getAssignments: getAssignments}
}

func (s *ProgressSystem) Tick(world *ecs.World, dt time.Duration) {
	assigned := s.getAssignments()
	for projID, playerID := range assigned {
		player, ok1 := world.GetPlayer(playerID)
		project, ok2 := world.GetProject(projID)
		if !ok1 || !ok2 || project == nil || player == nil {
			continue
		}

		if res := computeStagedWork(player, project, dt); res != nil {
			applyWorkResult(player, project, res)
		}

		done := true
		for _, st := range project.Stages {
			if st.Progress < st.Complexity {
				done = false
				break
			}
		}
		if done {
			project.Status = "done"
		} else if project.Status == "" {
			project.Status = "in_progress"
		}
	}
}

func xpThreshold(level int) float64 {
	if level <= 0 {
		return 100
	}
	l := float64(level)
	return 100 * math.Pow(l, 1.3)
}

type SkillDelta struct {
	Tech   string
	XPGain float64
}

type WorkResult struct {
	IsStaged      bool
	StageIndex    int
	LayerIndex    int
	ProgressDelta float64
	SkillDeltas   []SkillDelta
}

// computeStagedWork computes progress delta and skill XP deltas for the first incomplete stage
func computeStagedWork(player *ecs.PlayerComponent, project *ecs.ProjectComponent, dt time.Duration) *WorkResult {
	for si := range project.Stages {
		stage := &project.Stages[si]
		if stage.Progress >= stage.Complexity {
			continue
		}
		var totalWeight float64
		var weightedSkill float64
		for _, tech := range stage.Technologies {
			weight := 1.0
			totalWeight += weight
			st, ok := player.Skills[tech]
			if !ok {
				st = ecs.SkillState{Level: 1, XP: 0}
			}
			weightedSkill += float64(st.Level) * weight
		}
		avgSkill := 0.0
		if totalWeight > 0 {
			avgSkill = weightedSkill / totalWeight
		}
		motivationFactor := 1.0 + (player.Motivation-50.0)/100.0
		efficiency := (0.5 + avgSkill/100.0) * motivationFactor
		baseRate := 1.0
		delta := baseRate * efficiency * dt.Seconds()

		deltas := make([]SkillDelta, 0, len(stage.Technologies))
		if len(stage.Technologies) > 0 {
			var sumWeights float64
			weights := make(map[string]float64, len(stage.Technologies))
			for _, tech := range stage.Technologies {
				w := 1.0
				if stage.TechWeights != nil {
					if v, ok := stage.TechWeights[tech]; ok && v > 0 {
						w = v
					}
				}
				weights[tech] = w
				sumWeights += w
			}
			if sumWeights <= 0 {
				sumWeights = float64(len(stage.Technologies))
				for _, tech := range stage.Technologies {
					weights[tech] = 1.0
				}
			}
			for _, tech := range stage.Technologies {
				st := player.Skills[tech]
				portion := delta * (weights[tech] / sumWeights)
				gain := 1.0 * portion * (1.0 - float64(st.Level)/100.0)
				deltas = append(deltas, SkillDelta{Tech: tech, XPGain: gain})
			}
		}
		return &WorkResult{IsStaged: true, StageIndex: si, ProgressDelta: delta, SkillDeltas: deltas}
	}
	return nil
}

func applyWorkResult(player *ecs.PlayerComponent, project *ecs.ProjectComponent, res *WorkResult) {
	if res == nil {
		return
	}
	stage := &project.Stages[res.StageIndex]
	stage.Progress = math.Min(stage.Complexity, stage.Progress+res.ProgressDelta)
	if player.Skills == nil {
		player.Skills = make(map[string]ecs.SkillState)
	}
	for _, d := range res.SkillDeltas {
		st := player.Skills[d.Tech]
		if st.Level <= 0 {
			st.Level = 1
		}
		st.XP += d.XPGain
		for st.Level < 100 && st.XP >= xpThreshold(st.Level) {
			st.XP -= xpThreshold(st.Level)
			st.Level++
		}
		if st.Level > 100 {
			st.Level = 100
			st.XP = 0
		}
		player.Skills[d.Tech] = st
	}
}
