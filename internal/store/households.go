package store

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/Neiz-Kap/smart-laundry/internal/store/db"
)

// ErrInviteUnusable is returned for unknown, used or expired invites.
var ErrInviteUnusable = errors.New("invite is invalid, used or expired")

// Session and invite lifetimes.
const (
	SessionTTL = 365 * 24 * time.Hour
	InviteTTL  = 7 * 24 * time.Hour
)

const sessionSecretKey = "session_secret"

// RandomToken returns a URL-safe random token with 32 bytes of entropy.
func RandomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// SessionSecret returns the secret used to hash session tokens: the given
// configured value or, when empty, a random secret generated once and kept in
// the database so that sessions survive restarts.
func (s *Store) SessionSecret(ctx context.Context, configured string) ([]byte, error) {
	if configured != "" {
		return []byte(configured), nil
	}
	if err := s.Q.PutSettingIfAbsent(ctx, db.PutSettingIfAbsentParams{Key: sessionSecretKey, Value: RandomToken()}); err != nil {
		return nil, err
	}
	v, err := s.Q.GetSetting(ctx, sessionSecretKey)
	if err != nil {
		return nil, err
	}
	return []byte(v), nil
}

// HashToken derives the stored session key from a cookie token.
func HashToken(secret []byte, token string) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(token))
	return hex.EncodeToString(mac.Sum(nil))
}

// Account is a user with their household.
type Account struct {
	User      db.User
	Household db.Household
}

// CreateHousehold creates a household, its first user and the built-in
// hand-wash machine.
func (s *Store) CreateHousehold(ctx context.Context, name, displayName string) (Account, error) {
	var acc Account
	err := s.Tx(ctx, func(q *db.Queries) error {
		hh, err := q.CreateHousehold(ctx, name)
		if err != nil {
			return err
		}
		u, err := q.CreateUser(ctx, db.CreateUserParams{HouseholdID: hh.ID, DisplayName: displayName})
		if err != nil {
			return err
		}
		if _, err := CreateHandWashMachine(ctx, q, hh.ID); err != nil {
			return err
		}
		acc = Account{User: u, Household: hh}
		return nil
	})
	return acc, err
}

// CreateInvite creates a single-use invite into the user's household.
func (s *Store) CreateInvite(ctx context.Context, u db.User, now time.Time) (db.Invite, error) {
	return s.Q.CreateInvite(ctx, db.CreateInviteParams{
		Token:       RandomToken(),
		HouseholdID: u.HouseholdID,
		CreatedBy:   u.ID,
		ExpiresAt:   now.Add(InviteTTL).Unix(),
	})
}

// InviteHousehold returns the household of a usable invite.
func (s *Store) InviteHousehold(ctx context.Context, token string, now time.Time) (db.Household, error) {
	inv, err := s.Q.GetInvite(ctx, token)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Household{}, ErrInviteUnusable
	}
	if err != nil {
		return db.Household{}, err
	}
	if inv.UsedBy != nil || inv.UsedAt != nil || inv.ExpiresAt <= now.Unix() {
		return db.Household{}, ErrInviteUnusable
	}
	return s.Q.GetHousehold(ctx, inv.HouseholdID)
}

// AcceptInvite consumes an invite and creates a new user in its household.
func (s *Store) AcceptInvite(ctx context.Context, token, displayName string, now time.Time) (Account, error) {
	var acc Account
	err := s.Tx(ctx, func(q *db.Queries) error {
		inv, err := q.GetInvite(ctx, token)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInviteUnusable
		}
		if err != nil {
			return err
		}
		u, err := q.CreateUser(ctx, db.CreateUserParams{HouseholdID: inv.HouseholdID, DisplayName: displayName})
		if err != nil {
			return err
		}
		n, err := q.UseInvite(ctx, db.UseInviteParams{UsedBy: &u.ID, Token: token, ExpiresAt: now.Unix()})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrInviteUnusable
		}
		hh, err := q.GetHousehold(ctx, inv.HouseholdID)
		if err != nil {
			return err
		}
		acc = Account{User: u, Household: hh}
		return nil
	})
	return acc, err
}

// CreateSession stores a new session for user and returns the cookie token.
func (s *Store) CreateSession(ctx context.Context, secret []byte, userID int64, now time.Time) (string, error) {
	token := RandomToken()
	err := s.Q.CreateSession(ctx, db.CreateSessionParams{
		TokenHash: HashToken(secret, token),
		UserID:    userID,
		ExpiresAt: now.Add(SessionTTL).Unix(),
	})
	return token, err
}

// SessionUser resolves a cookie token to its user.
func (s *Store) SessionUser(ctx context.Context, secret []byte, token string, now time.Time) (db.User, error) {
	u, err := s.Q.GetSessionUser(ctx, db.GetSessionUserParams{TokenHash: HashToken(secret, token), ExpiresAt: now.Unix()})
	return u, notFound(err)
}

// DeleteSession removes a session.
func (s *Store) DeleteSession(ctx context.Context, secret []byte, token string) error {
	return s.Q.DeleteSession(ctx, HashToken(secret, token))
}
