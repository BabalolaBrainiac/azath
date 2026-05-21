package licensing

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/azathsh/azath/internal/tier"
)

// signedLicenseFor returns a license string signed with priv, plus the matching parsed License.
func signedLicenseFor(t *testing.T, priv ed25519.PrivateKey, lt LicenseType, id string) string {
	t.Helper()
	s, err := SignLicense(lt, id, "", time.Time{}, 0, priv)
	if err != nil {
		t.Fatalf("SignLicense: %v", err)
	}
	return s
}

func freshKeyPair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	return pub, priv
}

// ─── License method coverage ─────────────────────────────────────────────────

func TestLicense_NilReceivers(t *testing.T) {
	var l *License
	if l.IsValid() {
		t.Error("nil.IsValid should be false")
	}
	if l.IsExpired() {
		t.Error("nil.IsExpired should be false")
	}
	if got := l.DaysUntilExpiry(); got != -1 {
		t.Errorf("nil.DaysUntilExpiry = %d, want -1", got)
	}
	if !l.ValidatedAt().IsZero() {
		t.Error("nil.ValidatedAt should be zero")
	}
	if err := l.ValidationError(); err == nil {
		t.Error("nil.ValidationError should return error")
	}
	if got := l.MaskedID(); got != "****" {
		t.Errorf("nil.MaskedID = %q, want ****", got)
	}
	if got := l.String(); got != "<no license>" {
		t.Errorf("nil.String = %q", got)
	}
	if info := l.Info(); info.Valid {
		t.Error("nil.Info.Valid should be false")
	}
}

func TestLicense_PerpetualNeverExpires(t *testing.T) {
	l := &License{valid: true, ExpiresAt: time.Time{}}
	if !l.IsValid() {
		t.Error("perpetual valid license should be valid")
	}
	if l.IsExpired() {
		t.Error("perpetual license should not be expired")
	}
	if l.DaysUntilExpiry() != -1 {
		t.Error("perpetual should report -1 days")
	}
}

func TestLicense_ExpiredAndDays(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	l := &License{valid: true, ExpiresAt: past}
	if l.IsValid() {
		t.Error("expired license should not be valid")
	}
	if !l.IsExpired() {
		t.Error("expired license should report expired")
	}
	if l.DaysUntilExpiry() != 0 {
		t.Errorf("expired DaysUntilExpiry = %d, want 0", l.DaysUntilExpiry())
	}

	future := time.Now().Add(48 * time.Hour)
	l2 := &License{valid: true, ExpiresAt: future}
	if d := l2.DaysUntilExpiry(); d < 1 {
		t.Errorf("future DaysUntilExpiry = %d, want >=1", d)
	}
}

func TestLicense_StringAndMaskedID(t *testing.T) {
	l := &License{Type: TypePro, ID: "ABCDEFGHIJKL", Tier: tier.ProTier}
	if got := l.MaskedID(); got != "ABCD****IJKL" {
		t.Errorf("MaskedID = %q", got)
	}
	if !strings.Contains(l.String(), "PRO") {
		t.Errorf("String missing type: %q", l.String())
	}

	short := &License{ID: "abc"}
	if short.MaskedID() != "****" {
		t.Error("short ID should mask to ****")
	}
}

func TestLicense_Info(t *testing.T) {
	l := &License{
		Type: TypePro, ID: "ID12345678", Tier: tier.ProTier,
		IssuedTo: "u@example.com", IssuedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
		Seats:     5, Features: []string{"a"}, valid: true,
	}
	info := l.Info()
	if !info.Valid || info.Tier != "pro" || info.Seats != 5 {
		t.Errorf("Info wrong: %+v", info)
	}
}

func TestLicense_ValidationError(t *testing.T) {
	l := &License{validationError: nil}
	if err := l.ValidationError(); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

// ─── LicenseStatus.String ────────────────────────────────────────────────────

func TestLicenseStatus_String(t *testing.T) {
	cases := map[LicenseStatus]string{
		StatusNoLicense:   "no-license",
		StatusValid:       "valid",
		StatusExpired:     "expired",
		StatusInvalid:     "invalid",
		StatusGracePeriod: "grace-period",
		LicenseStatus(99): "unknown",
	}
	for s, want := range cases {
		if got := s.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", s, got, want)
		}
	}
}

// ─── ParseLicense ────────────────────────────────────────────────────────────

func TestParseLicense_Invalid(t *testing.T) {
	bad := []string{"", "not-a-license", "AZATH-PRO", "AZATH--abc-sig"}
	for _, s := range bad {
		if _, err := ParseLicense(s); err == nil {
			t.Errorf("ParseLicense(%q) should fail", s)
		}
	}
}

