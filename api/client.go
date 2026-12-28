package api

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/ademboukabes/progress-cli/i18n"
	"github.com/ademboukabes/progress-cli/models"
)

// defaultHosts are the two official addresses of the same PROGRES API:
// progres.mesrs.dz, and api-webetu.mesrs.dz, which the official app uses.
// When one refuses the connection, the other usually answers.
var defaultHosts = []string{"https://progres.mesrs.dz", "https://api-webetu.mesrs.dz"}

// maxAttempts is how many times a request is sent when the connection fails.
const maxAttempts = 3

// retryDelay is the pause before trying again.
var retryDelay = 300 * time.Millisecond

// ErrUnauthorized is returned when the stored token is no longer accepted.
// ErrUnauthorized means the server rejected the session token. Its message
// follows the interface language at the time it is shown.
var ErrUnauthorized error = unauthorizedError{}

type unauthorizedError struct{}

func (unauthorizedError) Error() string { return i18n.T("session expired, please log in again") }

// Client wraps HTTP interactions with the PROGRES API.
type Client struct {
	http  *http.Client
	token string
	hosts []string
	// preferred is the index in hosts of the last host that answered.
	preferred atomic.Int32
}

// NewClient creates a new API client with sensible timeouts.
func NewClient() *Client {
	// The PROGRES server randomly rejects handshakes that offer Go's default
	// post-quantum key exchange (ML-KEM), so only offer the classic curves.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{
		CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256, tls.CurveP384},
	}
	return &Client{
		http:  &http.Client{Timeout: 20 * time.Second, Transport: transport},
		hosts: defaultHosts,
	}
}

// SetToken configures the bearer token for subsequent requests.
func (c *Client) SetToken(token string) {
	c.token = token
}

// ---------------------------------------------------------------------------
// Authentication
// ---------------------------------------------------------------------------

// Login authenticates with username/password and returns the raw JWT token.
func (c *Client) Login(username, password string) (string, error) {
	body, _ := json.Marshal(map[string]string{
		"username": username,
		"password": password,
	})
	resp, err := c.do(func(host string) (*http.Request, error) {
		req, err := http.NewRequest("POST", host+"/api/authentication/v1/", bytes.NewReader(body))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
		}
		return req, err
	})
	if err != nil {
		return "", unreachable(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return "", errors.New(i18n.T("wrong student ID or password"))
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf(i18n.T("server error (%d)"), resp.StatusCode)
	}

	var result struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf(i18n.T("invalid response: %w"), err)
	}
	if result.Token == "" {
		return "", errors.New(i18n.T("empty token received"))
	}
	return result.Token, nil
}

// ParseJWTClaims extracts the payload from a JWT without signature verification.
func ParseJWTClaims(token string) (map[string]json.RawMessage, error) {
	parts := splitN(token, ".", 3)
	if len(parts) != 3 {
		return nil, errors.New("malformed JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decoding JWT: %w", err)
	}
	var claims map[string]json.RawMessage
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("parsing JWT: %w", err)
	}
	return claims, nil
}

