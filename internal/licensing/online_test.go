package licensing

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// mintLicense signs and returns a license string + matching license struct.
func mintLicense(t *testing.T, priv ed25519.PrivateKey, id string) (string, *License) {
	t.Helper()
	s, err := SignLicense(TypePro, id, "", time.Time{}, 0, priv)
	if err != nil {
		t.Fatalf("SignLicense: %v", err)
	}
	l, err := ParseLicense(s)
	if err != nil {
		t.Fatalf("ParseLicense: %v", err)
	}
	return s, l
}

func newServer(handler http.HandlerFunc) *httptest.Server {
	return httptest.NewServer(handler)
}

func TestNewOnlineValidator_DefaultsToEnvThenConst(t *testing.T) {
	t.Setenv("AZATH_LICENSE_API_URL", "https://env.example.com")
	o := newOnlineValidator("")
	if o.apiURL != "https://env.example.com" {
		t.Errorf("apiURL = %q, want env override", o.apiURL)
	}

	t.Setenv("AZATH_LICENSE_API_URL", "")
	o2 := newOnlineValidator("")
	if o2.apiURL != DefaultLicenseAPIURL {
		t.Errorf("apiURL = %q, want default %q", o2.apiURL, DefaultLicenseAPIURL)
	}

	o3 := newOnlineValidator("https://explicit.example.com")
	if o3.apiURL != "https://explicit.example.com" {
		t.Errorf("apiURL = %q, want explicit", o3.apiURL)
	}
}

func TestValidateOnline_ValidResponse(t *testing.T) {
	expiresAt := time.Now().Add(30 * 24 * time.Hour).Unix()
	srv := newServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/license/validate" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var req validateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !strings.HasPrefix(req.License, "AZATH-PRO-") {
			t.Errorf("license body wrong: %s", req.License)
		}
		_ = json.NewEncoder(w).Encode(validateResponse{
			Valid:   true,
			Outcome: "valid",
			Info: &struct {
				Type            string   `json:"type"`
				Tier            string   `json:"tier"`
				IssuedTo        string   `json:"issued_to"`
				IssuedAt        int64    `json:"issued_at"`
				ExpiresAt       *int64   `json:"expires_at"`
				Seats           int      `json:"seats"`
				Features        []string `json:"features"`
				DaysUntilExpiry *int     `json:"days_until_expiry"`
			}{
				Type:      "PRO",
				Tier:      "pro",
				IssuedTo:  "buyer@example.com",
				IssuedAt:  time.Now().Unix(),
				ExpiresAt: &expiresAt,
				Seats:     5,
				Features:  []string{"a", "b"},
			},
		})
	})
	defer srv.Close()

	_, priv, _ := ed25519.GenerateKey(nil)
	_, lic := mintLicense(t, priv, "ABC1")
	o := &onlineValidator{apiURL: srv.URL, httpClient: srv.Client()}

	if err := o.validateOnline(context.Background(), lic); err != nil {
		t.Fatalf("validateOnline: %v", err)
	}
	if lic.IssuedTo != "buyer@example.com" {
		t.Errorf("IssuedTo not hydrated: %q", lic.IssuedTo)
	}
	if lic.Seats != 5 {
		t.Errorf("Seats not hydrated: %d", lic.Seats)
	}
}

func TestValidateOnline_RejectedOutcomes(t *testing.T) {
	cases := map[string]string{
		"expired":           "expired",
		"revoked":           "revoked",
		"not_found":         "not found",
		"invalid_signature": "signature does not match",
		"malformed":         "malformed",
		"unknown":           "rejected",
	}
	_, priv, _ := ed25519.GenerateKey(nil)

	for outcome, wantSubstr := range cases {
		t.Run(outcome, func(t *testing.T) {
			srv := newServer(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(validateResponse{Valid: false, Outcome: outcome})
			})
			defer srv.Close()
			_, lic := mintLicense(t, priv, "X")
			o := &onlineValidator{apiURL: srv.URL, httpClient: srv.Client()}
			err := o.validateOnline(context.Background(), lic)
			if err == nil || !strings.Contains(err.Error(), wantSubstr) {
				t.Errorf("outcome %s: err = %v, want substring %q", outcome, err, wantSubstr)
			}
			if IsOnlineUnreachable(err) {
				t.Errorf("outcome %s should NOT be unreachable", outcome)
			}
		})
	}
}

