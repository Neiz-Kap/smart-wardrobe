package api

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/go-chi/chi/v5"

	"github.com/Neiz-Kap/smart-laundry/internal/store"
	"github.com/Neiz-Kap/smart-laundry/internal/store/db"
)

// MaxPhotoBytes is the largest accepted photo.
const MaxPhotoBytes = 5 << 20

var photoExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

var photoName = regexp.MustCompile(`^[A-Za-z0-9_-]{43}\.(jpg|png|webp)$`)

func (s *Server) uploadPhoto(w http.ResponseWriter, r *http.Request) {
	it, ok := s.loadItem(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxPhotoBytes+64<<10)
	file, _, err := r.FormFile("photo")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "фото больше 5 МБ")
			return
		}
		writeError(w, http.StatusBadRequest, "пришлите файл в поле photo (multipart/form-data)")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxPhotoBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "не удалось прочитать файл")
		return
	}
	if len(data) > MaxPhotoBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "фото больше 5 МБ")
		return
	}
	ext, ok := photoExt[http.DetectContentType(data)]
	if !ok {
		writeError(w, http.StatusUnsupportedMediaType, "поддерживаются только JPEG, PNG и WebP")
		return
	}
	if err := os.MkdirAll(s.UploadDir, 0o750); err != nil {
		s.internalError(w, r, err)
		return
	}
	name := store.RandomToken() + ext
	if err := os.WriteFile(filepath.Join(s.UploadDir, name), data, 0o640); err != nil {
		s.internalError(w, r, err)
		return
	}
	row, err := s.Store.Q.SetItemPhoto(r.Context(), db.SetItemPhotoParams{Photo: name, ID: it.ID, HouseholdID: it.HouseholdID})
	if err != nil {
		s.removePhoto(name)
		s.internalError(w, r, err)
		return
	}
	s.removePhoto(it.Photo)
	writeJSON(w, http.StatusOK, toItemDTO(row))
}

func (s *Server) removePhoto(name string) {
	if name == "" || !photoName.MatchString(name) {
		return
	}
	if err := os.Remove(filepath.Join(s.UploadDir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
		s.logger().Warn("remove photo", "file", name, "err", err)
	}
}

// servePhoto serves an uploaded photo that belongs to an item of the
// current household.
func (s *Server) servePhoto(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "file")
	if !photoName.MatchString(name) {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	if _, err := s.Store.Q.GetItemByPhoto(r.Context(), db.GetItemByPhotoParams{Photo: name, HouseholdID: currentUser(r).HouseholdID}); err != nil {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	data, err := os.ReadFile(filepath.Join(s.UploadDir, name))
	if err != nil {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, name, s.now(), bytes.NewReader(data))
}