func splitN(s, sep string, n int) []string {
	var parts []string
	for i := 0; i < n-1; i++ {
		idx := indexByte(s, sep[0])
		if idx < 0 {
			break
		}
		parts = append(parts, s[:idx])
		s = s[idx+1:]
	}
	parts = append(parts, s)
	return parts
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// do sends the request built by newReq. When the connection fails (refused
// TLS handshake, timeout...), it tries again, switching to the other host each
// time, and remembers the host that answered. A response from the server, even
// an error status, is returned as is: retrying would not change it.
func (c *Client) do(newReq func(host string) (*http.Request, error)) (*http.Response, error) {
	var lastErr error
	start := int(c.preferred.Load())
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(retryDelay)
		}
		i := (start + attempt) % len(c.hosts)
		req, err := newReq(c.hosts[i])
		if err != nil {
			return nil, err
		}
		resp, err := c.http.Do(req)
		if err == nil {
			c.preferred.Store(int32(i))
			return resp, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

// unreachable explains a connection failure in plain words. The URL is left
// out: the low-level cause is enough for a bug report.
func unreachable(err error) error {
	var uerr *url.Error
	if errors.As(err, &uerr) {
		err = uerr.Err
	}
	return fmt.Errorf(i18n.T("cannot reach the PROGRES server, it may be down or busy. Try again in a few minutes.\n\nDetails: %w"), err)
}

func (c *Client) get(path string) ([]byte, error) {
	resp, err := c.do(func(host string) (*http.Request, error) {
		req, err := http.NewRequest("GET", host+path, nil)
		if err == nil {
			req.Header.Set("authorization", c.token)
			req.Header.Set("Accept", "application/json")
		}
		return req, err
	})
	if err != nil {
		return nil, unreachable(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.New(i18n.T("resource not found"))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(i18n.T("API error (%d)"), resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf(i18n.T("reading response: %w"), err)
	}
	return data, nil
}

func decode[T any](data []byte) (T, error) {
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return v, fmt.Errorf("decoding JSON: %w", err)
	}
	return v, nil
}

// ---------------------------------------------------------------------------
// Profile & Identity
// ---------------------------------------------------------------------------

// GetIndividu fetches the student's civil identity.
func (c *Client) GetIndividu(uuid string) (models.IndividuInfo, error) {
	data, err := c.get("/api/infos/bac/" + uuid + "/individu")
	if err != nil {
		return models.IndividuInfo{}, err
	}
	return decode[models.IndividuInfo](data)
}

// ---------------------------------------------------------------------------
// Enrollments
// ---------------------------------------------------------------------------

// GetDias fetches the list of university enrollments (DIAs).
func (c *Client) GetDias(uuid string) ([]models.Dia, error) {
	data, err := c.get("/api/infos/bac/" + uuid + "/dias")
	if err != nil {
		return nil, err
	}
	return decode[[]models.Dia](data)
}

// ---------------------------------------------------------------------------
// Grades
// ---------------------------------------------------------------------------

// GetNotesExamen fetches exam grades for a given DIA card ID.
func (c *Client) GetNotesExamen(cardID int) ([]models.NoteExamen, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/planningSession/dia/%d/noteExamens", cardID))
	if err != nil {
		return nil, err
	}
	return decode[[]models.NoteExamen](data)
}

// GetNotesCC fetches continuous assessment grades for a given DIA card ID.
func (c *Client) GetNotesCC(cardID int) ([]models.NoteCC, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/controleContinue/dia/%d/notesCC", cardID))
	if err != nil {
		return nil, err
	}
	return decode[[]models.NoteCC](data)
}

// ---------------------------------------------------------------------------
// Transcripts
// ---------------------------------------------------------------------------

// GetPeriodeBilans fetches the semester-level grade reports.
func (c *Client) GetPeriodeBilans(uuid string, cardID int) ([]models.PeriodeBilan, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/bac/%s/dias/%d/periode/bilans", uuid, cardID))
	if err != nil {
		return nil, err
	}
	return decode[[]models.PeriodeBilan](data)
}

// GetBilanAnnuel fetches the annual summary. The API returns an array; we return the last entry
// (or a zero value when nothing is published yet).
func (c *Client) GetBilanAnnuel(uuid string, cardID int) (models.BilanAnnuelEntry, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/bac/%s/dia/%d/annuel/bilan", uuid, cardID))
	if err != nil {
		return models.BilanAnnuelEntry{}, err
	}
	entries, err := decode[[]models.BilanAnnuelEntry](data)
	if err != nil {
		return models.BilanAnnuelEntry{}, err
	}
	if len(entries) == 0 {
		// Not an error: the current year simply has no annual summary yet.
		return models.BilanAnnuelEntry{}, nil
	}
	return entries[len(entries)-1], nil
}

// ---------------------------------------------------------------------------
// Groups & Schedule
// ---------------------------------------------------------------------------

// GetGroups fetches the student's section and TD/TP group assignments.
func (c *Client) GetGroups(cardID int) ([]models.Group, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/dia/%d/groups", cardID))
	if err != nil {
		return nil, err
	}
	return decode[[]models.Group](data)
}

// ---------------------------------------------------------------------------
// Other services
// ---------------------------------------------------------------------------

// GetSetramCard fetches the student's SETRAM (tramway) card for a given DIA
// card ID. A zero value means that no card was issued.
func (c *Client) GetSetramCard(uuid string, cardID int) (models.SetramCard, error) {
	data, err := c.get(fmt.Sprintf("/api/infos/getCardeTransportSetram/%s/%d", uuid, cardID))
	if err != nil {
		return models.SetramCard{}, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return models.SetramCard{}, nil
	}
	return decode[models.SetramCard](data)
}
