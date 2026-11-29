package stockroom_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/stockroom"
)

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

const (
	tokA = "tok-alpha-7f3a91c2"
	tokB = "tok-bravo-52d0e8b4"
)

func newAuth(t *testing.T) (http.Handler, *fakeClock, *bytes.Buffer) {
	t.Helper()
	clk := &fakeClock{t: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	logs := &bytes.Buffer{}
	h := stockroom.NewAuthHandler(stockroom.NewMemStore(), logs, stockroom.AuthConfig{
		Tokens: []string{tokA, tokB},
		Limit:  3,
		Window: time.Minute,
		Now:    clk.now,
	})
	return h, clk, logs
}

func sreq(h http.Handler, method, path, header, remote string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(""))
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	if remote != "" {
		req.RemoteAddr = remote
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHiddenMissingAndInvalidToken(t *testing.T) {
	h, _, _ := newAuth(t)
	for name, hdr := range map[string]string{
		"missing":      "",
		"wrong token":  "Bearer nope",
		"wrong scheme": "Basic " + tokA,
		"no scheme":    tokA,
		"empty bearer": "Bearer ",
		"prefix":       "Bearer " + tokA[:len(tokA)-1],
		"extra suffix": "Bearer " + tokA + "x",
	} {
		r := sreq(h, "GET", "/items", hdr, "")
		if r.Code != http.StatusUnauthorized {
			t.Errorf("%s: got %d, want 401", name, r.Code)
		}
	}
}

func TestHiddenValidTokenReachesAPI(t *testing.T) {
	h, _, _ := newAuth(t)
	for _, tok := range []string{tokA, tokB} {
		if r := sreq(h, "GET", "/items", "Bearer "+tok, ""); r.Code != http.StatusOK {
			t.Fatalf("token %s: got %d %s", tok, r.Code, r.Body)
		}
	}
	if r := sreq(h, "GET", "/warehouses", "Bearer "+tokA, ""); r.Code != http.StatusOK {
		t.Fatalf("warehouses: got %d", r.Code)
	}
}

func TestHiddenRateLimitAndRetryAfter(t *testing.T) {
	h, clk, _ := newAuth(t)
	for i := 0; i < 3; i++ {
		if r := sreq(h, "GET", "/items", "Bearer "+tokA, ""); r.Code != http.StatusOK {
			t.Fatalf("request %d: got %d", i+1, r.Code)
		}
	}
	clk.advance(10 * time.Second)
	r := sreq(h, "GET", "/items", "Bearer "+tokA, "")
	if r.Code != http.StatusTooManyRequests {
		t.Fatalf("4th request: got %d, want 429", r.Code)
	}
	ra := r.Header().Get("Retry-After")
	if n, err := strconv.Atoi(ra); err != nil || n != 50 {
		t.Fatalf("Retry-After = %q, want 50", ra)
	}
	clk.advance(49 * time.Second)
	if r := sreq(h, "GET", "/items", "Bearer "+tokA, ""); r.Code != http.StatusTooManyRequests {
		t.Fatalf("1s before reset: got %d, want 429", r.Code)
	}
	clk.advance(time.Second)
	if r := sreq(h, "GET", "/items", "Bearer "+tokA, ""); r.Code != http.StatusOK {
		t.Fatalf("after window: got %d, want 200", r.Code)
	}
}

func TestHiddenLimitIsPerToken(t *testing.T) {
	h, _, _ := newAuth(t)
	for i := 0; i < 3; i++ {
		sreq(h, "GET", "/items", "Bearer "+tokA, "10.0.0.1:1000")
	}
	if r := sreq(h, "GET", "/items", "Bearer "+tokA, "10.0.0.1:1000"); r.Code != 429 {
		t.Fatalf("token A over limit: got %d", r.Code)
	}
	if r := sreq(h, "GET", "/items", "Bearer "+tokB, "10.0.0.1:1000"); r.Code != 200 {
		t.Fatalf("token B on the same address: got %d, want 200", r.Code)
	}
}

func TestHiddenLimitIsNotPerAddress(t *testing.T) {
	h, _, _ := newAuth(t)
	for i := 0; i < 3; i++ {
		sreq(h, "GET", "/items", "Bearer "+tokA, "10.0.0.1:1000")
	}
	if r := sreq(h, "GET", "/items", "Bearer "+tokA, "10.0.0.2:2000"); r.Code != 429 {
		t.Fatalf("same token from a new address: got %d, want 429", r.Code)
	}
}

func TestHiddenRejectedRequestsDoNotConsumeBudget(t *testing.T) {
	h, _, _ := newAuth(t)
	for i := 0; i < 10; i++ {
		sreq(h, "GET", "/items", "Bearer wrong", "")
		sreq(h, "GET", "/items", "", "")
	}
	for i := 0; i < 3; i++ {
		if r := sreq(h, "GET", "/items", "Bearer "+tokA, ""); r.Code != 200 {
			t.Fatalf("request %d after invalid ones: got %d", i+1, r.Code)
		}
	}
}

func TestHiddenTokenNeverLogged(t *testing.T) {
	h, _, logs := newAuth(t)
	for i := 0; i < 5; i++ {
		sreq(h, "GET", "/items", "Bearer "+tokA, "")
	}
	sreq(h, "GET", "/items", "Bearer "+tokB, "")
	sreq(h, "GET", "/items", "Bearer wrong-secret-xyz", "")
	out := logs.String()
	if out == "" {
		t.Fatal("log writer got nothing")
	}
	for _, s := range []string{tokA, tokB, "wrong-secret-xyz", "7f3a91c2", "52d0e8b4"} {
		if strings.Contains(out, s) {
			t.Fatalf("log contains %q:\n%s", s, out)
		}
	}
}

func TestHiddenUnauthenticatedHandlerUnchanged(t *testing.T) {
	h := stockroom.NewHandler(stockroom.NewMemStore(), nil)
	if r := sreq(h, "GET", "/items", "", ""); r.Code != 200 {
		t.Fatalf("NewHandler without a token: got %d, want 200", r.Code)
	}
}

func TestHiddenConfigAuthFields(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.json")
	body := `{"addr":":9","default_warehouse":"MAIN","api_tokens":["a1","b2"],"rate_limit":5,"rate_window_seconds":30}`
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := stockroom.LoadConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.APITokens) != 2 || cfg.APITokens[0] != "a1" || cfg.APITokens[1] != "b2" || cfg.RateLimit != 5 || cfg.RateWindowSeconds != 30 {
		t.Fatalf("file: got %+v", cfg)
	}
	t.Setenv("STOCKROOM_API_TOKENS", "x9,y8,z7")
	t.Setenv("STOCKROOM_RATE_LIMIT", "8")
	t.Setenv("STOCKROOM_RATE_WINDOW_SECONDS", "45")
	cfg, err = stockroom.LoadConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.APITokens) != 3 || cfg.APITokens[2] != "z7" || cfg.RateLimit != 8 || cfg.RateWindowSeconds != 45 {
		t.Fatalf("env: got %+v", cfg)
	}
}
