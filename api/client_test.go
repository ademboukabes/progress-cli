package api

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetSetramCard(t *testing.T) {
	tests := []struct {
		name, body string
		status     int
		wantQR     string
		wantErr    bool
	}{
		{"card", `{"qrCodeCardSetram":"QR","dateExpirationCardSetram":"2027-08-31"}`, 200, "QR", false},
		{"null", `null`, 200, "", false},
		{"empty body", ``, 200, "", false},
		{"null fields", `{"qrCodeCardSetram":null,"dateExpirationCardSetram":null}`, 200, "", false},
		{"unauthorized", ``, 401, "", true},
		{"server error", ``, 500, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/infos/getCardeTransportSetram/u-1/25" || r.Header.Get("authorization") != "tok" {
					t.Errorf("unexpected request %s", r.URL.Path)
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			c := NewClient()
			c.hosts = []string{srv.URL}
			c.SetToken("tok")
			card, err := c.GetSetramCard("u-1", 25)
			if (err != nil) != tt.wantErr || card.QRCode != tt.wantQR {
				t.Fatalf("card=%+v err=%v", card, err)
			}
			if (tt.status == 401) != errors.Is(err, ErrUnauthorized) {
				t.Errorf("status %d gave err=%v", tt.status, err)
			}
		})
	}
}

// deadHost returns the address of a server that is already closed, so that
// connecting to it fails like a refused handshake would.
func deadHost(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return srv.URL
}

func TestFallbackToOtherHost(t *testing.T) {
	retryDelay = 0
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()
	c := NewClient()
	c.hosts = []string{deadHost(t), srv.URL}
	if _, err := c.GetGroups(1); err != nil {
		t.Fatalf("should fall back to the working host: %v", err)
	}
	if _, err := c.GetGroups(1); err != nil || hits != 2 {
		t.Fatalf("hits=%d err=%v", hits, err)
	}
	if c.preferred.Load() != 1 {
		t.Error("the working host should be kept for the next requests")
	}
}

func TestLoginFallbackResendsBody(t *testing.T) {
	retryDelay = 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.Method != "POST" || !strings.Contains(string(b), `"username":"u1"`) || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("bad login request: %s %s", r.Method, b)
		}
		_, _ = w.Write([]byte(`{"token":"t"}`))
	}))
	defer srv.Close()
	c := NewClient()
	c.hosts = []string{deadHost(t), srv.URL}
	if tok, err := c.Login("u1", "p"); err != nil || tok != "t" {
		t.Fatalf("tok=%q err=%v", tok, err)
	}
}

func TestAllHostsDown(t *testing.T) {
	retryDelay = 0
	c := NewClient()
	c.hosts = []string{deadHost(t), deadHost(t)}
	_, err := c.GetGroups(1)
	if err == nil {
		t.Fatal("expected an error when no host answers")
	}
	if msg := err.Error(); !strings.Contains(msg, "cannot reach the PROGRES server") || strings.Contains(msg, "http://") {
		t.Errorf("want a plain message without the URL, got %q", msg)
	}
	if _, err := c.Login("u", "p"); err == nil || strings.Contains(err.Error(), "http://") {
		t.Errorf("login: want a plain message without the URL, got %v", err)
	}
}

func TestServerErrorIsNotRetried(t *testing.T) {
	retryDelay = 0
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	c := NewClient()
	c.hosts = []string{srv.URL, srv.URL}
	if _, err := c.GetGroups(1); err == nil || hits != 1 {
		t.Fatalf("hits=%d err=%v, want one request and an error", hits, err)
	}
}