func TestParseLicense_Legacy(t *testing.T) {
	l, err := ParseLicense("azath_legacy123_extra")
	if err != nil {
		t.Fatalf("legacy parse failed: %v", err)
	}
	if l.Type != TypePro || l.Tier != tier.ProTier {
		t.Errorf("legacy mapped wrong: %+v", l)
	}
	if l.ID != "legacy123" {
		t.Errorf("legacy ID = %q", l.ID)
	}
}

func TestParseLicense_AllTypes(t *testing.T) {
	cases := map[string]tier.Tier{
		"AZATH-TRIAL-A1-sig":      tier.ProTier,
		"AZATH-PERSONAL-A1-sig":   tier.ProTier,
		"AZATH-PRO-A1-sig":        tier.ProTier,
		"AZATH-TEAM-A1-sig":       tier.EnterpriseTier,
		"AZATH-ENTERPRISE-A1-sig": tier.EnterpriseTier,
		"AZATH-OEM-A1-sig":        tier.EnterpriseTier,
		"AZATH-UNKNOWN-A1-sig":    tier.CoreTier,
	}
	for s, want := range cases {
		l, err := ParseLicense(s)
		if err != nil {
			t.Fatalf("ParseLicense(%q): %v", s, err)
		}
		if l.Tier != want {
			t.Errorf("%s tier = %v, want %v", s, l.Tier, want)
		}
	}
}

func TestParseLicense_LowercaseAndWhitespace(t *testing.T) {
	l, err := ParseLicense("  azath-pro-ABC123-sig  ")
	if err != nil {
		t.Fatalf("lowercase parse: %v", err)
	}
	if l.Type != TypePro {
		t.Errorf("expected TypePro, got %v", l.Type)
	}
}

// ─── Manager options ─────────────────────────────────────────────────────────

func TestManagerOptions(t *testing.T) {
	pub, _ := freshKeyPair(t)
	cb := func(old, new LicenseStatus) {}
	m := NewManager(
		WithValidationMode(ValidationModeOffline),
		WithCachePath("/tmp/azath-test-license"),
		WithGracePeriod(48*time.Hour),
		WithStatusCallback(cb),
		WithPublicKey(pub),
	)
	if m.mode != ValidationModeOffline {
		t.Error("mode option not applied")
	}
	if m.cachePath != "/tmp/azath-test-license" {
		t.Error("cachePath option not applied")
	}
	if m.gracePeriod != 48*time.Hour {
		t.Error("gracePeriod option not applied")
	}
	if m.onStatusChange == nil {
		t.Error("status callback not applied")
	}
	if m.publicKey == nil {
		t.Error("public key not applied")
	}
}

func TestManager_WithValidator(t *testing.T) {
	called := false
	custom := &fakeValidator{onValidate: func() error {
		called = true
		return nil
	}}
	m := NewManager(WithValidator(custom))
	if err := m.SetLicense("AZATH-PRO-ABC-sig"); err != nil {
		t.Fatalf("SetLicense: %v", err)
	}
	if !called {
		t.Error("custom validator not invoked")
	}
}

type fakeValidator struct {
	onValidate func() error
}

func (f *fakeValidator) Validate(l *License, mode ValidationMode) error {
	return f.onValidate()
}
func (f *fakeValidator) ValidateString(s string, mode ValidationMode) (*License, error) {
	if err := f.onValidate(); err != nil {
		return nil, err
	}
	return ParseLicense(s)
}

// ─── Manager.Load ────────────────────────────────────────────────────────────

func TestManager_LoadFromEnv(t *testing.T) {
	pub, priv := freshKeyPair(t)
	lic := signedLicenseFor(t, priv, TypePro, "ENV01")

	t.Setenv("AZATH_LICENSE", lic)
	t.Setenv("AZATH_LICENSE_FILE", "")

	tmp := t.TempDir()
	m := NewManager(WithPublicKey(pub), WithCachePath(filepath.Join(tmp, "lic")))
	if err := m.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if m.Current() == nil || m.Current().ID != "ENV01" {
		t.Errorf("env license not loaded: %+v", m.Current())
	}
}

