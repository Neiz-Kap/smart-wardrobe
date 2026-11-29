package api

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
)

func createItem(t *testing.T, c *client, body map[string]any) itemDTO {
	t.Helper()
	var it itemDTO
	c.expect(http.StatusCreated, http.MethodPost, "/api/items", body, &it)
	return it
}

func TestCreateItemAppliesDefaults(t *testing.T) {
	env := newEnv(t)
	c, me := env.signup("Иван")

	jeans := createItem(t, c, map[string]any{"name": "Джинсы Levi's", "category": "jeans", "color": "dark", "fabric": "cotton"})
	if jeans.WeightG != 600 || jeans.WearsBeforeWash != 5 || jeans.CareMethod != care.MethodMachine ||
		jeans.State != "clean" || jeans.OwnerID != me.User.ID || jeans.WearCount != 0 {
		t.Fatalf("jeans = %+v", jeans)
	}
	if jeans.CareLabel != care.DefaultLabel(care.CategoryJeans, care.FabricCotton) {
		t.Fatalf("label = %+v", jeans.CareLabel)
	}

	blazer := createItem(t, c, map[string]any{"name": "Пиджак", "category": "blazer", "color": "dark", "fabric": "wool"})
	if blazer.CareMethod != care.MethodSteamOnly {
		t.Fatalf("blazer method = %s", blazer.CareMethod)
	}

	custom := createItem(t, c, map[string]any{
		"name": "Поло FILA", "category": "polo", "color": "dark", "fabric": "cotton", "has_print": true,
		"weight_g": 270, "wears_before_wash": 2, "care_method": "hand", "state": "dirty",
		"source_url": "https://example.com/polo",
		"care_label": map[string]any{
			"wash":   map[string]any{"max_temp_c": 30, "mode": "mild"},
			"bleach": "none", "dry": map[string]any{"tumble": "none", "natural": "line", "shade": true}, "iron_max": 1,
			"professional": map[string]any{"dry_clean_allowed": false, "wet_clean_allowed": true},
		},
	})
	if custom.WeightG != 270 || custom.WearsBeforeWash != 2 || custom.CareMethod != care.MethodHand || custom.State != "dirty" ||
		!custom.HasPrint || custom.CareLabel.Wash.MaxTempC != 30 || !custom.CareLabel.Dry.Shade || custom.SourceURL != "https://example.com/polo" {
		t.Fatalf("custom = %+v", custom)
	}

	var got itemDTO
	c.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/api/items/%d", custom.ID), nil, &got)
	if got != custom {
		t.Fatalf("get = %+v", got)
	}

	// Update keeps id, applies new values.
	var upd itemDTO
	c.expect(http.StatusOK, http.MethodPut, fmt.Sprintf("/api/items/%d", jeans.ID),
		map[string]any{"name": "Джинсы", "category": "jeans", "color": "colored", "fabric": "blend", "bleeds": true}, &upd)
	if upd.ID != jeans.ID || upd.Color != care.ColorColored || !upd.Bleeds || upd.Fabric != care.FabricBlend {
		t.Fatalf("update = %+v", upd)
	}

	// Updating without owner_id keeps the current owner.
	var inv inviteDTO
	c.expect(http.StatusCreated, http.MethodPost, fmt.Sprintf("/api/households/%d/invites", me.Household.ID), nil, &inv)
	liya := env.client()
	var liyaMe meDTO
	liya.expect(http.StatusCreated, http.MethodPost, "/api/invites/"+inv.Token+"/accept", map[string]string{"display_name": "Лия"}, &liyaMe)
	dress := createItem(t, liya, map[string]any{"name": "Платье", "category": "dress", "color": "colored", "fabric": "viscose"})
	var kept itemDTO
	c.expect(http.StatusOK, http.MethodPut, fmt.Sprintf("/api/items/%d", dress.ID),
		map[string]any{"name": "Платье в цветочек", "category": "dress", "color": "colored", "fabric": "viscose"}, &kept)
	if kept.OwnerID != liyaMe.User.ID {
		t.Fatalf("owner changed to %d", kept.OwnerID)
	}

	c.expect(http.StatusNoContent, http.MethodDelete, fmt.Sprintf("/api/items/%d", jeans.ID), nil, nil)
	if r := c.do(http.MethodGet, fmt.Sprintf("/api/items/%d", jeans.ID), nil); r.status != http.StatusNotFound {
		t.Fatalf("deleted item: %d", r.status)
	}

	var cat catalogDTO
	c.expect(http.StatusOK, http.MethodGet, "/api/catalog", nil, &cat)
	if len(cat.Categories) < 13 || len(cat.Fabrics) != 10 || len(cat.Colors) != 4 ||
		cat.FabricDefaults[care.CategorySweater][care.FabricWool].Dry.Natural != care.DryFlat {
		t.Fatalf("catalog = %+v", cat)
	}
}

