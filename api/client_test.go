package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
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
			c.base = srv.URL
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