func TestManager_LoadFromFile(t *testing.T) {
	pub, priv := freshKeyPair(t)
	lic := signedLicenseFor(t, priv, TypePro, "FILE01")

	tmp := t.TempDir()
	licFile := filepath.Join(tmp, "lic.txt")
	if err := os.WriteFile(licFile, []byte(lic+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AZATH_LICENSE", "")
	t.Setenv("AZATH_LICENSE_FILE", licFile)

	m := NewManager(WithPublicKey(pub), WithCachePath(filepath.Join(tmp, "cache")))
	if err := m.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if m.Current() == nil || m.Current().ID != "FILE01" {
		t.Errorf("file license not loaded")
	}
}

func TestManager_LoadFromCache(t *testing.T) {
	pub, priv := freshKeyPair(t)
	lic := signedLicenseFor(t, priv, TypePro, "CACHE01")

	tmp := t.TempDir()
	cachePath := filepath.Join(tmp, "lic")
	if err := os.WriteFile(cachePath, []byte(lic), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AZATH_LICENSE", "")
	t.Setenv("AZATH_LICENSE_FILE", "")

	m := NewManager(WithPublicKey(pub), WithCachePath(cachePath))
	if err := m.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if m.Current() == nil || m.Current().ID != "CACHE01" {
		t.Errorf("cache license not loaded")
	}
}

func TestManager_LoadEmpty(t *testing.T) {
	t.Setenv("AZATH_LICENSE", "")
	t.Setenv("AZATH_LICENSE_FILE", "")
	tmp := t.TempDir()
	m := NewManager(WithCachePath(filepath.Join(tmp, "does-not-exist")))
	if err := m.Load(); err != nil {
		t.Errorf("empty load should not error: %v", err)
	}
}

// ─── Manager.SetLicense / Status / Refresh / Clear ───────────────────────────

func TestManager_SetLicense_InvalidFormat(t *testing.T) {
	m := NewManager()
	if err := m.SetLicense("garbage"); err == nil {
		t.Error("expected error on invalid format")
	}
}

func TestManager_SetLicense_InvalidSignature(t *testing.T) {
	pub, _ := freshKeyPair(t)
	m := NewManager(WithPublicKey(pub))
	// Signature is well-formed base64 but won't verify
	badSig := base64.URLEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))
	if err := m.SetLicense("AZATH-PRO-ABCDEF-" + badSig); err == nil {
		t.Error("expected signature verification to fail")
	}
}

func TestManager_StatusCallback_Fires(t *testing.T) {
	pub, priv := freshKeyPair(t)
	transitions := 0
	m := NewManager(WithPublicKey(pub), WithStatusCallback(func(old, new LicenseStatus) {
		transitions++
	}), WithCachePath(filepath.Join(t.TempDir(), "lic")))

	lic := signedLicenseFor(t, priv, TypePro, "CB01")
	if err := m.SetLicense(lic); err != nil {
		t.Fatalf("SetLicense: %v", err)
	}
	if transitions == 0 {
		t.Error("status callback never fired")
	}
}

func TestManager_RefreshAndClear(t *testing.T) {
	pub, priv := freshKeyPair(t)
	tmp := t.TempDir()
	cachePath := filepath.Join(tmp, "lic")
	m := NewManager(WithPublicKey(pub), WithCachePath(cachePath))

	lic := signedLicenseFor(t, priv, TypePro, "REFRESH1")
	if err := m.SetLicense(lic); err != nil {
		t.Fatalf("SetLicense: %v", err)
	}

	if err := m.Refresh(); err != nil {
		t.Errorf("Refresh: %v", err)
	}
	if _, err := os.Stat(cachePath); err != nil {
		t.Errorf("cache file not written: %v", err)
	}

	if err := m.Clear(); err != nil {
		t.Errorf("Clear: %v", err)
	}
	if m.Current() != nil {
		t.Error("Clear did not reset current")
	}
	if _, err := os.Stat(cachePath); !os.IsNotExist(err) {
		t.Error("Clear did not delete cache file")
	}
}

func TestManager_Refresh_NoCurrent(t *testing.T) {
	m := NewManager()
	if err := m.Refresh(); err != nil {
		t.Errorf("Refresh with no license should be nil error, got %v", err)
	}
}

func TestManager_Status_AllStates(t *testing.T) {
	pub, priv := freshKeyPair(t)
	tmp := t.TempDir()
	m := NewManager(WithPublicKey(pub), WithCachePath(filepath.Join(tmp, "lic")))

	if m.Status() != StatusNoLicense {
		t.Errorf("empty manager status = %v, want NoLicense", m.Status())
	}

	lic := signedLicenseFor(t, priv, TypePro, "STATUS1")
	if err := m.SetLicense(lic); err != nil {
		t.Fatalf("SetLicense: %v", err)
	}
	if m.Status() != StatusValid {
		t.Errorf("status = %v, want Valid", m.Status())
	}
	if !m.IsValid() {
		t.Error("IsValid should be true")
	}

	// Force grace period: directly mutate the cached license
	m.current.ExpiresAt = time.Now().Add(-time.Hour)
	if m.Status() != StatusGracePeriod {
		t.Errorf("status = %v, want GracePeriod", m.Status())
	}

	// Force fully expired (past grace)
	m.current.ExpiresAt = time.Now().Add(-30 * 24 * time.Hour)
	if m.Status() != StatusExpired {
		t.Errorf("status = %v, want Expired", m.Status())
	}

	// Force invalid
	m.current.valid = false
	if m.Status() != StatusInvalid {
		t.Errorf("status = %v, want Invalid", m.Status())
	}
}

func TestManager_HasTier(t *testing.T) {
	pub, priv := freshKeyPair(t)
	m := NewManager(WithPublicKey(pub), WithCachePath(filepath.Join(t.TempDir(), "lic")))

	if !m.HasTier(tier.CoreTier) {
		t.Error("empty manager should always satisfy CoreTier")
	}
	if m.HasTier(tier.ProTier) {
		t.Error("empty manager should not satisfy ProTier")
	}

	lic := signedLicenseFor(t, priv, TypePro, "TIER1")
	if err := m.SetLicense(lic); err != nil {
		t.Fatalf("SetLicense: %v", err)
	}
	if !m.HasTier(tier.ProTier) {
		t.Error("pro license should satisfy ProTier")
	}

	// Expired beyond grace → only CoreTier
	m.current.ExpiresAt = time.Now().Add(-30 * 24 * time.Hour)
	if m.HasTier(tier.ProTier) {
		t.Error("expired-beyond-grace should not satisfy ProTier")
	}
	if !m.HasTier(tier.CoreTier) {
		t.Error("expired-beyond-grace should still satisfy CoreTier")
	}
}

// ─── Validator paths ─────────────────────────────────────────────────────────

func TestDefaultValidator_NilLicense(t *testing.T) {
	v := &defaultValidator{}
	if err := v.Validate(nil, ValidationModeOffline); err == nil {
		t.Error("Validate(nil) should error")
	}
}

func TestDefaultValidator_ValidateString(t *testing.T) {
	pub, priv := freshKeyPair(t)
	v := &defaultValidator{publicKey: pub}

	lic := signedLicenseFor(t, priv, TypePro, "VS01")
	l, err := v.ValidateString(lic, ValidationModeOffline)
	if err != nil || l == nil {
		t.Fatalf("ValidateString failed: %v", err)
	}

	if _, err := v.ValidateString("garbage", ValidationModeOffline); err == nil {
		t.Error("ValidateString should fail on garbage")
	}

	// Signature decode fails
	if _, err := v.ValidateString("AZATH-PRO-ABC-!!!badbase64!!!", ValidationModeOffline); err == nil {
		t.Error("ValidateString should fail on bad signature")
	}
}

func TestDefaultValidator_ExpiredLicense(t *testing.T) {
	v := &defaultValidator{}
	expired := &License{ID: "x", ExpiresAt: time.Now().Add(-time.Hour)}
	if err := v.Validate(expired, ValidationModeOffline); err == nil {
		t.Error("expired license should fail validation")
	}
}

func TestDefaultValidator_NoID(t *testing.T) {
	v := &defaultValidator{}
	if err := v.Validate(&License{ID: ""}, ValidationModeOffline); err == nil {
		t.Error("license without ID should fail")
	}
}

func TestVerifySignature_NoPublicKey(t *testing.T) {
	v := &defaultValidator{publicKey: nil}
	if err := v.verifySignature(&License{Signature: "x"}); err == nil {
		t.Error("verifySignature should error when no key set")
	}
}

// ─── verifyEd25519Signature edge cases ───────────────────────────────────────

func TestVerifyEd25519_BadBase64(t *testing.T) {
	pub, _ := freshKeyPair(t)
	l := &License{Type: TypePro, ID: "X", Signature: "!!!not-base64!!!"}
	if err := verifyEd25519Signature(pub, l); err == nil {
		t.Error("expected decode error")
	}
}

func TestVerifyEd25519_WrongLength(t *testing.T) {
	pub, _ := freshKeyPair(t)
	l := &License{Type: TypePro, ID: "X",
		Signature: base64.URLEncoding.EncodeToString([]byte("short"))}
	if err := verifyEd25519Signature(pub, l); err == nil {
		t.Error("expected length error")
	}
}

func TestVerifyEd25519_StdEncodingFallback(t *testing.T) {
	pub, priv := freshKeyPair(t)
	// Build a license string that hand-signs using StdEncoding (with '+' '/' chars)
	// to exercise the fallback decode path. We can't easily force StdEncoding to differ
	// without specific bytes, so just check that a StdEncoded valid sig also verifies.
	l := &License{Type: TypePro, ID: "STD1"}
	payload := licenseSigningPayload(l)
	hash := []byte{}
	_ = hash
	// hash via sha256 to match implementation
	h := sha256SumStub(payload)
	sig := ed25519.Sign(priv, h)
	l.Signature = base64.StdEncoding.EncodeToString(sig)
	if err := verifyEd25519Signature(pub, l); err != nil {
		t.Errorf("StdEncoding signature should verify: %v", err)
	}
}

// sha256SumStub mirrors the implementation's hash step.
func sha256SumStub(s string) []byte {
	sum := sha256.Sum256([]byte(s))
	return sum[:]
}

// ─── VerifyLicenseKey (public entrypoint) ────────────────────────────────────

func TestVerifyLicenseKey_Embedded(t *testing.T) {
	// VerifyLicenseKey uses the embedded public key. We don't have the matching
	// private key, so a bogus signature should fail (which is the path we can exercise).
	if err := VerifyLicenseKey("AZATH-PRO-ABCDEF-" +
		base64.URLEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))); err == nil {
		t.Error("expected verification failure against embedded pubkey")
	}
}