func TestItemValidation(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup("Иван")
	_, otherMe := env.signup("Пётр")
	base := func() map[string]any {
		return map[string]any{"name": "Футболка", "category": "tshirt", "color": "white", "fabric": "cotton"}
	}
	cases := []struct {
		name   string
		mutate func(map[string]any)
		want   string
	}{
		{"empty name", func(m map[string]any) { m["name"] = " " }, "название"},
		{"long name", func(m map[string]any) { m["name"] = strings.Repeat("ф", 81) }, "название"},
		{"bad category", func(m map[string]any) { m["category"] = "spacesuit" }, "категория"},
		{"bad color", func(m map[string]any) { m["color"] = "pink" }, "цвет"},
		{"bad fabric", func(m map[string]any) { m["fabric"] = "kevlar" }, "ткань"},
		{"zero wears", func(m map[string]any) { m["wears_before_wash"] = 0 }, "носок"},
		{"heavy", func(m map[string]any) { m["weight_g"] = 50000 }, "вес"},
		{"bad method", func(m map[string]any) { m["care_method"] = "laser" }, "способ"},
		{"bad label", func(m map[string]any) {
			m["care_label"] = map[string]any{"wash": map[string]any{"max_temp_c": 30, "mode": "spin"}, "bleach": "any",
				"dry": map[string]any{"tumble": "low", "natural": "line"}, "iron_max": 1}
		}, "режим"},
		{"bad url", func(m map[string]any) { m["source_url"] = "javascript:alert(1)" }, "ссылка"},
		{"in_load state", func(m map[string]any) { m["state"] = "in_load" }, "чистой или грязной"},
		{"foreign owner", func(m map[string]any) { m["owner_id"] = otherMe.User.ID }, "владелец"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := base()
			tc.mutate(body)
			r := c.do(http.MethodPost, "/api/items", body)
			if r.status != http.StatusUnprocessableEntity || !strings.Contains(r.errMsg(t), tc.want) {
				t.Fatalf("status %d, body %s", r.status, r.body)
			}
		})
	}
	if r := c.do(http.MethodPost, "/api/items", map[string]any{"name": "x", "category": "tshirt", "color": "white", "fabric": "cotton", "extra": 1}); r.status != http.StatusBadRequest {
		t.Fatalf("unknown field: %d", r.status)
	}
	if r := c.do(http.MethodPut, "/api/items/9999", base()); r.status != http.StatusNotFound {
		t.Fatalf("update missing: %d", r.status)
	}
	if r := c.do(http.MethodGet, "/api/items/abc", nil); r.status != http.StatusNotFound {
		t.Fatalf("bad id: %d", r.status)
	}
}

