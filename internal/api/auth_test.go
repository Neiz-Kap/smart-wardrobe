package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Neiz-Kap/smart-laundry/internal/care"
	"github.com/Neiz-Kap/smart-laundry/internal/store/db"
)

func TestHouseholdInviteFlow(t *testing.T) {
	env := newEnv(t)

	ivan := env.client()
	res := ivan.do(http.MethodPost, "/api/households", map[string]string{"name": "Квартира", "display_name": "  Иван "})
	if res.status != http.StatusCreated {
		t.Fatalf("create household: %d %s", res.status, res.body)
	}
	cookie := res.header.Get("Set-Cookie")
	for _, attr := range []string{SessionCookie + "=", "HttpOnly", "SameSite=Lax", "Path=/"} {
		if !strings.Contains(cookie, attr) {
			t.Fatalf("cookie %q misses %s", cookie, attr)
		}
	}
	var me meDTO
	res.decode(t, &me)
	if me.User.DisplayName != "Иван" || me.Household.Name != "Квартира" || len(me.Members) != 1 {
		t.Fatalf("me = %+v", me)
	}

	var got meDTO
	ivan.expect(http.StatusOK, http.MethodGet, "/api/me", nil, &got)
	if got.User.ID != me.User.ID {
		t.Fatalf("GET /me = %+v", got)
	}

	var inv inviteDTO
	ivan.expect(http.StatusCreated, http.MethodPost, fmt.Sprintf("/api/households/%d/invites", me.Household.ID), nil, &inv)
	if inv.Token == "" || inv.Path != "/invite/"+inv.Token {
		t.Fatalf("invite = %+v", inv)
	}

	liya := env.client()
	var info map[string]householdDTO
	liya.expect(http.StatusOK, http.MethodGet, "/api/invites/"+inv.Token, nil, &info)
	if info["household"].Name != "Квартира" {
		t.Fatalf("invite info = %+v", info)
	}
	var liyaMe meDTO
	liya.expect(http.StatusCreated, http.MethodPost, "/api/invites/"+inv.Token+"/accept", map[string]string{"display_name": "Лия"}, &liyaMe)
	if liyaMe.Household.ID != me.Household.ID || liyaMe.User.DisplayName != "Лия" || len(liyaMe.Members) != 2 {
		t.Fatalf("liya = %+v", liyaMe)
	}
	liya.expect(http.StatusOK, http.MethodGet, "/api/me", nil, &liyaMe)
	ivan.expect(http.StatusOK, http.MethodGet, "/api/me", nil, &got)
	if len(got.Members) != 2 || got.Members[1].DisplayName != "Лия" {
		t.Fatalf("members = %+v", got.Members)
	}

	// Single use.
	third := env.client()
	if r := third.do(http.MethodPost, "/api/invites/"+inv.Token+"/accept", map[string]string{"display_name": "Гость"}); r.status != http.StatusNotFound {
		t.Fatalf("second accept: %d", r.status)
	}
	if r := third.do(http.MethodGet, "/api/invites/"+inv.Token, nil); r.status != http.StatusNotFound {
		t.Fatalf("used invite info: %d", r.status)
	}
	if r := third.do(http.MethodGet, "/api/me", nil); r.status != http.StatusUnauthorized {
		t.Fatalf("failed accept must not log in: %d", r.status)
	}

	// Logout ends the session.
	if r := liya.do(http.MethodPost, "/api/logout", nil); r.status != http.StatusNoContent {
		t.Fatalf("logout: %d", r.status)
	}
	if r := liya.do(http.MethodGet, "/api/me", nil); r.status != http.StatusUnauthorized {
		t.Fatalf("after logout: %d", r.status)
	}
}

func TestSecureCookieBehindProxy(t *testing.T) {
	env := newEnv(t)
	env.api.SecureCookie = true
	r := env.client().do(http.MethodPost, "/api/households", map[string]string{"display_name": "Иван"})
	if r.status != http.StatusCreated || !strings.Contains(r.header.Get("Set-Cookie"), "Secure") {
		t.Fatalf("cookie = %q", r.header.Get("Set-Cookie"))
	}
}

func TestInviteExpires(t *testing.T) {
	env := newEnv(t)
	c, me := env.signup("Иван")
	var inv inviteDTO
	c.expect(http.StatusCreated, http.MethodPost, fmt.Sprintf("/api/households/%d/invites", me.Household.ID), nil, &inv)
	env.now = env.now.Add(8 * 24 * time.Hour)
	if r := env.client().do(http.MethodPost, "/api/invites/"+inv.Token+"/accept", map[string]string{"display_name": "Лия"}); r.status != http.StatusNotFound {
		t.Fatalf("expired invite: %d %s", r.status, r.body)
	}
}

