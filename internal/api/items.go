package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/oneivan/smart-laundry/internal/care"
	"github.com/oneivan/smart-laundry/internal/store"
	"github.com/oneivan/smart-laundry/internal/store/db"
)

type itemDTO struct {
	ID              int64           `json:"id"`
	OwnerID         int64           `json:"owner_id"`
	Name            string          `json:"name"`
	SourceURL       string          `json:"source_url"`
	PhotoURL        string          `json:"photo_url"`
	Category        care.Category   `json:"category"`
	Color           care.ColorGroup `json:"color"`
	Fabric          care.Fabric     `json:"fabric"`
	HasPrint        bool            `json:"has_print"`
	Bleeds          bool            `json:"bleeds"`
	WearsBeforeWash int             `json:"wears_before_wash"`
	WearCount       int             `json:"wear_count"`
	State           string          `json:"state"`
	CareMethod      care.Method     `json:"care_method"`
	WeightG         int             `json:"weight_g"`
	CareLabel       care.Label      `json:"care_label"`
	LoadID          *int64          `json:"load_id"`
}

func toItemDTO(it db.Item) itemDTO {
	photo := ""
	if it.Photo != "" {
		photo = "/api/uploads/" + it.Photo
	}
	return itemDTO{
		ID: it.ID, OwnerID: it.OwnerID, Name: it.Name, SourceURL: it.SourceUrl, PhotoURL: photo,
		Category: care.Category(it.Category), Color: care.ColorGroup(it.Color), Fabric: care.Fabric(it.Fabric),
		HasPrint: it.HasPrint, Bleeds: it.Bleeds, WearsBeforeWash: int(it.WearsBeforeWash), WearCount: int(it.WearCount),
		State: it.State, CareMethod: care.Method(it.CareMethod), WeightG: int(it.WeightG), CareLabel: store.ItemLabel(it),
		LoadID: it.LoadID,
	}
}

func pathID(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	return id, err == nil && id > 0
}

// loadItem fetches the {id} item of the current household or writes 404.
func (s *Server) loadItem(w http.ResponseWriter, r *http.Request) (db.Item, bool) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusNotFound, "вещь не найдена")
		return db.Item{}, false
	}
	it, err := s.Store.GetItem(r.Context(), currentUser(r).HouseholdID, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "вещь не найдена")
		return db.Item{}, false
	}
	if err != nil {
		s.internalError(w, r, err)
		return db.Item{}, false
	}
	return it, true
}

func (s *Server) getItem(w http.ResponseWriter, r *http.Request) {
	if it, ok := s.loadItem(w, r); ok {
		writeJSON(w, http.StatusOK, toItemDTO(it))
	}
}