func TestVerifyLicenseKey_NoSignature(t *testing.T) {
	if err := VerifyLicenseKey("AZATH-PRO-ABC-"); err == nil {
		t.Error("expected error for empty signature")
	}
}

func TestVerifyLicenseKey_BadFormat(t *testing.T) {
	if err := VerifyLicenseKey("not-a-license"); err == nil {
		t.Error("expected error on bad format")
	}
}

func TestLoadEmbeddedPublicKey(t *testing.T) {
	pub, err := loadEmbeddedPublicKey()
	if err != nil {
		t.Fatalf("loadEmbeddedPublicKey: %v", err)
	}
	if len(pub) != ed25519.PublicKeySize {
		t.Errorf("embedded key wrong size: %d", len(pub))
	}
}

// ─── Key encode/decode ───────────────────────────────────────────────────────

func TestEncodeDecodePublicKey_RoundTrip(t *testing.T) {
	pub, _ := freshKeyPair(t)
	pemBytes, err := EncodePublicKey(pub)
	if err != nil {
		t.Fatalf("EncodePublicKey: %v", err)
	}
	decoded, err := DecodePublicKey(pemBytes)
	if err != nil {
		t.Fatalf("DecodePublicKey: %v", err)
	}
	if string(decoded) != string(pub) {
		t.Error("round-trip mismatch")
	}
}

