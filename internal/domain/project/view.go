package project

import "tech-mmo/server/internal/ecs"

// Totals returns total and completed work for a project across all stages.
func Totals(p *ecs.ProjectComponent) (total float64, done float64) {
	if p == nil {
		return 0, 0
	}
	if p.Stages == nil {
		return 0, 0
	}
	for _, s := range p.Stages {
		total += s.Complexity
		done += s.Progress
	}
	return
}
