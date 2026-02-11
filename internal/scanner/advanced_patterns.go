package scanner

import "regexp"

// Severity levels for findings
type Severity int

const (
	SeverityCritical Severity = iota
	SeverityHigh
	SeverityMedium
	SeverityLow
	SeverityInfo
)

func (s Severity) String() string {
	switch s {
	case SeverityCritical:
		return "CRITICAL"
	case SeverityHigh:
		return "HIGH"
	case SeverityMedium:
		return "MEDIUM"
	case SeverityLow:
		return "LOW"
	default:
		return "INFO"
	}
}

func (s Severity) Color() string {
	switch s {
	case SeverityCritical:
		return "\033[1;31m" // Bold Red
	case SeverityHigh:
		return "\033[0;31m" // Red
	case SeverityMedium:
		return "\033[0;33m" // Yellow
	case SeverityLow:
		return "\033[0;36m" // Cyan
	default:
		return "\033[0;90m" // Gray
	}
}

// AdvancedPattern includes severity and categories
type AdvancedPattern struct {
	Name        string
	Regex       *regexp.Regexp
	Description string
	Severity    Severity
	Category    string
}

// SemanticPatterns detect secrets by variable/key names in context
var SemanticPatterns = []AdvancedPattern{
	// Variable assignments with sensitive names
	{
		Name:        "Password Assignment",
		Regex:       regexp.MustCompile(`(?i)(password|passwd|pwd|pass)\s*[:=]\s*['"][^'"]{4,}['"]`),
		Description: "Hardcoded password detected in variable assignment",
		Severity:    SeverityCritical,
		Category:    "credentials",
	},
	{
		Name:        "Secret Assignment",
		Regex:       regexp.MustCompile(`(?i)(secret|secret_key|secretkey|client_secret)\s*[:=]\s*['"][^'"]{8,}['"]`),
		Description: "Hardcoded secret detected in variable assignment",
		Severity:    SeverityCritical,
		Category:    "credentials",
	},
	{
		Name:        "API Key Assignment",
		Regex:       regexp.MustCompile(`(?i)(api[_-]?key|apikey|api[_-]?token|access[_-]?key)\s*[:=]\s*['"][a-zA-Z0-9\-_]{16,}['"]`),
		Description: "API key assigned to variable",
		Severity:    SeverityHigh,
		Category:    "api_keys",
	},
	{
		Name:        "Token Assignment",
		Regex:       regexp.MustCompile(`(?i)(auth[_-]?token|access[_-]?token|bearer[_-]?token|session[_-]?token)\s*[:=]\s*['"][^'"]{20,}['"]`),
		Description: "Token assigned to variable",
		Severity:    SeverityHigh,
		Category:    "tokens",
	},
	{
		Name:        "Encryption Key Assignment",
		Regex:       regexp.MustCompile(`(?i)(encryption[_-]?key|aes[_-]?key|private[_-]?key|signing[_-]?key)\s*[:=]\s*['"][^'"]{16,}['"]`),
		Description: "Encryption/signing key detected",
		Severity:    SeverityCritical,
		Category:    "encryption",
	},

	// Environment variable references with hardcoded values
	{
		Name:        "Hardcoded Env Override",
		Regex:       regexp.MustCompile(`(?i)os\.(getenv|environ|setenv)\s*\([^)]*\)\s*\|\|\s*['"][^'"]{8,}['"]`),
		Description: "Environment variable with hardcoded fallback value",
		Severity:    SeverityMedium,
		Category:    "environment",
	},

	// Database credentials in code
	{
		Name:        "Database User/Password",
		Regex:       regexp.MustCompile(`(?i)(db[_-]?(user|password|pass)|database[_-]?(user|password|pass))\s*[:=]\s*['"][^'"]+['"]`),
		Description: "Database credentials hardcoded",
		Severity:    SeverityCritical,
		Category:    "database",
	},

	// OAuth/Auth credentials
	{
		Name:        "OAuth Client Secret",
		Regex:       regexp.MustCompile(`(?i)(client[_-]?secret|oauth[_-]?secret)\s*[:=]\s*['"][^'"]{10,}['"]`),
		Description: "OAuth client secret hardcoded",
		Severity:    SeverityCritical,
		Category:    "oauth",
	},

	// Webhook secrets
	{
		Name:        "Webhook Secret",
		Regex:       regexp.MustCompile(`(?i)(webhook[_-]?secret|signing[_-]?secret|endpoint[_-]?secret)\s*[:=]\s*['"][^'"]{8,}['"]`),
		Description: "Webhook secret hardcoded",
		Severity:    SeverityHigh,
		Category:    "webhooks",
	},
}