func TestSessionExpires(t *testing.T) {
	env := newEnv(t)
	c, _ := env.signup("Иван")
	env.now = env.now.Add(366 * 24 * time.Hour)
	if r := c.do(http.MethodGet, "/api/me", nil); r.status != http.StatusUnauthorized {
		t.Fatalf("expired session: %d", r.status)
	}
}

func TestValidation(t *testing.T) {
	env := newEnv(t)
	c := env.client()
	cases := []struct {
		body any
		want int
	}{
		{map[string]string{"display_name": "   "}, http.StatusUnprocessableEntity},
		{map[string]string{"display_name": strings.Repeat("я", 41)}, http.StatusUnprocessableEntity},
		{map[string]string{"display_name": "Иван", "name": strings.Repeat("д", 61)}, http.StatusUnprocessableEntity},
		{map[string]any{"display_name": "Иван", "unknown": 1}, http.StatusBadRequest},
		{nil, http.StatusBadRequest},
	}
	for i, tc := range cases {
		if r := c.do(http.MethodPost, "/api/households", tc.body); r.status != tc.want {
			t.Errorf("case %d: status %d, want %d (%s)", i, r.status, tc.want, r.body)
		}
	}
	var me meDTO
	c.expect(http.StatusCreated, http.MethodPost, "/api/households", map[string]string{"display_name": "Иван"}, &me)
	if me.Household.Name != "Наш дом" {
		t.Fatalf("default household name = %q", me.Household.Name)
	}
	if r := c.do(http.MethodPost, "/api/invites/whatever/accept", map[string]string{"display_name": ""}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("empty accept name: %d", r.status)
	}
}

func TestUnauthenticatedRoutes(t *testing.T) {
	env := newEnv(t)
	anon := env.client()
	protected := []struct{ method, path string }{
		{http.MethodGet, "/api/me"},
		{http.MethodPost, "/api/logout"},
		{http.MethodPost, "/api/households/1/invites"},
		{http.MethodGet, "/api/items/1"},
	}
	for _, p := range protected {
		if r := anon.do(p.method, p.path, nil); r.status != http.StatusUnauthorized {
			t.Errorf("%s %s: %d, want 401", p.method, p.path, r.status)
		}
	}
	// Garbage cookie.
	anon.http.Jar.SetCookies(mustURL(t, env.srv.URL), []*http.Cookie{{Name: SessionCookie, Value: "forged"}})
	if r := anon.do(http.MethodGet, "/api/me", nil); r.status != http.StatusUnauthorized {
		t.Errorf("forged cookie: %d", r.status)
	}
	if r := anon.do(http.MethodGet, "/api/health", nil); r.status != http.StatusOK {
		t.Errorf("health must be public: %d", r.status)
	}
}

func TestHouseholdIsolation(t *testing.T) {
	env := newEnv(t)
	a, _ := env.signup("Иван")
	b, meB := env.signup("Пётр")

	// Household A cannot invite into household B.
	if r := a.do(http.MethodPost, fmt.Sprintf("/api/households/%d/invites", meB.Household.ID), nil); r.status != http.StatusNotFound {
		t.Fatalf("foreign invite: %d", r.status)
	}

	// An item of household B is invisible to household A.
	l := care.DefaultLabel(care.CategoryTShirt, care.FabricCotton)
	item, err := env.api.Store.Q.CreateItem(context.Background(), db.CreateItemParams{
		HouseholdID: meB.Household.ID, OwnerID: meB.User.ID, Name: "Футболка Петра", Category: "tshirt", Color: "white",
		Fabric: "cotton", WearsBeforeWash: 1, State: "clean", CareMethod: "machine", WeightG: 200,
		WashMaxTempC: int64(l.Wash.MaxTempC), WashMode: string(l.Wash.Mode), Bleach: string(l.Bleach), Tumble: string(l.Dry.Tumble),
		NaturalDry: string(l.Dry.Natural), IronMax: int64(l.IronMax), DryCleanAllowed: true, WetCleanAllowed: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/items/%d", item.ID)
	b.expect(http.StatusOK, http.MethodGet, path, nil, nil)
	if r := a.do(http.MethodGet, path, nil); r.status != http.StatusNotFound {
		t.Fatalf("household A sees B's item: %d %s", r.status, r.body)
	}

}