func TestDecodePublicKey_BadInput(t *testing.T) {
	if _, err := DecodePublicKey([]byte("not pem")); err == nil {
		t.Error("expected pem decode failure")
	}
	if _, err := DecodePublicKey([]byte("-----BEGIN PUBLIC KEY-----\nAAAA\n-----END PUBLIC KEY-----\n")); err == nil {
		t.Error("expected x509 parse failure")
	}
}

func TestGenerateKeyPair(t *testing.T) {
	pub, priv, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	if len(pub) != ed25519.PublicKeySize || len(priv) != ed25519.PrivateKeySize {
		t.Errorf("key sizes wrong: pub=%d priv=%d", len(pub), len(priv))
	}
}

// ─── GenerateMachineID / defaultCachePath ────────────────────────────────────

func TestGenerateMachineID(t *testing.T) {
	id1 := GenerateMachineID()
	id2 := GenerateMachineID()
	if id1 == "" {
		t.Error("machine ID empty")
	}
	if id1 != id2 {
		t.Error("machine ID not deterministic")
	}
}

func TestDefaultCachePath(t *testing.T) {
	p := defaultCachePath()
	if p == "" {
		t.Error("defaultCachePath returned empty")
	}

	// Exercise the OS-specific branches by manipulating env where possible
	switch runtime.GOOS {
	case "darwin":
		t.Setenv("HOME", "/tmp/azath-test-home")
	case "windows":
		t.Setenv("LOCALAPPDATA", "C:\\tmp\\azath")
	default:
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", "/tmp/azath-test-home")
	}
	if got := defaultCachePath(); got == "" {
		t.Error("defaultCachePath empty under env override")
	}
}

// ─── Global accessors ────────────────────────────────────────────────────────

func TestGlobalManager(t *testing.T) {
	defer ResetGlobal()
	ResetGlobal()
	g := Global()
	if g == nil {
		t.Fatal("Global() returned nil")
	}

	custom := NewManager()
	SetGlobal(custom)
	// SetGlobal resets the sync.Once, so the next Global() may re-init;
	// just exercise the code path and ensure no panics.
	_ = Global()

	ResetGlobal()
	_ = Global()
}

