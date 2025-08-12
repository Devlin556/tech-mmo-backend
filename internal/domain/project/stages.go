package project

import (
	"tech-mmo/server/internal/ecs"
)

// BuildStagesFromTechnologies groups technologies into simple staged workflow.
func BuildStagesFromTechnologies(techs []string) []ecs.ProjectStageWork {
	if len(techs) == 0 {
		return nil
	}
	stages := []struct {
		name   string
		weight float64
	}{
		{"DESIGN", 0.2}, {"DEVELOPMENT", 0.6}, {"TESTING", 0.2},
	}
	total := float64(100)
	out := make([]ecs.ProjectStageWork, 0, len(stages))
	for _, s := range stages {
		out = append(out, ecs.ProjectStageWork{Stage: s.name, Complexity: total * s.weight, Progress: 0, Technologies: append([]string{}, techs...), TechWeights: nil})
	}
	return out
}
