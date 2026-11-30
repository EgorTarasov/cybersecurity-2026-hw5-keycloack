package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"slices"
	"sync"
	"time"
)

const (
	CookieName   = "tainik_session"
	anonymousTTL = time.Hour
)

type User struct {
	Subject       string
	Username      string
	Name          string
	Email         string
	EmailVerified bool
	Roles         []string
	AuthTime      time.Time
}

func (u *User) HasRole(role string) bool {
	return u != nil && slices.Contains(u.Roles, role)
}

type Session struct {
	ID   string
	CSRF string

	State    string
	Nonce    string
	Verifier string
	Next     string

	User         *User
	IDToken      string
	RefreshToken string
	TokenExpiry  time.Time

	Expires time.Time
}

type Store struct {
	mu       sync.Mutex
	sessions map[string]Session
	domain   string
}

func NewStore(cookieDomain string) *Store {
	return &Store{sessions: map[string]Session{}, domain: cookieDomain}
}

func (st *Store) get(id string) (Session, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	s, ok := st.sessions[id]
	if ok && time.Now().After(s.Expires) {
		delete(st.sessions, id)
		return Session{}, false
	}
	return s, ok
}

func (st *Store) Save(s Session) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.sessions[s.ID] = s
}

func (st *Store) delete(id string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	delete(st.sessions, id)
}

func (st *Store) Rotate(w http.ResponseWriter, s Session) Session {
	st.delete(s.ID)
	s.ID, s.CSRF = randomToken(), randomToken()
	st.Save(s)
	st.setCookie(w, s)
	return s
}

func (st *Store) Destroy(w http.ResponseWriter, s Session) {
	st.delete(s.ID)
	http.SetCookie(w, st.cookie("", -1))
}

func (st *Store) Cleanup(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			st.mu.Lock()
			for id, s := range st.sessions {
				if now.After(s.Expires) {
					delete(st.sessions, id)
				}
			}
			st.mu.Unlock()
		}
	}
}

func (st *Store) setCookie(w http.ResponseWriter, s Session) {
	http.SetCookie(w, st.cookie(s.ID, int(time.Until(s.Expires).Seconds())))
}

func (st *Store) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    value,
		Domain:   st.domain,
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

type sessionKey struct{}

func SessionFrom(ctx context.Context) Session {
	s, _ := ctx.Value(sessionKey{}).(Session)
	return s
}

func withSession(ctx context.Context, s Session) context.Context {
	return context.WithValue(ctx, sessionKey{}, s)
}

func (st *Store) load(w http.ResponseWriter, r *http.Request) Session {
	if c, err := r.Cookie(CookieName); err == nil {
		if s, ok := st.get(c.Value); ok {
			return s
		}
	}
	s := Session{ID: randomToken(), CSRF: randomToken(), Expires: time.Now().Add(anonymousTTL)}
	st.Save(s)
	st.setCookie(w, s)
	return s
}

func randomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func WithSessionForTest(ctx context.Context, s Session) context.Context {
	return withSession(ctx, s)
}
