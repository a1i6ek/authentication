package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

// transaction is one sign-in in progress, kept on the server and named by an
// opaque cookie, so the state, nonce and PKCE verifier never reach the
// browser and two sign-ins at once never share one.
type transaction struct {
	State       string    `json:"state"`
	Nonce       string    `json:"nonce"`
	Verifier    string    `json:"verifier"`
	RedirectURI string    `json:"redirect_uri"`
	ClientID    string    `json:"client_id"`
	Created     time.Time `json:"created"`
}

// session is one signed-in person. The tokens never leave the server; the
// browser holds only the session's opaque id.
type session struct {
	Subject      string    `json:"sub"`
	Email        string    `json:"email"`
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	IDToken      string    `json:"id_token"`
	Expiry       time.Time `json:"expiry"`
	// CSRF is the token every state-changing form posts back.
	CSRF    string    `json:"csrf"`
	Created time.Time `json:"created"`
}

const (
	transactionLifetime = 10 * time.Minute
	// A session ends after this long unused, and after absoluteLifetime
	// whatever happens.
	idleLifetime     = 30 * time.Minute
	absoluteLifetime = 12 * time.Hour
	refreshLockTTL   = 15 * time.Second
)

func random() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // the system's random source is broken: nothing is safe
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// sealer encrypts sessions at rest (AES-256-GCM), so the tokens in Redis are
// no use to whoever reads its memory or a backup without the key.
type sealer struct{ aead cipher.AEAD }

func newSealer(key []byte) (*sealer, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("SESSION_KEY must be 32 bytes, base64 encoded (openssl rand -base64 32)")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &sealer{aead: aead}, nil
}

// seal binds the ciphertext to its key name, so a sealed value moved to
// another key does not open.
func (s *sealer) seal(name string, value any) ([]byte, error) {
	plain, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return s.aead.Seal(nonce, nonce, plain, []byte(name)), nil
}

func (s *sealer) open(name string, sealed []byte, into any) error {
	size := s.aead.NonceSize()
	if len(sealed) < size {
		return errors.New("sealed value too short")
	}
	plain, err := s.aead.Open(nil, sealed[:size], sealed[size:], []byte(name))
	if err != nil {
		return err
	}
	return json.Unmarshal(plain, into)
}

// sessions keeps transactions and sessions in the store, sealed.
type sessions struct {
	kv     kv
	sealer *sealer
	secure bool
	oauth  *oauth2.Config
}

func txKey(id string) string      { return "go-app:tx:" + id }
func sessionKey(id string) string { return "go-app:session:" + id }
func lockKey(id string) string    { return "go-app:refresh-lock:" + id }

// cookieName gives a cookie the __Host- prefix over https: the browser then
// takes it only from this exact origin, Secure, for the whole site.
func (s *sessions) cookieName(base string) string {
	if s.secure {
		return "__Host-go_" + base
	}
	return "go_" + base
}

func (s *sessions) setCookie(w http.ResponseWriter, base, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: s.cookieName(base), Value: value, Path: "/",
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode, MaxAge: maxAge,
	})
}

func (s *sessions) cookie(r *http.Request, base string) string {
	if c, err := r.Cookie(s.cookieName(base)); err == nil {
		return c.Value
	}
	return ""
}

// begin records a new sign-in and returns its cookie value.
func (s *sessions) begin(ctx context.Context, tx transaction) (string, error) {
	id := random()
	sealed, err := s.sealer.seal(txKey(id), tx)
	if err != nil {
		return "", err
	}
	return id, s.kv.Set(ctx, txKey(id), sealed, transactionLifetime)
}

// consume takes a sign-in once: a second callback with the same cookie, a
// replay, finds nothing.
func (s *sessions) consume(ctx context.Context, id string) (transaction, error) {
	var tx transaction
	if id == "" {
		return tx, errMissing
	}
	sealed, err := s.kv.GetDel(ctx, txKey(id))
	if err != nil {
		return tx, err
	}
	if err := s.sealer.open(txKey(id), sealed, &tx); err != nil {
		return tx, err
	}
	if time.Since(tx.Created) > transactionLifetime {
		return tx, errMissing
	}
	return tx, nil
}

