package api

import (
	"net/http"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
)

type catalogDTO struct {
	Categories     []care.Defaults                              `json:"categories"`
	Fabrics        []care.Fabric                                `json:"fabrics"`
	Colors         []care.ColorGroup                            `json:"colors"`
	Methods        []care.Method                                `json:"care_methods"`
	FabricDefaults map[care.Category]map[care.Fabric]care.Label `json:"fabric_defaults"`
}

// catalog returns enums and category defaults so the item form can prefill values.
func (s *Server) catalog(w http.ResponseWriter, _ *http.Request) {
	out := catalogDTO{
		Categories:     care.Categories(),
		Fabrics:        care.Fabrics,
		Colors:         care.ColorGroups,
		Methods:        care.Methods,
		FabricDefaults: map[care.Category]map[care.Fabric]care.Label{},
	}
	for _, c := range out.Categories {
		byFabric := map[care.Fabric]care.Label{}
		for _, f := range care.Fabrics {
			byFabric[f] = care.DefaultLabel(c.Category, f)
		}
		out.FabricDefaults[c.Category] = byFabric
	}
	writeJSON(w, http.StatusOK, out)
}
