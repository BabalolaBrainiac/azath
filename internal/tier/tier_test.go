package tier

import (
	"errors"
	"testing"
)

func TestTierLicenseVerification(t *testing.T) {
	// 1. Test Core Tier (always valid without license)
	coreMgr := NewManager(CoreTier)
	if !coreMgr.IsValid() {
		t.Error("Core tier should be valid by default")
	}

	// 2. Test Pro Tier without verifier (legacy fallback format checking only)
	proMgrFormatOnly := NewManager(ProTier)
	proMgrFormatOnly.license = "AZATH-PRO-1234-VALIDFORMATDATA"
	if !proMgrFormatOnly.validateLicense() {
		t.Error("Pro tier with valid format should pass if no verifier injected")
	}

	// 3. Test Pro Tier WITH verifier (simulating Ed25519)
	mockVerifier := func(licenseStr string) error {
		if licenseStr == "AZATH-PRO-1234-GOODSIG" {
			return nil
		}
		return errors.New("invalid signature")
	}

	proMgrWithVerifier := NewManager(ProTier, WithLicenseVerifier(mockVerifier))
	
	proMgrWithVerifier.license = "AZATH-PRO-1234-BADSIG"
	if proMgrWithVerifier.validateLicense() {
		t.Error("Expected license validation to fail with bad signature")
	}

	proMgrWithVerifier.license = "AZATH-PRO-1234-GOODSIG"
	if !proMgrWithVerifier.validateLicense() {
		t.Error("Expected license validation to pass with good signature")
	}
}