// create starts a session under a new id: whatever id the browser had before
// signing in is never the signed-in one (no session fixation).
func (s *sessions) create(ctx context.Context, one session) (string, error) {
	one.Created = time.Now()
	one.CSRF = random()
	id := random()
	return id, s.save(ctx, id, one)
}

// save keeps the session for the idle lifetime, never past the absolute one.
func (s *sessions) save(ctx context.Context, id string, one session) error {
	ttl := min(idleLifetime, time.Until(one.Created.Add(absoluteLifetime)))
	if ttl <= 0 {
		return s.kv.Del(ctx, sessionKey(id))
	}
	sealed, err := s.sealer.seal(sessionKey(id), one)
	if err != nil {
		return err
	}
	return s.kv.Set(ctx, sessionKey(id), sealed, ttl)
}

// load finds the request's session and extends its idle lifetime.
func (s *sessions) load(ctx context.Context, id string) (session, bool, error) {
	var one session
	if id == "" {
		return one, false, nil
	}
	sealed, err := s.kv.Get(ctx, sessionKey(id))
	if errors.Is(err, errMissing) {
		return one, false, nil
	}
	if err != nil {
		return one, false, err
	}
	if err := s.sealer.open(sessionKey(id), sealed, &one); err != nil {
		// Sealed under another key, or tampered with: no session.
		return one, false, nil
	}
	if time.Since(one.Created) > absoluteLifetime {
		return one, false, s.kv.Del(ctx, sessionKey(id))
	}
	return one, true, s.save(ctx, id, one)
}

func (s *sessions) end(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	return s.kv.Del(ctx, sessionKey(id))
}

// fresh returns an access token good for at least half a minute more,
// refreshing it first if not. One refresh at a time per session, across
// every instance: the lock is in the shared store, and whoever waits reads
// the tokens the holder saved instead of spending the old refresh token,
// which the provider would take as a replay.
func (s *sessions) fresh(ctx context.Context, id string) (session, error) {
	one, ok, err := s.load(ctx, id)
	if err != nil || !ok {
		return one, errors.Join(errMissing, err)
	}
	if time.Until(one.Expiry) > 30*time.Second || one.RefreshToken == "" {
		return one, nil
	}

	holder := []byte(random())
	for attempt := 0; ; attempt++ {
		took, err := s.kv.SetNX(ctx, lockKey(id), holder, refreshLockTTL)
		if err != nil {
			return one, err
		}
		if took {
			break
		}
		if attempt >= 50 {
			return one, errors.New("another refresh of this session did not finish")
		}
		select {
		case <-ctx.Done():
			return one, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	defer func() { _ = s.kv.DelIf(context.WithoutCancel(ctx), lockKey(id), holder) }()

	// Another request may have refreshed while this one waited.
	one, ok, err = s.load(ctx, id)
	if err != nil || !ok {
		return one, errors.Join(errMissing, err)
	}
	if time.Until(one.Expiry) > 30*time.Second {
		return one, nil
	}

	renewed, err := s.oauth.TokenSource(ctx, &oauth2.Token{RefreshToken: one.RefreshToken}).Token()
	if err != nil {
		// Refused (revoked, expired, or a reuse the provider caught): the
		// session cannot go on.
		_ = s.end(ctx, id)
		return one, fmt.Errorf("refreshing the session: %w", err)
	}
	one.AccessToken, one.Expiry = renewed.AccessToken, renewed.Expiry
	if renewed.RefreshToken != "" {
		// Rotated: the old one is spent, keep only the new.
		one.RefreshToken = renewed.RefreshToken
	}
	return one, s.save(ctx, id, one)
}
