// Package authtest is a fake OIDC provider, for tests only.
package authtest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"
)

// ClientID is the client the provider signs its tokens for.
const ClientID = "client"

const (
	subject = "user-1"
	keyID   = "key"
)

// Provider signs anyone in at once, as one account a test chooses, and may be taken out of reach.
type Provider struct {
	server *httptest.Server
	key    *rsa.PrivateKey

	mu       sync.Mutex
	subject  string
	name     string
	email    string
	groups   []string
	disabled bool
	down     bool
	nonce    string
}

// New starts a provider whose account holds the groups given; it stops with the test.
func New(t *testing.T, groups ...string) *Provider {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p := &Provider{key: key, subject: subject, groups: groups}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", p.discovery)
	mux.HandleFunc("/keys", p.keys)
	mux.HandleFunc("/authorize", p.authorize)
	mux.HandleFunc("/token", p.token)
	mux.HandleFunc("/introspect", p.introspect)
	mux.HandleFunc("/userinfo", p.userinfo)
	p.server = httptest.NewServer(p.reachable(mux))
	p.server.Config.SetKeepAlivesEnabled(false)
	t.Cleanup(p.server.Close)
	return p
}

// URL is the issuer's address.
func (p *Provider) URL() string { return p.server.URL }

// AccessToken signs an access token of the account, to be sent as a bearer one.
func (p *Provider) AccessToken() string { return p.sign(nil) }

// Disable makes the provider answer that the account's tokens are not active any more.
func (p *Provider) Disable() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.disabled = true
}

// Down makes the provider answer 503 to everything until Up.
func (p *Provider) Down() { p.setDown(true) }

// Up ends what Down started.
func (p *Provider) Up() { p.setDown(false) }

// SignInAs changes the account signed in from now on, described by name and e-mail when given.
func (p *Provider) SignInAs(subject, name, email string, groups ...string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.subject, p.name, p.email, p.groups = subject, name, email, groups
}

func (p *Provider) setDown(down bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = down
}

func (p *Provider) reachable(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		down := p.down
		p.mu.Unlock()
		if down {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Close makes the provider unreachable.
func (p *Provider) Close() { p.server.Close() }

func (p *Provider) discovery(w http.ResponseWriter, _ *http.Request) {
	answer(w, map[string]any{
		"issuer":                                p.URL(),
		"authorization_endpoint":                p.URL() + "/authorize",
		"token_endpoint":                        p.URL() + "/token",
		"jwks_uri":                              p.URL() + "/keys",
		"userinfo_endpoint":                     p.URL() + "/userinfo",
		"introspection_endpoint":                p.URL() + "/introspect",
		"end_session_endpoint":                  p.URL() + "/end-session",
		"id_token_signing_alg_values_supported": []string{"RS256"},
	})
}

func (p *Provider) keys(w http.ResponseWriter, _ *http.Request) {
	exponent := binary.BigEndian.AppendUint32(nil, uint32(p.key.E))
	answer(w, map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "alg": "RS256", "use": "sig", "kid": keyID,
		"n": encode(p.key.N.Bytes()), "e": encode(exponent[1:]),
	}}})
}

func (p *Provider) authorize(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	p.mu.Lock()
	p.nonce = query.Get("nonce")
	p.mu.Unlock()
	back := url.Values{"code": {"code"}, "state": {query.Get("state")}}
	http.Redirect(w, r, query.Get("redirect_uri")+"?"+back.Encode(), http.StatusFound)
}

func (p *Provider) token(w http.ResponseWriter, _ *http.Request) {
	p.mu.Lock()
	nonce := p.nonce
	p.mu.Unlock()
	answer(w, map[string]any{
		"access_token": p.sign(nil),
		"id_token":     p.sign(map[string]any{"nonce": nonce}),
		"token_type":   "Bearer",
		"expires_in":   3600,
	})
}

func (p *Provider) introspect(w http.ResponseWriter, _ *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	answer(w, map[string]any{"active": !p.disabled})
}

func (p *Provider) userinfo(w http.ResponseWriter, _ *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	claims := map[string]any{"sub": p.subject, "groups": p.groups}
	if p.name != "" {
		claims["name"] = p.name
	}
	if p.email != "" {
		claims["email"] = p.email
	}
	answer(w, claims)
}

func (p *Provider) sign(extra map[string]any) string {
	p.mu.Lock()
	current := p.subject
	p.mu.Unlock()
	claims := map[string]any{
		"iss": p.URL(), "sub": current, "aud": ClientID,
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	}
	for name, value := range extra {
		claims[name] = value
	}
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": keyID})
	payload, _ := json.Marshal(claims)
	signed := encode(header) + "." + encode(payload)
	digest := sha256.Sum256([]byte(signed))
	signature, _ := rsa.SignPKCS1v15(rand.Reader, p.key, crypto.SHA256, digest[:])
	return signed + "." + encode(signature)
}

func encode(content []byte) string { return base64.RawURLEncoding.EncodeToString(content) }

func answer(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}
