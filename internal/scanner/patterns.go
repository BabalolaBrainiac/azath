package scanner

import "regexp"

// Severity represents the severity level of a pattern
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

// Pattern represents a secret detection pattern with enhanced metadata
type Pattern struct {
	Name         string
	Regex        *regexp.Regexp
	Description  string
	Severity     Severity
	Category     string
	Validator    string // Name of validator to use (optional)
	Confidence   float64 // Base confidence score 0.0-1.0
}

// DefaultPatterns contains all enhanced built-in secret patterns
var DefaultPatterns = []Pattern{
	// ═══════════════════════════════════════════════════════════════
	// AI/ML API Keys - HIGH severity (critical for modern dev)
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "OpenAI API Key",
		Regex:       regexp.MustCompile(`sk-[a-zA-Z0-9]{48}`),
		Description: "OpenAI API key detected (provides access to GPT models)",
		Severity:    SeverityHigh,
		Category:    "ai_ml",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "OpenAI Project Key",
		Regex:       regexp.MustCompile(`sk-proj-[a-zA-Z0-9]{48}`),
		Description: "OpenAI project-scoped API key detected",
		Severity:    SeverityHigh,
		Category:    "ai_ml",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Anthropic API Key",
		Regex:       regexp.MustCompile(`sk-ant-[a-zA-Z0-9\-_]{95,}`),
		Description: "Anthropic API key detected (Claude access)",
		Severity:    SeverityHigh,
		Category:    "ai_ml",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Google AI API Key",
		Regex:       regexp.MustCompile(`AIza[0-9A-Za-z\-_]{35}`),
		Description: "Google AI/Gemini API key detected",
		Severity:    SeverityHigh,
		Category:    "ai_ml",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Hugging Face Token",
		Regex:       regexp.MustCompile(`hf_[a-zA-Z0-9]{34,}`),
		Description: "Hugging Face API token detected",
		Severity:    SeverityHigh,
		Category:    "ai_ml",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Replicate API Token",
		Regex:       regexp.MustCompile(`r8_[a-zA-Z0-9]{20,}`),
		Description: "Replicate API token detected",
		Severity:    SeverityHigh,
		Category:    "ai_ml",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Cohere API Key",
		Regex:       regexp.MustCompile(`[a-zA-Z0-9]{40,}`),
		Description: "Potential Cohere API key detected (requires manual verification)",
		Severity:    SeverityMedium,
		Category:    "ai_ml",
		Validator:   "",
		Confidence:  0.60,
	},
	{
		Name:        "Mistral API Key",
		Regex:       regexp.MustCompile(`[a-zA-Z0-9]{32}`),
		Description: "Potential Mistral API key detected",
		Severity:    SeverityMedium,
		Category:    "ai_ml",
		Validator:   "",
		Confidence:  0.60,
	},

	// ═══════════════════════════════════════════════════════════════
	// Cloud Provider Keys - CRITICAL severity (high impact)
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "AWS Access Key ID",
		Regex:       regexp.MustCompile(`\b(AKIA|ASIA|AROA|AIDA|AGPA|AOTA|ANPA|ANVA|APKA)[0-9A-Z]{16}\b`),
		Description: "AWS Access Key ID detected (may allow cloud resource access)",
		Severity:    SeverityHigh,
		Category:    "cloud",
		Validator:   "aws_key",
		Confidence:  0.95,
	},
	{
		Name:        "AWS Secret Access Key",
		Regex:       regexp.MustCompile(`(?i)aws[_-]?(?:secret[_-]?access[_-]?key|secret)['"\s]*[:=]['"\s]*[a-zA-Z0-9/+=]{40}`),
		Description: "AWS Secret Access Key detected (CRITICAL: full AWS account access)",
		Severity:    SeverityCritical,
		Category:    "cloud",
		Validator:   "",
		Confidence:  0.98,
	},
	{
		Name:        "AWS Session Token",
		Regex:       regexp.MustCompile(`(?i)aws[_-]?session[_-]?token['"\s]*[:=]['"\s]*[a-zA-Z0-9/+=]{100,}`),
		Description: "AWS Session Token detected (temporary credentials)",
		Severity:    SeverityHigh,
		Category:    "cloud",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Azure Storage Key",
		Regex:       regexp.MustCompile(`(?i)(?:AccountKey|azure[_-]?storage[_-]?key)['"\s]*[:=]['"\s]*[a-zA-Z0-9+/=]{86,}`),
		Description: "Azure Storage Key detected (full storage account access)",
		Severity:    SeverityCritical,
		Category:    "cloud",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Azure Service Principal Secret",
		Regex:       regexp.MustCompile(`(?i)(?:client[_-]?secret)['"\s]*[:=]['"\s]*[a-zA-Z0-9\-_~.]{32,}`),
		Description: "Azure Service Principal secret detected",
		Severity:    SeverityCritical,
		Category:    "cloud",
		Validator:   "",
		Confidence:  0.90,
	},
	{
		Name:        "GCP Service Account",
		Regex:       regexp.MustCompile(`"type":\s*"service_account"`),
		Description: "GCP Service Account JSON detected (contains private key)",
		Severity:    SeverityCritical,
		Category:    "cloud",
		Validator:   "",
		Confidence:  0.98,
	},
	{
		Name:        "GCP API Key",
		Regex:       regexp.MustCompile(`[a-zA-Z0-9_-]{39}`),
		Description: "Potential GCP API key detected",
		Severity:    SeverityHigh,
		Category:    "cloud",
		Validator:   "",
		Confidence:  0.70,
	},

	// ═══════════════════════════════════════════════════════════════
	// Version Control & CI/CD - HIGH severity
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "GitHub Token",
		Regex:       regexp.MustCompile(`gh[pousr]_[a-zA-Z0-9]{36}`),
		Description: "GitHub Personal Access Token detected",
		Severity:    SeverityHigh,
		Category:    "version_control",
		Validator:   "github",
		Confidence:  0.98,
	},
	{
		Name:        "GitHub Fine-grained PAT",
		Regex:       regexp.MustCompile(`github_pat_[a-zA-Z0-9]{22}_[a-zA-Z0-9]{59}`),
		Description: "GitHub Fine-grained Personal Access Token detected",
		Severity:    SeverityHigh,
		Category:    "version_control",
		Validator:   "github",
		Confidence:  0.99,
	},
	{
		Name:        "GitHub OAuth",
		Regex:       regexp.MustCompile(`[a-f0-9]{40}`),
		Description: "Potential GitHub OAuth token detected",
		Severity:    SeverityHigh,
		Category:    "version_control",
		Validator:   "",
		Confidence:  0.70,
	},
	{
		Name:        "GitLab Token",
		Regex:       regexp.MustCompile(`glpat-[a-zA-Z0-9\-_]{20,}`),
		Description: "GitLab Personal Access Token detected",
		Severity:    SeverityHigh,
		Category:    "version_control",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Bitbucket Token",
		Regex:       regexp.MustCompile(`(?i)bitbucket[_-]?(?:token|secret|key)['"\s]*[:=]['"\s]*[a-zA-Z0-9\-_]{20,}`),
		Description: "Bitbucket token detected",
		Severity:    SeverityHigh,
		Category:    "version_control",
		Validator:   "",
		Confidence:  0.90,
	},

	// ═══════════════════════════════════════════════════════════════
	// Database Connection Strings - CRITICAL (direct data access)
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "PostgreSQL Connection",
		Regex:       regexp.MustCompile(`postgres(?:ql)?://[^:]+:[^@]+@[^/]+/[^\s'"]+`),
		Description: "PostgreSQL connection string with credentials detected",
		Severity:    SeverityCritical,
		Category:    "database",
		Validator:   "",
		Confidence:  0.98,
	},
	{
		Name:        "MySQL Connection",
		Regex:       regexp.MustCompile(`mysql://[^:]+:[^@]+@[^/]+/[^\s'"]+`),
		Description: "MySQL connection string with credentials detected",
		Severity:    SeverityCritical,
		Category:    "database",
		Validator:   "",
		Confidence:  0.98,
	},
	{
		Name:        "MongoDB Connection",
		Regex:       regexp.MustCompile(`mongodb(\+srv)?://[^:]+:[^@]+@[^\s'"]+`),
		Description: "MongoDB connection string with credentials detected",
		Severity:    SeverityCritical,
		Category:    "database",
		Validator:   "",
		Confidence:  0.98,
	},
	{
		Name:        "Redis URL",
		Regex:       regexp.MustCompile(`redis://[^:]*:[^@]+@[^\s'"]+`),
		Description: "Redis URL with password detected",
		Severity:    SeverityCritical,
		Category:    "database",
		Validator:   "",
		Confidence:  0.98,
	},
	{
		Name:        "Cassandra Connection",
		Regex:       regexp.MustCompile(`cassandra://[^:]+:[^@]+@[^\s'"]+`),
		Description: "Cassandra connection string with credentials",
		Severity:    SeverityCritical,
		Category:    "database",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Elasticsearch URL",
		Regex:       regexp.MustCompile(`https?://[^:]+:[^@]+@[^\s'"]*elastic[^\s'"]*`),
		Description: "Elasticsearch URL with credentials detected",
		Severity:    SeverityHigh,
		Category:    "database",
		Validator:   "",
		Confidence:  0.90,
	},

	// ═══════════════════════════════════════════════════════════════
	// Authentication Tokens - HIGH severity
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "JWT Token",
		Regex:       regexp.MustCompile(`eyJ[a-zA-Z0-9_-]*\.eyJ[a-zA-Z0-9_-]*\.[a-zA-Z0-9_-]*`),
		Description: "JWT (JSON Web Token) detected",
		Severity:    SeverityHigh,
		Category:    "authentication",
		Validator:   "jwt",
		Confidence:  0.90,
	},
	{
		Name:        "Bearer Token",
		Regex:       regexp.MustCompile(`(?i)bearer\s+[a-zA-Z0-9\-_.]{20,}`),
		Description: "Bearer token detected",
		Severity:    SeverityHigh,
		Category:    "authentication",
		Validator:   "",
		Confidence:  0.85,
	},
	{
		Name:        "Basic Auth",
		Regex:       regexp.MustCompile(`(?i)basic\s+[a-zA-Z0-9+/=]{20,}`),
		Description: "Basic authentication credentials detected",
		Severity:    SeverityHigh,
		Category:    "authentication",
		Validator:   "",
		Confidence:  0.90,
	},
	{
		Name:        "API Key Generic",
		Regex:       regexp.MustCompile(`(?i)(?:api[_-]?key|apikey|api[_-]?token)['"\s]*[:=]['"\s]*['"][a-zA-Z0-9\-_]{20,}['"]`),
		Description: "Generic API key pattern detected",
		Severity:    SeverityMedium,
		Category:    "authentication",
		Validator:   "",
		Confidence:  0.75,
	},
	{
		Name:        "OAuth Access Token",
		Regex:       regexp.MustCompile(`[a-f0-9]{32,}-[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}`),
		Description: "OAuth access token pattern detected",
		Severity:    SeverityHigh,
		Category:    "authentication",
		Validator:   "",
		Confidence:  0.70,
	},

	// ═══════════════════════════════════════════════════════════════
	// Private Keys - CRITICAL (highest severity)
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "Private Key PEM",
		Regex:       regexp.MustCompile(`-----BEGIN (?:RSA |EC |DSA |OPENSSH |PGP )?PRIVATE KEY-----`),
		Description: "Private key block detected (CRITICAL: cryptographic key exposure)",
		Severity:    SeverityCritical,
		Category:    "cryptography",
		Validator:   "",
		Confidence:  0.99,
	},
	{
		Name:        "SSH Private Key",
		Regex:       regexp.MustCompile(`-----BEGIN OPENSSH PRIVATE KEY-----`),
		Description: "SSH private key detected (CRITICAL: server access key)",
		Severity:    SeverityCritical,
		Category:    "cryptography",
		Validator:   "",
		Confidence:  0.99,
	},
	{
		Name:        "PGP Private Key",
		Regex:       regexp.MustCompile(`-----BEGIN PGP PRIVATE KEY BLOCK-----`),
		Description: "PGP private key detected (CRITICAL: encryption/signing key)",
		Severity:    SeverityCritical,
		Category:    "cryptography",
		Validator:   "",
		Confidence:  0.99,
	},
	{
		Name:        "RSA Private Key",
		Regex:       regexp.MustCompile(`-----BEGIN RSA PRIVATE KEY-----`),
		Description: "RSA private key detected (CRITICAL: asymmetric key exposure)",
		Severity:    SeverityCritical,
		Category:    "cryptography",
		Validator:   "",
		Confidence:  0.99,
	},
	{
		Name:        "EC Private Key",
		Regex:       regexp.MustCompile(`-----BEGIN EC PRIVATE KEY-----`),
		Description: "Elliptic Curve private key detected (CRITICAL)",
		Severity:    SeverityCritical,
		Category:    "cryptography",
		Validator:   "",
		Confidence:  0.99,
	},
	{
		Name:        "Ed25519 Private Key",
		Regex:       regexp.MustCompile(`-----BEGIN OPENSSH PRIVATE KEY-----`),
		Description: "Ed25519 SSH private key detected (CRITICAL)",
		Severity:    SeverityCritical,
		Category:    "cryptography",
		Validator:   "",
		Confidence:  0.99,
	},
	{
		Name:        "Certificate PEM",
		Regex:       regexp.MustCompile(`-----BEGIN CERTIFICATE-----`),
		Description: "X.509 certificate detected (verify not private key)",
		Severity:    SeverityMedium,
		Category:    "cryptography",
		Validator:   "",
		Confidence:  0.80,
	},

	// ═══════════════════════════════════════════════════════════════
	// Payment & Commerce - CRITICAL (financial risk)
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "Stripe Live Secret Key",
		Regex:       regexp.MustCompile(`sk_live_[a-zA-Z0-9]{24,}`),
		Description: "Stripe LIVE secret key detected (CRITICAL: financial transactions)",
		Severity:    SeverityCritical,
		Category:    "payment",
		Validator:   "stripe",
		Confidence:  0.98,
	},
	{
		Name:        "Stripe Test Secret Key",
		Regex:       regexp.MustCompile(`sk_test_[a-zA-Z0-9]{24,}`),
		Description: "Stripe TEST secret key detected (lower risk but still sensitive)",
		Severity:    SeverityMedium,
		Category:    "payment",
		Validator:   "stripe",
		Confidence:  0.95,
	},
	{
		Name:        "Stripe Restricted Key",
		Regex:       regexp.MustCompile(`rk_live_[a-zA-Z0-9]{24,}`),
		Description: "Stripe restricted key detected",
		Severity:    SeverityHigh,
		Category:    "payment",
		Validator:   "stripe",
		Confidence:  0.95,
	},
	{
		Name:        "PayPal Client ID",
		Regex:       regexp.MustCompile(`(?i)paypal[_-]?(?:client[_-]?id|secret)['"\s]*[:=]['"\s]*[a-zA-Z0-9\-_]{20,}`),
		Description: "PayPal credentials detected",
		Severity:    SeverityHigh,
		Category:    "payment",
		Validator:   "",
		Confidence:  0.85,
	},
	{
		Name:        "Square Access Token",
		Regex:       regexp.MustCompile(`sq0[a-z]{3}-[a-zA-Z0-9\-_]{22,}`),
		Description: "Square access token detected",
		Severity:    SeverityHigh,
		Category:    "payment",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Braintree Token",
		Regex:       regexp.MustCompile(`access_token\$production\$[a-z0-9]{16}\$[a-z0-9]{32}`),
		Description: "Braintree access token detected",
		Severity:    SeverityHigh,
		Category:    "payment",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Credit Card Number",
		Regex:       regexp.MustCompile(`\b(?:4[0-9]{12}(?:[0-9]{3})?|5[1-5][0-9]{14}|3[47][0-9]{13}|3(?:0[0-5]|[68][0-9])[0-9]{11}|6(?:011|5[0-9]{2})[0-9]{12}|(?:2131|1800|35\d{3})\d{11})\b`),
		Description: "Credit card number detected (CRITICAL: PCI violation)",
		Severity:    SeverityCritical,
		Category:    "payment",
		Validator:   "credit_card",
		Confidence:  0.85,
	},

	// ═══════════════════════════════════════════════════════════════
	// Communication Services - HIGH severity
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "Twilio API Key",
		Regex:       regexp.MustCompile(`SK[0-9a-fA-F]{32}`),
		Description: "Twilio API Key detected",
		Severity:    SeverityHigh,
		Category:    "communication",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Twilio Account SID",
		Regex:       regexp.MustCompile(`AC[a-zA-Z0-9]{32}`),
		Description: "Twilio Account SID detected",
		Severity:    SeverityMedium,
		Category:    "communication",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Twilio Auth Token",
		Regex:       regexp.MustCompile(`(?i)twilio[_-]?(?:auth[_-]?token|token)['"\s]*[:=]['"\s]*[a-f0-9]{32}`),
		Description: "Twilio Auth Token detected",
		Severity:    SeverityHigh,
		Category:    "communication",
		Validator:   "",
		Confidence:  0.90,
	},
	{
		Name:        "SendGrid API Key",
		Regex:       regexp.MustCompile(`SG\.[a-zA-Z0-9\-_]{22}\.[a-zA-Z0-9\-_]{43}`),
		Description: "SendGrid API key detected",
		Severity:    SeverityHigh,
		Category:    "communication",
		Validator:   "",
		Confidence:  0.98,
	},
	{
		Name:        "Mailchimp API Key",
		Regex:       regexp.MustCompile(`[a-f0-9]{32}-us[0-9]{1,2}`),
		Description: "Mailchimp API key detected",
		Severity:    SeverityHigh,
		Category:    "communication",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Mailgun API Key",
		Regex:       regexp.MustCompile(`key-[0-9a-zA-Z]{32}`),
		Description: "Mailgun API key detected",
		Severity:    SeverityHigh,
		Category:    "communication",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Slack Token",
		Regex:       regexp.MustCompile(`xox[baprs]-[0-9]{10,13}-[0-9]{10,13}[a-zA-Z0-9-]*`),
		Description: "Slack token detected",
		Severity:    SeverityHigh,
		Category:    "communication",
		Validator:   "slack",
		Confidence:  0.95,
	},
	{
		Name:        "Slack Webhook URL",
		Regex:       regexp.MustCompile(`https://hooks\.slack\.com/services/T[a-zA-Z0-9_]{8}/B[a-zA-Z0-9_]{8}/[a-zA-Z0-9_]{24}`),
		Description: "Slack incoming webhook URL detected",
		Severity:    SeverityMedium,
		Category:    "communication",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Discord Token",
		Regex:       regexp.MustCompile(`(?i)(?:discord[_-]?token|bot[_-]?token)['"\s]*[:=]['"\s]*[a-zA-Z0-9\-_.]{50,}`),
		Description: "Discord token detected",
		Severity:    SeverityHigh,
		Category:    "communication",
		Validator:   "",
		Confidence:  0.90,
	},
	{
		Name:        "Discord Webhook",
		Regex:       regexp.MustCompile(`https://discord(?:app)?\.com/api/webhooks/[0-9]{18}/[a-zA-Z0-9\-_]{68}`),
		Description: "Discord webhook URL detected",
		Severity:    SeverityMedium,
		Category:    "communication",
		Validator:   "",
		Confidence:  0.95,
	},

	// ═══════════════════════════════════════════════════════════════
	// Infrastructure & DevOps - HIGH severity
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "Docker Registry Auth",
		Regex:       regexp.MustCompile(`(?i)"auth":\s*"[a-zA-Z0-9+/=]{20,}"`),
		Description: "Docker registry auth detected",
		Severity:    SeverityHigh,
		Category:    "infrastructure",
		Validator:   "",
		Confidence:  0.90,
	},
	{
		Name:        "NPM Token",
		Regex:       regexp.MustCompile(`npm_[a-zA-Z0-9]{36}`),
		Description: "NPM access token detected",
		Severity:    SeverityHigh,
		Category:    "infrastructure",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "PyPI Token",
		Regex:       regexp.MustCompile(`pypi-[A-Za-z0-9-_]{50,}`),
		Description: "PyPI API token detected",
		Severity:    SeverityHigh,
		Category:    "infrastructure",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Terraform State",
		Regex:       regexp.MustCompile(`(?i)"type":\s*"hashicorp/`),
		Description: "Terraform state file detected (may contain secrets)",
		Severity:    SeverityMedium,
		Category:    "infrastructure",
		Validator:   "",
		Confidence:  0.80,
	},
	{
		Name:        "Kubernetes Secret",
		Regex:       regexp.MustCompile(`(?i)kind:\s*Secret`),
		Description: "Kubernetes Secret resource detected",
		Severity:    SeverityHigh,
		Category:    "infrastructure",
		Validator:   "",
		Confidence:  0.85,
	},

	// ═══════════════════════════════════════════════════════════════
	// SaaS Platform Keys - HIGH severity
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "Sentry DSN",
		Regex:       regexp.MustCompile(`https://[a-f0-9]{32}@[a-z0-9]+\.ingest\.sentry\.io`),
		Description: "Sentry DSN with secret detected",
		Severity:    SeverityHigh,
		Category:    "saas",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Datadog API Key",
		Regex:       regexp.MustCompile(`(?i)(?:dd[_-]?api[_-]?key|datadog[_-]?api[_-]?key)['"\s]*[:=]['"\s]*['"]?[a-f0-9]{32}['"]?`),
		Description: "Datadog API key detected",
		Severity:    SeverityHigh,
		Category:    "saas",
		Validator:   "",
		Confidence:  0.90,
	},
	{
		Name:        "Postman API Key",
		Regex:       regexp.MustCompile(`PMAK-[a-f0-9]{24}-[a-f0-9]{34}`),
		Description: "Postman API key detected",
		Severity:    SeverityHigh,
		Category:    "saas",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Notion Token",
		Regex:       regexp.MustCompile(`secret_[A-Za-z0-9]{43}`),
		Description: "Notion integration token detected",
		Severity:    SeverityHigh,
		Category:    "saas",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Linear API Key",
		Regex:       regexp.MustCompile(`lin_api_[A-Za-z0-9]{40}`),
		Description: "Linear API key detected",
		Severity:    SeverityHigh,
		Category:    "saas",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Supabase Key",
		Regex:       regexp.MustCompile(`sbp_[a-f0-9]{40}`),
		Description: "Supabase service key detected",
		Severity:    SeverityHigh,
		Category:    "saas",
		Validator:   "",
		Confidence:  0.95,
	},
	{
		Name:        "Vercel Token",
		Regex:       regexp.MustCompile(`(?i)vercel[_-]?token['"\s]*[:=]['"\s]*['"]?[A-Za-z0-9]{24}['"]?`),
		Description: "Vercel deployment token detected",
		Severity:    SeverityHigh,
		Category:    "saas",
		Validator:   "",
		Confidence:  0.85,
	},
	{
		Name:        "Atlassian API Token",
		Regex:       regexp.MustCompile(`(?i)atlassian[_-]?token['"\s]*[:=]['"\s]*['"]?[A-Za-z0-9]{24,}['"]?`),
		Description: "Atlassian/Jira API token detected",
		Severity:    SeverityHigh,
		Category:    "saas",
		Validator:   "",
		Confidence:  0.85,
	},

	// ═══════════════════════════════════════════════════════════════
	// Generic Patterns - MEDIUM severity (potential false positives)
	// ═══════════════════════════════════════════════════════════════
	{
		Name:        "Generic Secret",
		Regex:       regexp.MustCompile(`(?i)(?:secret|password|passwd|pwd)['"\s]*[:=]['"\s]*['"][^'"]{8,}['"]`),
		Description: "Generic secret/password pattern detected",
		Severity:    SeverityMedium,
		Category:    "generic",
		Validator:   "",
		Confidence:  0.70,
	},
	{
		Name:        "Generic Token",
		Regex:       regexp.MustCompile(`(?i)(?:auth[_-]?token|access[_-]?token|refresh[_-]?token)['"\s]*[:=]['"\s]*['"][a-zA-Z0-9\-_.]{20,}['"]`),
		Description: "Generic token pattern detected",
		Severity:    SeverityMedium,
		Category:    "generic",
		Validator:   "",
		Confidence:  0.70,
	},
	{
		Name:        "URL with Credentials",
		Regex:       regexp.MustCompile(`https?://[^:]+:[^@]+@[^\s'"]+`),
		Description: "URL with embedded credentials detected",
		Severity:    SeverityCritical,
		Category:    "credentials",
		Validator:   "",
		Confidence:  0.90,
	},
}

// GetPatternsByCategory returns all patterns in a specific category
func GetPatternsByCategory(category string) []Pattern {
	var result []Pattern
	for _, p := range DefaultPatterns {
		if p.Category == category {
			result = append(result, p)
		}
	}
	return result
}

// GetPatternsBySeverity returns all patterns with a specific severity
func GetPatternsBySeverity(severity Severity) []Pattern {
	var result []Pattern
	for _, p := range DefaultPatterns {
		if p.Severity == severity {
			result = append(result, p)
		}
	}
	return result
}

// GetPatternByName returns a pattern by name
func GetPatternByName(name string) (Pattern, bool) {
	for _, p := range DefaultPatterns {
		if p.Name == name {
			return p, true
		}
	}
	return Pattern{}, false
}

// GetSeverityForPattern returns the severity for a given pattern name
func GetSeverityForPattern(patternName string) Severity {
	if p, ok := GetPatternByName(patternName); ok {
		return p.Severity
	}
	return SeverityLow
}

// GetCategoryForPattern returns the category for a given pattern name
func GetCategoryForPattern(patternName string) string {
	if p, ok := GetPatternByName(patternName); ok {
		return p.Category
	}
	return "unknown"
}