// SensitiveDataPatterns detect potentially sensitive data
var SensitiveDataPatterns = []AdvancedPattern{
	// Internal/Private IPs
	{
		Name:        "Internal IP Address",
		Regex:       regexp.MustCompile(`\b(10\.\d{1,3}\.\d{1,3}\.\d{1,3}|172\.(1[6-9]|2[0-9]|3[0-1])\.\d{1,3}\.\d{1,3}|192\.168\.\d{1,3}\.\d{1,3})\b`),
		Description: "Internal/private IP address detected (potential infrastructure exposure)",
		Severity:    SeverityLow,
		Category:    "infrastructure",
	},

	// URLs with embedded auth
	{
		Name:        "URL with Credentials",
		Regex:       regexp.MustCompile(`https?://[^:]+:[^@]+@[^\s'"]+`),
		Description: "URL contains embedded credentials",
		Severity:    SeverityCritical,
		Category:    "credentials",
	},

	// Email addresses (potential PII leak)
	{
		Name:        "Email in Code",
		Regex:       regexp.MustCompile(`(?i)(admin|root|support|security|devops|ops|test|staging|prod)@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`),
		Description: "Infrastructure/admin email address detected",
		Severity:    SeverityLow,
		Category:    "pii",
	},

	// Hardcoded hostnames
	{
		Name:        "Production Hostname",
		Regex:       regexp.MustCompile(`(?i)(prod|production|live|api|internal)[.-][a-zA-Z0-9.-]+\.(com|io|net|org|co)`),
		Description: "Production hostname hardcoded",
		Severity:    SeverityMedium,
		Category:    "infrastructure",
	},

	// SSH connections
	{
		Name:        "SSH Connection String",
		Regex:       regexp.MustCompile(`ssh\s+[a-zA-Z0-9_-]+@[a-zA-Z0-9.-]+`),
		Description: "SSH connection string detected",
		Severity:    SeverityMedium,
		Category:    "infrastructure",
	},
}

// InfrastructurePatterns for IaC and container secrets
var InfrastructurePatterns = []AdvancedPattern{
	// Terraform
	{
		Name:        "Terraform Secret Variable",
		Regex:       regexp.MustCompile(`(?i)variable\s+"[^"]*secret[^"]*"\s*\{[^}]*default\s*=\s*"[^"]+"`),
		Description: "Terraform variable with hardcoded secret default",
		Severity:    SeverityCritical,
		Category:    "terraform",
	},
	{
		Name:        "Terraform Sensitive Value",
		Regex:       regexp.MustCompile(`(?i)(password|secret|key|token)\s*=\s*"[^"]{8,}"`),
		Description: "Potential secret in Terraform config",
		Severity:    SeverityHigh,
		Category:    "terraform",
	},

	// Kubernetes
	{
		Name:        "K8s Secret Data",
		Regex:       regexp.MustCompile(`(?i)data:\s*\n\s+[a-zA-Z_-]+:\s*[a-zA-Z0-9+/=]{20,}`),
		Description: "Kubernetes secret with base64 encoded data",
		Severity:    SeverityHigh,
		Category:    "kubernetes",
	},
	{
		Name:        "K8s Hardcoded Secret",
		Regex:       regexp.MustCompile(`(?i)stringData:\s*\n\s+[a-zA-Z_-]+:\s*[^\n]{8,}`),
		Description: "Kubernetes secret with plaintext data",
		Severity:    SeverityCritical,
		Category:    "kubernetes",
	},

	// Docker
	{
		Name:        "Docker ENV Secret",
		Regex:       regexp.MustCompile(`(?i)ENV\s+(PASSWORD|SECRET|API_KEY|TOKEN|PRIVATE_KEY)\s*=?\s*[^\n]{8,}`),
		Description: "Secret exposed in Dockerfile ENV",
		Severity:    SeverityCritical,
		Category:    "docker",
	},
	{
		Name:        "Docker ARG Secret",
		Regex:       regexp.MustCompile(`(?i)ARG\s+(PASSWORD|SECRET|API_KEY|TOKEN)\s*=\s*[^\n]+`),
		Description: "Secret in Dockerfile ARG with default",
		Severity:    SeverityHigh,
		Category:    "docker",
	},
	{
		Name:        "Docker Compose Secret",
		Regex:       regexp.MustCompile(`(?i)(password|secret|api_key|token):\s*['"]?[a-zA-Z0-9\-_]{8,}['"]?`),
		Description: "Hardcoded secret in docker-compose",
		Severity:    SeverityCritical,
		Category:    "docker",
	},

	// CloudFormation
	{
		Name:        "CloudFormation Secret",
		Regex:       regexp.MustCompile(`(?i)(Password|Secret|ApiKey|Token):\s*['"]?[^'"{\s]{8,}['"]?`),
		Description: "Potential secret in CloudFormation template",
		Severity:    SeverityHigh,
		Category:    "cloudformation",
	},

	// Ansible
	{
		Name:        "Ansible Vault Skip",
		Regex:       regexp.MustCompile(`(?i)ansible_password:\s*[^\s{]+`),
		Description: "Ansible password not using vault",
		Severity:    SeverityHigh,
		Category:    "ansible",
	},

	// Helm
	{
		Name:        "Helm Hardcoded Secret",
		Regex:       regexp.MustCompile(`(?i)(password|secret|key|token):\s*[^\s{]+\s*#.*hardcoded`),
		Description: "Hardcoded value in Helm chart",
		Severity:    SeverityHigh,
		Category:    "helm",
	},
}

