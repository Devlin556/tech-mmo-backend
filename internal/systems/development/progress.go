package development

import (
	"fmt"
	"math"
	"tech-mmo/server/internal/content"
	"tech-mmo/server/internal/ecs"
	"time"
)

// ProgressSystem advances project stages and applies player skill XP gains per tick.
type ProgressSystem struct {
	getAssignments func() map[ecs.EntityID]ecs.EntityID // projectID -> playerID
	contentStore   *content.Store
}

func NewProgressSystem(getAssignments func() map[ecs.EntityID]ecs.EntityID, contentStore *content.Store) *ProgressSystem {
	return &ProgressSystem{getAssignments: getAssignments, contentStore: contentStore}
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

		// project marked done only when all stages completed and last stage is finished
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

// computeStagedWork computes progress delta and skill XP deltas for the current stage
func computeStagedWork(player *ecs.PlayerComponent, project *ecs.ProjectComponent, dt time.Duration) *WorkResult {
	// Work only on the current stage index, require explicit advancement via domain service
	if project.CurrentStage < 0 || project.CurrentStage >= len(project.Stages) {
		return nil
	}
	si := project.CurrentStage
	stage := &project.Stages[si]
	if stage.Progress >= stage.Complexity {
		return nil
	}

	var totalWeight float64
	var weightedSkill float64
	for _, tech := range stage.Technologies {
		// per-tech stage multiplier; default 1.0
		weight := 1.0
		if stage.TechWeights != nil {
			if v, ok := stage.TechWeights[tech]; ok && v > 0 {
				weight = v
			}
		}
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
			st, exists := player.Skills[tech]
			if !exists {
				st = ecs.SkillState{Level: 1, XP: 0}
			}

			// Calculate portion based on weight
			portion := delta * (weights[tech] / sumWeights)

			// Calculate gain considering current skill level
			// Higher level skills gain XP slower (diminishing returns)
			levelFactor := 1.0 - (float64(st.Level) / 100.0)
			// Ensure minimum gain for very high level skills
			if levelFactor < 0.1 {
				levelFactor = 0.1
			}

			// Apply technology features that affect learning speed
			learningSpeedMultiplier := getTechnologyLearningSpeedMultiplier(tech)

			gain := portion * levelFactor * learningSpeedMultiplier

			deltas = append(deltas, SkillDelta{Tech: tech, XPGain: gain})
			fmt.Printf("Skill %s (level %d) gain %f (weight: %f, portion: %f, levelFactor: %f, learningSpeed: %f)\n",
				tech, st.Level, gain, weights[tech], portion, levelFactor, learningSpeedMultiplier)
		}
	}
	return &WorkResult{IsStaged: true, StageIndex: si, ProgressDelta: delta, SkillDeltas: deltas}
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

// getTechnologyLearningSpeedMultiplier returns a multiplier based on technology features that affect learning speed
func getTechnologyLearningSpeedMultiplier(tech string) float64 {
	// TODO: Implement proper content store access to get technology features
	// For now, return default values based on technology type
	switch tech {
	case "PY", "JS", "TS", "PHP", "RB":
		return 1.2 // Web languages are easier to learn
	case "GO", "RUST", "CPP":
		return 0.8 // Systems languages are harder to learn
	case "JAVA", "CSHARP":
		return 1.0 // Enterprise languages are moderate
	case "REACT", "VUE", "ANGULAR":
		return 1.1 // Frontend frameworks are moderately easy
	case "DJANGO", "FLASK", "SPRING":
		return 1.0 // Backend frameworks are moderate
	case "POSTGRES", "MYSQL", "MONGODB":
		return 0.9 // Databases are slightly harder
	case "DOCKER", "K8S":
		return 0.8 // DevOps tools are harder
	default:
		return 1.0
	}
}
