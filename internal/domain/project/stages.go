package project

import (
	"tech-mmo/server/internal/content"
	"tech-mmo/server/internal/ecs"
)

// BuildStagesFromTechnologies creates three stages (DESIGN, DEVELOPMENT, TESTING),
// each with 100 units of possible progress. Stage weights are applied as multipliers
// for skill XP gain during simulation based on technology characteristics.
func BuildStagesFromTechnologies(techs []string, contentStore *content.Store) []ecs.ProjectStageWork {
	if len(techs) == 0 {
		return nil
	}
	stageNames := []string{"DESIGN", "DEVELOPMENT", "TESTING", "DEPLOYMENT"}
	out := make([]ecs.ProjectStageWork, 0, len(stageNames))
	for _, name := range stageNames {
		// Create weights based on stage and technology characteristics
		weights := make(map[string]float64)
		for _, tech := range techs {
			weight := getTechnologyWeightForStage(tech, name, contentStore)
			weights[tech] = weight
		}

		out = append(out, ecs.ProjectStageWork{
			Stage:        name,
			Complexity:   100, // each stage requires 100% progress
			Progress:     0,
			Technologies: append([]string{}, techs...),
			TechWeights:  weights,
		})
	}
	return out
}

// getTechnologyWeightForStage returns the weight multiplier for a technology in a specific stage
// Uses the stages field from technologies.json content
func getTechnologyWeightForStage(tech, stage string, contentStore *content.Store) float64 {
	if contentStore == nil {
		return getDefaultTechnologyWeightForStage(tech, stage)
	}

	// Find technology in content store
	if t, exists := contentStore.TechnologiesByID[tech]; exists {
		// Check if this technology has stage weights defined
		if t.Stages != nil {
			if weight, exists := t.Stages[stage]; exists {
				return weight
			}
		}
	}

	// Fallback to default weights if not found in content
	return getDefaultTechnologyWeightForStage(tech, stage)
}

// getDefaultTechnologyWeightForStage provides fallback weights when content is not available
func getDefaultTechnologyWeightForStage(tech, stage string) float64 {
	switch stage {
	case "DESIGN":
		switch tech {
		case "GO", "RUST", "CPP", "JAVA", "CSHARP":
			return 0.2 // Systems languages get higher weight in design
		case "PY", "JS", "TS", "PHP", "RB":
			return 0.2 // Web languages get moderate weight
		case "POSTGRES", "MYSQL", "MONGODB", "REDIS":
			return 0.4 // Databases important for design
		case "DOCKER", "K8S", "TERRAFORM":
			return 0.1 // Infrastructure important for design
		default:
			return 0.2
		}
	case "DEVELOPMENT":
		switch tech {
		case "GO", "RUST", "CPP", "JAVA", "CSHARP", "PY", "JS", "TS", "PHP", "RB":
			return 0.6 // Programming languages get highest weight
		case "REACT", "VUE", "ANGULAR", "DJANGO", "FLASK", "SPRING", "DOTNET":
			return 0.8 // Frameworks get high weight
		case "POSTGRES", "MYSQL", "MONGODB", "REDIS":
			return 0.35 // Databases get moderate weight
		case "DOCKER", "K8S":
			return 0.4 // Infrastructure gets moderate weight
		default:
			return 0.6
		}
	case "TESTING":
		switch tech {
		case "JEST", "PYTEST", "JUNIT", "SELENIUM", "CYPRESS":
			return 0.75 // Testing tools get highest weight
		case "GO", "RUST", "CPP", "JAVA", "CSHARP", "PY", "JS", "TS":
			return 0.2 // Programming languages get moderate weight
		case "POSTGRES", "MYSQL", "MONGODB", "REDIS":
			return 0.25 // Databases get moderate weight
		default:
			return 0.2
		}
	case "DEPLOYMENT":
		switch tech {
		case "DOCKER", "K8S", "TERRAFORM", "ANSIBLE", "JENKINS":
			return 0.25 // DevOps tools get highest weight
		case "POSTGRES", "MYSQL", "MONGODB", "REDIS":
			return 0.15 // Databases important for deployment
		case "GO", "RUST", "CPP", "JAVA", "CSHARP", "PY", "JS", "TS":
			return 0.05 // Programming languages get lower weight
		default:
			return 0.05
		}
	default:
		return 0.2
	}
}
