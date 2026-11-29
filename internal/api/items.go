package api

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
	"github.com/Neiz-Kap/smart-laundry/internal/store"
	"github.com/Neiz-Kap/smart-laundry/internal/store/db"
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

type itemInput struct {
	Name            string          `json:"name"`
	OwnerID         *int64          `json:"owner_id"`
	SourceURL       string          `json:"source_url"`
	Category        care.Category   `json:"category"`
	Color           care.ColorGroup `json:"color"`
	Fabric          care.Fabric     `json:"fabric"`
	HasPrint        bool            `json:"has_print"`
	Bleeds          bool            `json:"bleeds"`
	WearsBeforeWash *int            `json:"wears_before_wash"`
	CareMethod      *care.Method    `json:"care_method"`
	WeightG         *int            `json:"weight_g"`
	CareLabel       *care.Label     `json:"care_label"`
	// State is honoured on create only: "clean" (default) or "dirty".
	State string `json:"state"`
}

// item is a validated itemInput with category defaults applied.
type item struct {
	name, sourceURL, state string
	ownerID                int64
	category               care.Category
	color                  care.ColorGroup
	fabric                 care.Fabric
	hasPrint, bleeds       bool
	wears, weightG         int
	method                 care.Method
	label                  care.Label
}

// validateItem checks in and applies defaults; defaultOwner is used when
// owner_id is omitted (the caller on create, the current owner on update).
func (s *Server) validateItem(r *http.Request, in itemInput, defaultOwner int64) (item, string) {
	u := currentUser(r)
	name, ok := cleanName(in.Name, 80)
	if !ok {
		return item{}, "укажите название вещи (до 80 символов)"
	}
	defaults, ok := care.CategoryDefaults(in.Category)
	if !ok {
		return item{}, "неизвестная категория"
	}
	if !in.Color.Valid() {
		return item{}, "выберите цвет: белое, светлое, тёмное или цветное"
	}
	if !in.Fabric.Valid() {
		return item{}, "неизвестная ткань"
	}
	out := item{
		name: name, sourceURL: strings.TrimSpace(in.SourceURL), ownerID: defaultOwner, category: in.Category,
		color: in.Color, fabric: in.Fabric, hasPrint: in.HasPrint, bleeds: in.Bleeds,
		wears: defaults.WearsBeforeWash, weightG: defaults.WeightG, method: defaults.Method,
		label: care.DefaultLabel(in.Category, in.Fabric), state: store.StateClean,
	}
	if out.sourceURL != "" {
		if u, err := url.Parse(out.sourceURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(out.sourceURL) > 500 {
			return item{}, "ссылка должна начинаться с http:// или https://"
		}
	}
	if in.OwnerID != nil {
		owner, err := s.Store.Q.GetUser(r.Context(), *in.OwnerID)
		if err != nil || owner.HouseholdID != u.HouseholdID {
			return item{}, "владелец должен быть членом домохозяйства"
		}
		out.ownerID = owner.ID
	}
	if in.WearsBeforeWash != nil {
		if *in.WearsBeforeWash < 1 || *in.WearsBeforeWash > 100 {
			return item{}, "число носок до стирки — от 1 до 100"
		}
		out.wears = *in.WearsBeforeWash
	}
	if in.WeightG != nil {
		if *in.WeightG < 1 || *in.WeightG > 20000 {
			return item{}, "вес — от 1 до 20000 г"
		}
		out.weightG = *in.WeightG
	}
	if in.CareMethod != nil {
		if !in.CareMethod.Valid() {
			return item{}, "неизвестный способ ухода"
		}
		out.method = *in.CareMethod
	}
	if in.CareLabel != nil {
		if err := in.CareLabel.Validate(); err != nil {
			return item{}, err.Error()
		}
		out.label = in.CareLabel.Normalize()
	}
	switch in.State {
	case "", store.StateClean:
	case store.StateDirty:
		out.state = store.StateDirty
	default:
		return item{}, "новая вещь может быть только чистой или грязной"
	}
	return out, ""
}

func (s *Server) listItems(w http.ResponseWriter, r *http.Request) {
	params := db.ListItemsParams{HouseholdID: currentUser(r).HouseholdID}
	if v := r.URL.Query().Get("owner"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "owner должен быть числом")
			return
		}
		params.OwnerID = &id
	}
	if v := r.URL.Query().Get("state"); v != "" {
		if v != store.StateClean && v != store.StateDirty && v != store.StateInLoad {
			writeError(w, http.StatusBadRequest, "state: clean, dirty или in_load")
			return
		}
		params.State = &v
	}
	rows, err := s.Store.Q.ListItems(r.Context(), params)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := make([]itemDTO, 0, len(rows))
	for _, it := range rows {
		out = append(out, toItemDTO(it))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createItem(w http.ResponseWriter, r *http.Request) {
	var in itemInput
	if !decodeJSON(w, r, &in) {
		return
	}
	v, msg := s.validateItem(r, in, currentUser(r).ID)
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	l := v.label
	row, err := s.Store.Q.CreateItem(r.Context(), db.CreateItemParams{
		HouseholdID: currentUser(r).HouseholdID, OwnerID: v.ownerID, Name: v.name, SourceUrl: v.sourceURL,
		Category: string(v.category), Color: string(v.color), Fabric: string(v.fabric), HasPrint: v.hasPrint, Bleeds: v.bleeds,
		WearsBeforeWash: int64(v.wears), State: v.state, CareMethod: string(v.method), WeightG: int64(v.weightG),
		WashMaxTempC: int64(l.Wash.MaxTempC), WashMode: string(l.Wash.Mode), Bleach: string(l.Bleach),
		Tumble: string(l.Dry.Tumble), NaturalDry: string(l.Dry.Natural), DryShade: l.Dry.Shade, IronMax: int64(l.IronMax),
		DryCleanAllowed: l.Professional.DryCleanAllowed, WetCleanAllowed: l.Professional.WetCleanAllowed,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toItemDTO(row))
}

func (s *Server) updateItem(w http.ResponseWriter, r *http.Request) {
	cur, ok := s.loadItem(w, r)
	if !ok {
		return
	}
	if cur.State == store.StateInLoad {
		// The load's settings were computed from the current label; editing it
		// now would make the load instructions stale.
		writeError(w, http.StatusConflict, "вещь в заходе на стирку — измените её после стирки")
		return
	}
	var in itemInput
	if !decodeJSON(w, r, &in) {
		return
	}
	v, msg := s.validateItem(r, in, cur.OwnerID)
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	l := v.label
	row, err := s.Store.Q.UpdateItem(r.Context(), db.UpdateItemParams{
		OwnerID: v.ownerID, Name: v.name, SourceUrl: v.sourceURL, Category: string(v.category), Color: string(v.color),
		Fabric: string(v.fabric), HasPrint: v.hasPrint, Bleeds: v.bleeds, WearsBeforeWash: int64(v.wears),
		CareMethod: string(v.method), WeightG: int64(v.weightG),
		WashMaxTempC: int64(l.Wash.MaxTempC), WashMode: string(l.Wash.Mode), Bleach: string(l.Bleach),
		Tumble: string(l.Dry.Tumble), NaturalDry: string(l.Dry.Natural), DryShade: l.Dry.Shade, IronMax: int64(l.IronMax),
		DryCleanAllowed: l.Professional.DryCleanAllowed, WetCleanAllowed: l.Professional.WetCleanAllowed,
		ID: cur.ID, HouseholdID: cur.HouseholdID,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toItemDTO(row))
}

func (s *Server) deleteItem(w http.ResponseWriter, r *http.Request) {
	it, ok := s.loadItem(w, r)
	if !ok {
		return
	}
	if it.State == store.StateInLoad {
		writeError(w, http.StatusConflict, "вещь лежит в заходе — сначала уберите её оттуда")
		return
	}
	if err := s.Store.DeleteItem(r.Context(), it.HouseholdID, it.ID); err != nil {
		s.internalError(w, r, err)
		return
	}
	s.removePhoto(it.Photo)
	w.WriteHeader(http.StatusNoContent)
}

// setWear stores a new wear count/state unless the item sits in a load.
func (s *Server) setWear(w http.ResponseWriter, r *http.Request, next func(db.Item) (int64, string)) {
	it, ok := s.loadItem(w, r)
	if !ok {
		return
	}
	if it.State == store.StateInLoad {
		writeError(w, http.StatusConflict, "вещь уже в заходе на стирку")
		return
	}
	count, state := next(it)
	row, err := s.Store.Q.SetItemWear(r.Context(), db.SetItemWearParams{
		WearCount: count, State: state, ID: it.ID, HouseholdID: it.HouseholdID,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toItemDTO(row))
}

func (s *Server) wearItem(w http.ResponseWriter, r *http.Request) {
	s.setWear(w, r, func(it db.Item) (int64, string) {
		count := it.WearCount + 1
		state := it.State
		if count >= it.WearsBeforeWash {
			state = store.StateDirty
		}
		return count, state
	})
}

func (s *Server) markDirty(w http.ResponseWriter, r *http.Request) {
	s.setWear(w, r, func(it db.Item) (int64, string) { return it.WearCount, store.StateDirty })
}

func (s *Server) markClean(w http.ResponseWriter, r *http.Request) {
	s.setWear(w, r, func(db.Item) (int64, string) { return 0, store.StateClean })
}