// SensitiveFilePatterns for detecting sensitive file types
var SensitiveFilePatterns = []struct {
	Pattern     string
	Description string
	Severity    Severity
}{
	{"*.pem", "PEM certificate/key file", SeverityCritical},
	{"*.key", "Private key file", SeverityCritical},
	{"*.p12", "PKCS#12 certificate bundle", SeverityCritical},
	{"*.pfx", "PKCS#12 certificate bundle", SeverityCritical},
	{"*.keystore", "Java keystore file", SeverityCritical},
	{"*.jks", "Java keystore file", SeverityCritical},
	{"*.ppk", "PuTTY private key", SeverityCritical},
	{"id_rsa", "SSH private key", SeverityCritical},
	{"id_dsa", "SSH private key", SeverityCritical},
	{"id_ecdsa", "SSH private key", SeverityCritical},
	{"id_ed25519", "SSH private key", SeverityCritical},
	{".env", "Environment file (may contain secrets)", SeverityHigh},
	{".env.local", "Local environment file", SeverityHigh},
	{".env.production", "Production environment file", SeverityCritical},
	{".env.staging", "Staging environment file", SeverityHigh},
	{"credentials.json", "Credentials file", SeverityCritical},
	{"service-account*.json", "GCP service account", SeverityCritical},
	{"*-credentials.json", "Credentials file", SeverityCritical},
	{".npmrc", "NPM config (may contain tokens)", SeverityHigh},
	{".pypirc", "PyPI config (may contain tokens)", SeverityHigh},
	{".docker/config.json", "Docker config (may contain auth)", SeverityHigh},
	{"*.htpasswd", "HTTP password file", SeverityCritical},
	{".netrc", "Network credentials file", SeverityCritical},
	{"wp-config.php", "WordPress config", SeverityHigh},
	{"settings.py", "Django settings (check for secrets)", SeverityMedium},
	{"config.php", "PHP config file", SeverityMedium},
	{"database.yml", "Rails database config", SeverityHigh},
	{"secrets.yml", "Secrets configuration file", SeverityCritical},
	{"vault.yml", "Vault configuration", SeverityHigh},
}

// GetAllAdvancedPatterns returns all advanced patterns combined
func GetAllAdvancedPatterns() []AdvancedPattern {
	all := make([]AdvancedPattern, 0, len(SemanticPatterns)+len(SensitiveDataPatterns)+len(InfrastructurePatterns))
	all = append(all, SemanticPatterns...)
	all = append(all, SensitiveDataPatterns...)
	all = append(all, InfrastructurePatterns...)
	return all
}
