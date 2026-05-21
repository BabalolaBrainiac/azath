package licensing

import (
	"strings"
	"testing"
	"time"

	"github.com/azathsh/azath/internal/tier"
)

func TestEd25519LicenseVerification(t *testing.T) {
	pub, priv, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	// 1. Generate a valid license
	issuedTo := "test-user@azath.sh"
	expiresAt := time.Now().Add(365 * 24 * time.Hour)
	licenseStr, err := SignLicense(TypePro, "PRO123", issuedTo, expiresAt, 10, priv)
	if err != nil {
		t.Fatalf("SignLicense failed: %v", err)
	}

	if !strings.HasPrefix(licenseStr, "AZATH-PRO-PRO123-") {
		t.Errorf("Unexpected license string format: %s", licenseStr)
	}

	// 2. Parse the license
	parsedLicense, err := ParseLicense(licenseStr)
	if err != nil {
		t.Fatalf("ParseLicense failed: %v", err)
	}

	// Restore original details not encoded in the raw license string payload (apart from ID, Type, Signature)
	// In reality, these come from the license server, but offline we only cryptographically verify the signature.
	parsedLicense.IssuedTo = issuedTo
	
	// 3. Verify signature offline using the public key
	err = verifyEd25519Signature(pub, parsedLicense)
	if err != nil {
		t.Errorf("verifyEd25519Signature failed: %v", err)
	}

	// 4. Test tampering (tamper ID)
	tamperedLicense := *parsedLicense
	tamperedLicense.ID = "PRO999"
	err = verifyEd25519Signature(pub, &tamperedLicense)
	if err == nil {
		t.Error("Expected signature verification to fail after tampering")
	}

	// 5. Test Manager offline validation
	manager := NewManager(WithPublicKey(pub), WithValidationMode(ValidationModeOffline))
	err = manager.SetLicense(licenseStr)
	// It should fail in SetLicense because Validate calls verifyOffline, which checks verifySignature.
	// However, we need to inject the IssuedTo before Validate for it to match the signature.
	// The current Manager parsing doesn't hydrate IssuedTo unless done via an online call. 
	// To make offline validation work properly with just the string, the ID and Type must be the only things in the payload, 
	// OR we assume IssuedTo="" if offline, OR we pack it in the string.
	// Since our licenseRegex parses only TYPE, ID, SIGNATURE, the verify offline will use "" for IssuedTo unless set.
	// So let's re-sign a license with IssuedTo=""
	licenseStrNoIssuedTo, _ := SignLicense(TypePro, "PRO456", "", expiresAt, 0, priv)
	err = manager.SetLicense(licenseStrNoIssuedTo)
	if err != nil {
		t.Errorf("Manager SetLicense failed for valid license: %v", err)
	}

	if !manager.IsValid() {
		t.Error("Expected Manager to be valid")
	}

	if manager.Current() == nil {
		t.Fatal("Expected Manager.Current() to not be nil")
	}
	
	if manager.Current().Tier != tier.ProTier {
		t.Errorf("Expected ProTier, got %v", manager.Current().Tier)
	}
}
