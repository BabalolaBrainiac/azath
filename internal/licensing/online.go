package licensing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

// DefaultLicenseAPIURL is the production endpoint for online license validation.
// The matching Worker lives at workers/license-api/ in this repo and is bound
// to the api.azath.sh zone routes declared in opeyemi/infra.
const DefaultLicenseAPIURL = "https://api.azath.sh"

// onlineValidator performs HTTP-backed validation against the license API.
type onlineValidator struct {
	apiURL     string
	httpClient *http.Client
}

func newOnlineValidator(apiURL string) *onlineValidator {
	if apiURL == "" {
		apiURL = os.Getenv("AZATH_LICENSE_API_URL")
	}
	if apiURL == "" {
		apiURL = DefaultLicenseAPIURL
	}
	return &onlineValidator{
		apiURL: apiURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

type validateRequest struct {
	License string `json:"license"`
}

type validateResponse struct {
	Valid   bool   `json:"valid"`
	Outcome string `json:"outcome"`
	Info    *struct {
		Type            string   `json:"type"`
		Tier            string   `json:"tier"`
		IssuedTo        string   `json:"issued_to"`
		IssuedAt        int64    `json:"issued_at"`
		ExpiresAt       *int64   `json:"expires_at"`
		Seats           int      `json:"seats"`
		Features        []string `json:"features"`
		DaysUntilExpiry *int     `json:"days_until_expiry"`
	} `json:"info,omitempty"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// errOnlineUnreachable signals a transport-level failure (DNS, TCP, TLS, timeout).
// The Auto validation mode treats this as a soft failure and falls back to offline.
var errOnlineUnreachable = errors.New("licensing: license server unreachable")

// validateOnline calls POST /v1/license/validate and returns a typed error.
// A nil error means the server confirmed the license is valid.
func (o *onlineValidator) validateOnline(ctx context.Context, license *License) error {
	body, err := json.Marshal(validateRequest{License: license.Raw})
	if err != nil {
		return fmt.Errorf("licensing: marshal request: %w", err)
	}

	url := o.apiURL + "/v1/license/validate"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("licensing: build request: %w", err)
	}
	req.Header.Set("content-type", "application/json")

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", errOnlineUnreachable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("%w: server status %d", errOnlineUnreachable, resp.StatusCode)
	}

	var out validateResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return fmt.Errorf("licensing: decode response: %w", err)
	}

	if out.Valid {
		// Hydrate fields the offline path could not derive from the raw token.
		if out.Info != nil {
			license.IssuedTo = out.Info.IssuedTo
			license.IssuedAt = time.Unix(out.Info.IssuedAt, 0)
			if out.Info.ExpiresAt != nil {
				license.ExpiresAt = time.Unix(*out.Info.ExpiresAt, 0)
			}
			license.Seats = out.Info.Seats
			license.Features = out.Info.Features
		}
		return nil
	}

	switch out.Outcome {
	case "expired":
		return fmt.Errorf("licensing: license expired")
	case "revoked":
		return fmt.Errorf("licensing: license revoked")
	case "not_found":
		return fmt.Errorf("licensing: license not found")
	case "invalid_signature":
		return fmt.Errorf("licensing: signature does not match server record")
	case "malformed":
		return fmt.Errorf("licensing: license is malformed")
	default:
		if out.Error != nil {
			return fmt.Errorf("licensing: server rejected license: %s", out.Error.Message)
		}
		return fmt.Errorf("licensing: server rejected license")
	}
}

// IsOnlineUnreachable reports whether err indicates a transport-level failure
// (and therefore that ValidationModeAuto should fall back to offline).
func IsOnlineUnreachable(err error) bool {
	return errors.Is(err, errOnlineUnreachable)
}