func TestWearThresholdAndDirty(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup("Иван")
	jeans := createItem(t, c, map[string]any{"name": "Джинсы", "category": "jeans", "color": "dark", "fabric": "cotton", "wears_before_wash": 3})
	path := fmt.Sprintf("/api/items/%d", jeans.ID)

	var it itemDTO
	for i := 1; i <= 2; i++ {
		c.expect(http.StatusOK, http.MethodPost, path+"/wear", nil, &it)
		if it.WearCount != i || it.State != "clean" {
			t.Fatalf("wear %d: %+v", i, it)
		}
	}
	c.expect(http.StatusOK, http.MethodPost, path+"/wear", nil, &it)
	if it.WearCount != 3 || it.State != "dirty" {
		t.Fatalf("threshold: %+v", it)
	}
	c.expect(http.StatusOK, http.MethodPost, path+"/clean", nil, &it)
	if it.WearCount != 0 || it.State != "clean" {
		t.Fatalf("clean: %+v", it)
	}

	tee := createItem(t, c, map[string]any{"name": "Футболка", "category": "tshirt", "color": "white", "fabric": "cotton"})
	c.expect(http.StatusOK, http.MethodPost, fmt.Sprintf("/api/items/%d/dirty", tee.ID), nil, &it)
	if it.State != "dirty" || it.WearCount != 0 {
		t.Fatalf("dirty: %+v", it)
	}
	if r := c.do(http.MethodPost, "/api/items/9999/wear", nil); r.status != http.StatusNotFound {
		t.Fatalf("wear missing: %d", r.status)
	}
}

