package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/Neiz-Kap/smart-laundry/internal/store"
	"github.com/Neiz-Kap/smart-laundry/internal/store/db"
)

// SessionCookie is the name of the session cookie.
const SessionCookie = "sl_session"

type ctxKey struct{}

// currentUser returns the authenticated user set by requireUser.
func currentUser(r *http.Request) db.User {
	u, _ := r.Context().Value(ctxKey{}).(db.User)
	return u
}

func (s *Server) requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(SessionCookie)
		if err != nil || c.Value == "" {
			writeError(w, http.StatusUnauthorized, "нужно войти")
			return
		}
		u, err := s.Store.SessionUser(r.Context(), s.SessionSecret, c.Value, s.now())
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "сессия истекла, войдите заново")
			return
		}
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	})
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID int64) bool {
	token, err := s.Store.CreateSession(r.Context(), s.SessionSecret, userID, s.now())
	if err != nil {
		s.internalError(w, r, err)
		return false
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(store.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   r.TLS != nil || s.SecureCookie,
		SameSite: http.SameSiteLaxMode,
	})
	return true
}

func cleanName(v string, max int) (string, bool) {
	v = strings.TrimSpace(v)
	return v, v != "" && utf8.RuneCountInString(v) <= max
}

type memberDTO struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"display_name"`
}

type householdDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type meDTO struct {
	User      memberDTO    `json:"user"`
	Household householdDTO `json:"household"`
	Members   []memberDTO  `json:"members"`
}

func (s *Server) meResponse(ctx context.Context, u db.User) (meDTO, error) {
	hh, err := s.Store.Q.GetHousehold(ctx, u.HouseholdID)
	if err != nil {
		return meDTO{}, err
	}
	users, err := s.Store.Q.ListUsers(ctx, u.HouseholdID)
	if err != nil {
		return meDTO{}, err
	}
	out := meDTO{
		User:      memberDTO{ID: u.ID, DisplayName: u.DisplayName},
		Household: householdDTO{ID: hh.ID, Name: hh.Name},
		Members:   make([]memberDTO, 0, len(users)),
	}
	for _, m := range users {
		out.Members = append(out.Members, memberDTO{ID: m.ID, DisplayName: m.DisplayName})
	}
	return out, nil
}

type createHouseholdReq struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
}

func (s *Server) createHousehold(w http.ResponseWriter, r *http.Request) {
	var req createHouseholdReq
	if !decodeJSON(w, r, &req) {
		return
	}
	display, ok := cleanName(req.DisplayName, 40)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "укажите имя (до 40 символов)")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "Наш дом"
	}
	if name, ok = cleanName(name, 60); !ok {
		writeError(w, http.StatusUnprocessableEntity, "название домохозяйства — до 60 символов")
		return
	}
	acc, err := s.Store.CreateHousehold(r.Context(), name, display)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if !s.startSession(w, r, acc.User.ID) {
		return
	}
	s.writeMe(w, r, acc.User, http.StatusCreated)
}

func (s *Server) writeMe(w http.ResponseWriter, r *http.Request, u db.User, status int) {
	me, err := s.meResponse(r.Context(), u)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, status, me)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	s.writeMe(w, r, currentUser(r), http.StatusOK)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(SessionCookie); err == nil {
		if err := s.Store.DeleteSession(r.Context(), s.SessionSecret, c.Value); err != nil {
			s.internalError(w, r, err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}

type inviteDTO struct {
	Token     string `json:"token"`
	Path      string `json:"path"`
	ExpiresAt int64  `json:"expires_at"`
}

func (s *Server) createInvite(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id != u.HouseholdID {
		writeError(w, http.StatusNotFound, "домохозяйство не найдено")
		return
	}
	inv, err := s.Store.CreateInvite(r.Context(), u, s.now())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, inviteDTO{Token: inv.Token, Path: "/invite/" + inv.Token, ExpiresAt: inv.ExpiresAt})
}

func (s *Server) getInvite(w http.ResponseWriter, r *http.Request) {
	hh, err := s.Store.InviteHousehold(r.Context(), chi.URLParam(r, "token"), s.now())
	if errors.Is(err, store.ErrInviteUnusable) {
		writeError(w, http.StatusNotFound, "приглашение недействительно или уже использовано")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]householdDTO{"household": {ID: hh.ID, Name: hh.Name}})
}

type acceptInviteReq struct {
	DisplayName string `json:"display_name"`
}

func (s *Server) acceptInvite(w http.ResponseWriter, r *http.Request) {
	var req acceptInviteReq
	if !decodeJSON(w, r, &req) {
		return
	}
	display, ok := cleanName(req.DisplayName, 40)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "укажите имя (до 40 символов)")
		return
	}
	acc, err := s.Store.AcceptInvite(r.Context(), chi.URLParam(r, "token"), display, s.now())
	if errors.Is(err, store.ErrInviteUnusable) {
		writeError(w, http.StatusNotFound, "приглашение недействительно или уже использовано")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if !s.startSession(w, r, acc.User.ID) {
		return
	}
	s.writeMe(w, r, acc.User, http.StatusCreated)
}
