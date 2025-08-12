package content

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// LoadFromDir loads all content JSON files from a directory path.
// Expected filenames: features.json, perks.json, product_types.json, technologies.json
func LoadFromDir(dir string) (*Store, error) {
	st := &Store{
		FeaturesByID:     make(map[string]Feature),
		PerksByID:        make(map[string]Perk),
		ProductTypesByID: make(map[string]ProductType),
		TechnologiesByID: make(map[string]Technology),
	}

	// features
	if err := readJSON(filepath.Join(dir, "features.json"), &st.Features); err != nil {
		return nil, fmt.Errorf("features: %w", err)
	}
	for _, f := range st.Features {
		st.FeaturesByID[f.Name] = f
	}

	// perks
	if err := readJSON(filepath.Join(dir, "perks.json"), &st.Perks); err != nil {
		return nil, fmt.Errorf("perks: %w", err)
	}
	for _, p := range st.Perks {
		st.PerksByID[p.Slug] = p
	}

	// product types
	if err := readJSON(filepath.Join(dir, "product_types.json"), &st.ProductTypes); err != nil {
		return nil, fmt.Errorf("product_types: %w", err)
	}
	for _, pt := range st.ProductTypes {
		st.ProductTypesByID[pt.Slug] = pt
	}

	// technologies (large file)
	if err := readJSON(filepath.Join(dir, "technologies.json"), &st.Technologies); err != nil {
		return nil, fmt.Errorf("technologies: %w", err)
	}
	for _, t := range st.Technologies {
		st.TechnologiesByID[t.Slug] = t
	}

	// project stages (ordered)
	if err := readJSON(filepath.Join(dir, "project_stages.json"), &st.ProjectStages); err != nil {
		return nil, fmt.Errorf("project_stages: %w", err)
	}

	return st, nil
}

func readJSON(path string, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	return dec.Decode(v)
}