func TestListItemsFilters(t *testing.T) {
	env := newEnv(t)
	ivan, ivanMe := env.signup("Иван")
	var inv inviteDTO
	ivan.expect(http.StatusCreated, http.MethodPost, fmt.Sprintf("/api/households/%d/invites", ivanMe.Household.ID), nil, &inv)
	liya := env.client()
	var liyaMe meDTO
	liya.expect(http.StatusCreated, http.MethodPost, "/api/invites/"+inv.Token+"/accept", map[string]string{"display_name": "Лия"}, &liyaMe)

	createItem(t, ivan, map[string]any{"name": "Поло", "category": "polo", "color": "dark", "fabric": "cotton", "state": "dirty"})
	createItem(t, ivan, map[string]any{"name": "Брюки", "category": "trousers", "color": "dark", "fabric": "wool"})
	createItem(t, liya, map[string]any{"name": "Бельё", "category": "underwear", "color": "dark", "fabric": "cotton", "state": "dirty"})
	createItem(t, ivan, map[string]any{"name": "Платье Лии", "category": "dress", "color": "colored", "fabric": "viscose", "owner_id": liyaMe.User.ID})

	// Isolated household sees nothing.
	stranger, _ := env.signup("Чужой")
	var none []itemDTO
	stranger.expect(http.StatusOK, http.MethodGet, "/api/items", nil, &none)
	if len(none) != 0 {
		t.Fatalf("stranger sees %d items", len(none))
	}

	cases := []struct {
		query string
		want  []string
	}{
		{"", []string{"Бельё", "Брюки", "Платье Лии", "Поло"}},
		{fmt.Sprintf("?owner=%d", ivanMe.User.ID), []string{"Брюки", "Поло"}},
		{fmt.Sprintf("?owner=%d", liyaMe.User.ID), []string{"Бельё", "Платье Лии"}},
		{"?state=dirty", []string{"Бельё", "Поло"}},
		{fmt.Sprintf("?state=dirty&owner=%d", liyaMe.User.ID), []string{"Бельё"}},
		{"?state=in_load", []string{}},
	}
	for _, tc := range cases {
		var items []itemDTO
		ivan.expect(http.StatusOK, http.MethodGet, "/api/items"+tc.query, nil, &items)
		names := []string{}
		for _, it := range items {
			names = append(names, it.Name)
		}
		if strings.Join(names, ",") != strings.Join(tc.want, ",") {
			t.Errorf("%q: got %v, want %v", tc.query, names, tc.want)
		}
	}
	for _, q := range []string{"?owner=abc", "?state=wet"} {
		if r := ivan.do(http.MethodGet, "/api/items"+q, nil); r.status != http.StatusBadRequest {
			t.Errorf("%s: %d", q, r.status)
		}
	}
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func multipartBody(t *testing.T, field string, data []byte) (string, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile(field, "photo.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return mw.FormDataContentType(), &buf
}

func TestPhotoUpload(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup("Иван")
	it := createItem(t, c, map[string]any{"name": "Поло", "category": "polo", "color": "dark", "fabric": "cotton"})
	path := fmt.Sprintf("/api/items/%d/photo", it.ID)

	ct, body := multipartBody(t, "photo", pngBytes(t))
	r := c.raw(http.MethodPost, path, ct, body)
	if r.status != http.StatusOK {
		t.Fatalf("upload: %d %s", r.status, r.body)
	}
	var withPhoto itemDTO
	r.decode(t, &withPhoto)
	if !strings.HasPrefix(withPhoto.PhotoURL, "/api/uploads/") || !strings.HasSuffix(withPhoto.PhotoURL, ".png") {
		t.Fatalf("photo url = %q", withPhoto.PhotoURL)
	}
	file := strings.TrimPrefix(withPhoto.PhotoURL, "/api/uploads/")
	if _, err := os.Stat(filepath.Join(env.api.UploadDir, file)); err != nil {
		t.Fatalf("file not stored: %v", err)
	}

	got := c.do(http.MethodGet, withPhoto.PhotoURL, nil)
	if got.status != http.StatusOK || got.header.Get("Content-Type") != "image/png" || !bytes.Equal(got.body, pngBytes(t)) {
		t.Fatalf("serve: %d %s", got.status, got.header.Get("Content-Type"))
	}
	stranger, _ := env.signup("Чужой")
	if r := stranger.do(http.MethodGet, withPhoto.PhotoURL, nil); r.status != http.StatusNotFound {
		t.Fatalf("stranger can read photo: %d", r.status)
	}
	if r := env.client().do(http.MethodGet, withPhoto.PhotoURL, nil); r.status != http.StatusUnauthorized {
		t.Fatalf("anonymous can read photo: %d", r.status)
	}
	if r := c.do(http.MethodGet, "/api/uploads/..%2Fsl.db", nil); r.status != http.StatusNotFound {
		t.Fatalf("traversal: %d", r.status)
	}

	// Replacing the photo removes the old file.
	ct, body = multipartBody(t, "photo", append([]byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00"), make([]byte, 64)...))
	r = c.raw(http.MethodPost, path, ct, body)
	var replaced itemDTO
	r.decode(t, &replaced)
	if r.status != http.StatusOK || !strings.HasSuffix(replaced.PhotoURL, ".jpg") {
		t.Fatalf("jpeg upload: %d %s", r.status, r.body)
	}
	if _, err := os.Stat(filepath.Join(env.api.UploadDir, file)); !os.IsNotExist(err) {
		t.Fatalf("old photo must be removed: %v", err)
	}

	webp := append([]byte("RIFF\x24\x00\x00\x00WEBPVP8 "), make([]byte, 32)...)
	ct, body = multipartBody(t, "photo", webp)
	if r := c.raw(http.MethodPost, path, ct, body); r.status != http.StatusOK {
		t.Fatalf("webp upload: %d %s", r.status, r.body)
	}

	ct, body = multipartBody(t, "photo", []byte("GIF89a not allowed"))
	if r := c.raw(http.MethodPost, path, ct, body); r.status != http.StatusUnsupportedMediaType {
		t.Fatalf("gif: %d", r.status)
	}
	big := append(pngBytes(t), make([]byte, MaxPhotoBytes)...)
	ct, body = multipartBody(t, "photo", big)
	if r := c.raw(http.MethodPost, path, ct, body); r.status != http.StatusRequestEntityTooLarge {
		t.Fatalf("too big: %d", r.status)
	}
	ct, body = multipartBody(t, "file", pngBytes(t))
	if r := c.raw(http.MethodPost, path, ct, body); r.status != http.StatusBadRequest {
		t.Fatalf("wrong field: %d", r.status)
	}

	// Deleting the item removes its photo.
	var final itemDTO
	c.expect(http.StatusOK, http.MethodGet, fmt.Sprintf("/api/items/%d", it.ID), nil, &final)
	c.expect(http.StatusNoContent, http.MethodDelete, fmt.Sprintf("/api/items/%d", it.ID), nil, nil)
	if _, err := os.Stat(filepath.Join(env.api.UploadDir, strings.TrimPrefix(final.PhotoURL, "/api/uploads/"))); !os.IsNotExist(err) {
		t.Fatalf("photo must be removed with item: %v", err)
	}
}
