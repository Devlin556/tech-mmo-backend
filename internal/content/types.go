package content

// Feature represents a tunable attribute that can be modified by perks or technologies.
type Feature struct {
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	MinValue    float64 `json:"min_value,omitempty"`
	MaxValue    float64 `json:"max_value,omitempty"`
}

// Modifier expresses a single feature change, reused in perks and technologies.
type Modifier struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// PerkLevel groups modifiers under a specific level of a perk.
type PerkLevel struct {
	Level    int        `json:"level"`
	Features []Modifier `json:"features"`
}

// Perk describes a character perk with levels and their effects.
type Perk struct {
	Slug        string      `json:"slug"`
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Levels      []PerkLevel `json:"levels"`
}

// Dependency references other slugs with an optional subtype.
type Dependency struct {
	Slug    string `json:"slug"`
	Subtype string `json:"subtype,omitempty"`
}

// ProductRequirements specifies constraints for a product type.
type ProductRequirements struct {
	DisallowedLanguages []string `json:"disallowed_languages,omitempty"`
	DisallowedTypes     []string `json:"disallowed_types,omitempty"`
}

// ProductType defines a product category players can create.
type ProductType struct {
	Slug               string                    `json:"slug"`
	Name               string                    `json:"name"`
	Subtypes           []string                  `json:"subtypes,omitempty"`
	Requirements       ProductRequirements       `json:"requirements,omitempty"`
	RequiredCategories []string                  `json:"required_categories,omitempty"`
	RequiredTypes      []string                  `json:"required_types,omitempty"`
	AllowedCategories  []string                  `json:"allowed_categories,omitempty"`
	AllowedTypes       []string                  `json:"allowed_types,omitempty"`
	Difficulty         map[string]map[string]int `json:"difficulty,omitempty"`
	Dependencies       []Dependency              `json:"dependencies,omitempty"`
	Notes              string                    `json:"notes,omitempty"`
}

// Technology represents a tech stack item used for skills and project layers.
type Technology struct {
	Slug           string             `json:"slug"`
	Name           string             `json:"name"`
	Category       string             `json:"category"`
	Types          []string           `json:"types"`
	Difficulty     float64            `json:"difficulty,omitempty"`
	Stages         map[string]float64 `json:"stages,omitempty"`
	StagesInvolved []string           `json:"stages_involved,omitempty"`
	Parent         []string           `json:"parent,omitempty"`
	Children       []string           `json:"children,omitempty"`
	Features       []Modifier         `json:"features,omitempty"`
}

// Store keeps all loaded content in memory for fast access.
type Store struct {
	Features     []Feature
	FeaturesByID map[string]Feature

	Perks     []Perk
	PerksByID map[string]Perk

	ProductTypes     []ProductType
	ProductTypesByID map[string]ProductType

	Technologies     []Technology
	TechnologiesByID map[string]Technology

	ProjectStages []string // ordered master list, e.g. DESIGN, DEVELOPMENT, TESTING, DEPLOYMENT
}
