package content

import (
	"tech-mmo/server/internal/content"
	pb "tech-mmo/server/proto/proto"
)

// BuildContentView converts the content store into a protobuf ContentView.
func BuildContentView(cs *content.Store) *pb.ContentView {
	if cs == nil {
		return &pb.ContentView{}
	}
	pt := make([]*pb.ProductTypeView, 0, len(cs.ProductTypes))
	for _, v := range cs.ProductTypes {
		pt = append(pt, &pb.ProductTypeView{
			Slug:               v.Slug,
			Name:               v.Name,
			Subtypes:           append([]string{}, v.Subtypes...),
			RequiredCategories: append([]string{}, v.RequiredCategories...),
			RequiredTypes:      append([]string{}, v.RequiredTypes...),
			AllowedCategories:  append([]string{}, v.AllowedCategories...),
			AllowedTypes:       append([]string{}, v.AllowedTypes...),
		})
	}
	techs := make([]*pb.TechnologyView, 0, len(cs.Technologies))
	for _, v := range cs.Technologies {
		techs = append(techs, &pb.TechnologyView{Slug: v.Slug, Name: v.Name, Category: v.Category, Types: append([]string{}, v.Types...), Parent: v.Parent, Children: v.Children})
	}
	perks := make([]string, 0, len(cs.Perks))
	for _, v := range cs.Perks {
		perks = append(perks, v.Slug)
	}
	feats := make([]string, 0, len(cs.Features))
	for _, v := range cs.Features {
		feats = append(feats, v.Name)
	}
	return &pb.ContentView{ProductTypes: pt, Technologies: techs, Perks: perks, Features: feats}
}