func TestValidateOnline_5xxIsUnreachable(t *testing.T) {
	srv := newServer(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	defer srv.Close()
	_, priv, _ := ed25519.GenerateKey(nil)
	_, lic := mintLicense(t, priv, "X")
	o := &onlineValidator{apiURL: srv.URL, httpClient: srv.Client()}
	err := o.validateOnline(context.Background(), lic)
	if !IsOnlineUnreachable(err) {
		t.Errorf("expected unreachable, got %v", err)
	}
}

func TestValidateOnline_TransportFailure(t *testing.T) {
	// Point at an immediately-closed server to force a transport error.
	srv := newServer(func(w http.ResponseWriter, r *http.Request) {})
	srv.Close()

	_, priv, _ := ed25519.GenerateKey(nil)
	_, lic := mintLicense(t, priv, "X")
	o := &onlineValidator{apiURL: srv.URL, httpClient: &http.Client{Timeout: 100 * time.Millisecond}}
	err := o.validateOnline(context.Background(), lic)
	if !IsOnlineUnreachable(err) {
		t.Errorf("expected unreachable, got %v", err)
	}
}

func TestValidateOnline_MalformedJSON(t *testing.T) {
	srv := newServer(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not json"))
	})
	defer srv.Close()
	_, priv, _ := ed25519.GenerateKey(nil)
	_, lic := mintLicense(t, priv, "X")
	o := &onlineValidator{apiURL: srv.URL, httpClient: srv.Client()}
	err := o.validateOnline(context.Background(), lic)
	if err == nil || !strings.Contains(err.Error(), "decode response") {
		t.Errorf("expected decode error, got %v", err)
	}
}

func TestValidate_AutoFallsBackOnUnreachable(t *testing.T) {
	srv := newServer(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	})
	defer srv.Close()
	pub, priv, _ := ed25519.GenerateKey(nil)
	_, lic := mintLicense(t, priv, "AUTO1")

	v := &defaultValidator{
		publicKey: pub,
		online:    &onlineValidator{apiURL: srv.URL, httpClient: srv.Client()},
	}
	if err := v.Validate(lic, ValidationModeAuto); err != nil {
		t.Errorf("Auto should fall back on unreachable server; got %v", err)
	}
}

func TestValidate_OnlineModeFailsHard(t *testing.T) {
	srv := newServer(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	})
	defer srv.Close()
	pub, priv, _ := ed25519.GenerateKey(nil)
	_, lic := mintLicense(t, priv, "ONLINE1")

	v := &defaultValidator{
		publicKey: pub,
		online:    &onlineValidator{apiURL: srv.URL, httpClient: srv.Client()},
	}
	if err := v.Validate(lic, ValidationModeOnline); err == nil {
		t.Error("Online mode must not fall back on unreachable")
	}
}

func TestValidate_OnlineModeRejected(t *testing.T) {
	srv := newServer(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(validateResponse{Valid: false, Outcome: "revoked"})
	})
	defer srv.Close()
	pub, priv, _ := ed25519.GenerateKey(nil)
	_, lic := mintLicense(t, priv, "REV1")

	v := &defaultValidator{
		publicKey: pub,
		online:    &onlineValidator{apiURL: srv.URL, httpClient: srv.Client()},
	}
	err := v.Validate(lic, ValidationModeAuto)
	if err == nil || !strings.Contains(err.Error(), "revoked") {
		t.Errorf("expected revoked rejection; got %v", err)
	}
}

func TestValidate_OfflineModeSkipsOnline(t *testing.T) {
	called := false
	srv := newServer(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})
	defer srv.Close()
	pub, priv, _ := ed25519.GenerateKey(nil)
	_, lic := mintLicense(t, priv, "OFF1")

	v := &defaultValidator{
		publicKey: pub,
		online:    &onlineValidator{apiURL: srv.URL, httpClient: srv.Client()},
	}
	if err := v.Validate(lic, ValidationModeOffline); err != nil {
		t.Errorf("offline validate failed: %v", err)
	}
	if called {
		t.Error("offline mode must not call the network")
	}
}

func TestIsOnlineUnreachable(t *testing.T) {
	if !IsOnlineUnreachable(errOnlineUnreachable) {
		t.Error("sentinel should match itself")
	}
	if IsOnlineUnreachable(errors.New("other")) {
		t.Error("unrelated error matched")
	}
	if IsOnlineUnreachable(nil) {
		t.Error("nil matched")
	}
}

func TestWithLicenseAPIURL_OptionPropagates(t *testing.T) {
	m := NewManager(WithLicenseAPIURL("https://custom.example.com"))
	dv, ok := m.validator.(*defaultValidator)
	if !ok {
		t.Fatal("validator is not defaultValidator")
	}
	if dv.online == nil || dv.online.apiURL != "https://custom.example.com" {
		t.Errorf("apiURL not propagated: %+v", dv.online)
	}
}
