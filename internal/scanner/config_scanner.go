package scanner

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// ConfigScanner parses and scans configuration files
type ConfigScanner struct {
	sensitiveKeys []string
}

// NewConfigScanner creates a scanner for config files
func NewConfigScanner() *ConfigScanner {
	return &ConfigScanner{
		sensitiveKeys: []string{
			"password", "passwd", "pwd", "pass",
			"secret", "secret_key", "secretkey",
			"api_key", "apikey", "api-key",
			"token", "auth_token", "access_token", "refresh_token",
			"private_key", "privatekey", "private-key",
			"credentials", "credential",
			"connection_string", "connectionstring",
			"database_url", "db_url", "db_password",
			"aws_secret", "aws_access_key",
			"encryption_key", "signing_key",
			"client_secret", "oauth_secret",
			"jwt_secret", "session_secret",
			"webhook_secret", "stripe_secret",
			"sendgrid_key", "twilio_auth",
		},
	}
}

// ScanConfigFile scans a configuration file for secrets
func (cs *ConfigScanner) ScanConfigFile(path string) []Finding {
	ext := strings.ToLower(filepath.Ext(path))
	base := strings.ToLower(filepath.Base(path))

	switch {
	case ext == ".json":
		return cs.scanJSON(path)
	case ext == ".yaml" || ext == ".yml":
		return cs.scanYAML(path)
	case ext == ".toml":
		return cs.scanTOML(path)
	case ext == ".xml":
		return cs.scanXML(path)
	case base == ".env" || strings.HasPrefix(base, ".env."):
		return cs.scanEnvFile(path)
	case ext == ".ini" || ext == ".cfg" || ext == ".conf":
		return cs.scanINI(path)
	case ext == ".properties":
		return cs.scanProperties(path)
	default:
		return nil
	}
}

// scanJSON parses and scans JSON files
func (cs *ConfigScanner) scanJSON(path string) []Finding {
	var findings []Finding

	content, err := os.ReadFile(path)
	if err != nil {
		return findings
	}

	var data interface{}
	if err := json.Unmarshal(content, &data); err != nil {
		return findings
	}

	cs.scanValue(path, "", data, &findings)
	return findings
}

// scanYAML parses and scans YAML files
func (cs *ConfigScanner) scanYAML(path string) []Finding {
	var findings []Finding

	content, err := os.ReadFile(path)
	if err != nil {
		return findings
	}

	var data interface{}
	if err := yaml.Unmarshal(content, &data); err != nil {
		return findings
	}

	cs.scanValue(path, "", data, &findings)
	return findings
}

// scanValue recursively scans a parsed config value
func (cs *ConfigScanner) scanValue(path, keyPath string, value interface{}, findings *[]Finding) {
	switch v := value.(type) {
	case map[string]interface{}:
		for key, val := range v {
			newPath := key
			if keyPath != "" {
				newPath = keyPath + "." + key
			}
			cs.scanValue(path, newPath, val, findings)
		}
	case map[interface{}]interface{}:
		for key, val := range v {
			keyStr, ok := key.(string)
			if !ok {
				continue
			}
			newPath := keyStr
			if keyPath != "" {
				newPath = keyPath + "." + keyStr
			}
			cs.scanValue(path, newPath, val, findings)
		}
	case []interface{}:
		for i, item := range v {
			cs.scanValue(path, keyPath+"["+string(rune('0'+i))+"]", item, findings)
		}
	case string:
		// Check if this key looks sensitive
		if cs.isSensitiveKey(keyPath) && cs.isLikelySecret(v) {
			*findings = append(*findings, Finding{
				File:        path,
				Line:        0, // Config parsing doesn't give us line numbers easily
				Pattern:     "Config Secret",
				Match:       keyPath + ": " + redact(v),
				Description: "Sensitive key with potential secret value in config file",
			})
		}
	}
}

// isSensitiveKey checks if a key name indicates sensitive data
func (cs *ConfigScanner) isSensitiveKey(key string) bool {
	lower := strings.ToLower(key)
	for _, sensitive := range cs.sensitiveKeys {
		if strings.Contains(lower, sensitive) {
			return true
		}
	}
	return false
}

// isLikelySecret checks if a value looks like a real secret
func (cs *ConfigScanner) isLikelySecret(value string) bool {
	// Skip empty/placeholder values
	if len(value) < 8 {
		return false
	}

	lower := strings.ToLower(value)
	placeholders := []string{
		"example", "placeholder", "your-", "xxx", "***",
		"changeme", "replace", "insert", "<your", "${", "{{",
		"todo", "fixme", "null", "none", "empty",
	}

	for _, ph := range placeholders {
		if strings.Contains(lower, ph) {
			return false
		}
	}

	// High entropy is a good indicator
	if len(value) >= 16 && calculateEntropy(value) > 3.5 {
		return true
	}

	// Looks like a token/key pattern
	secretPatterns := []*regexp.Regexp{
		regexp.MustCompile(`^[a-zA-Z0-9\-_]{20,}$`),
		regexp.MustCompile(`^[a-f0-9]{32,}$`),
		regexp.MustCompile(`^[A-Za-z0-9+/=]{20,}$`),
	}

	for _, pattern := range secretPatterns {
		if pattern.MatchString(value) {
			return true
		}
	}

	return false
}

// scanEnvFile scans .env files
func (cs *ConfigScanner) scanEnvFile(path string) []Finding {
	var findings []Finding

	file, err := os.Open(path)
	if err != nil {
		return findings
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip comments and empty lines
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.Trim(strings.TrimSpace(parts[1]), `"'`)

		if cs.isSensitiveKey(key) && cs.isLikelySecret(value) {
			findings = append(findings, Finding{
				File:        path,
				Line:        lineNum,
				Pattern:     "Env Secret",
				Match:       key + "=" + redact(value),
				Description: "Sensitive environment variable with potential secret",
			})
		}
	}

	return findings
}

// scanTOML scans TOML files
func (cs *ConfigScanner) scanTOML(path string) []Finding {
	var findings []Finding

	file, err := os.Open(path)
	if err != nil {
		return findings
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0
	currentSection := ""

	keyValueRegex := regexp.MustCompile(`^\s*([a-zA-Z0-9_-]+)\s*=\s*["']?([^"'\n]+)["']?\s*$`)
	sectionRegex := regexp.MustCompile(`^\s*\[([^\]]+)\]\s*$`)

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Check for section headers
		if match := sectionRegex.FindStringSubmatch(line); match != nil {
			currentSection = match[1]
			continue
		}

		// Check for key-value pairs
		if match := keyValueRegex.FindStringSubmatch(line); match != nil {
			key := match[1]
			value := match[2]

			fullKey := key
			if currentSection != "" {
				fullKey = currentSection + "." + key
			}

			if cs.isSensitiveKey(fullKey) && cs.isLikelySecret(value) {
				findings = append(findings, Finding{
					File:        path,
					Line:        lineNum,
					Pattern:     "TOML Secret",
					Match:       fullKey + " = " + redact(value),
					Description: "Sensitive key in TOML file",
				})
			}
		}
	}

	return findings
}

// scanXML scans XML files for sensitive values
func (cs *ConfigScanner) scanXML(path string) []Finding {
	var findings []Finding

	content, err := os.ReadFile(path)
	if err != nil {
		return findings
	}

	lines := strings.Split(string(content), "\n")

	// Simple regex-based XML scanning
	attrRegex := regexp.MustCompile(`(?i)(password|secret|key|token|credential)[^=]*=\s*["']([^"']+)["']`)
	elemRegex := regexp.MustCompile(`(?i)<(password|secret|key|token|credential)[^>]*>([^<]+)</`)

	for lineNum, line := range lines {
		// Check attributes
		if matches := attrRegex.FindAllStringSubmatch(line, -1); matches != nil {
			for _, match := range matches {
				if len(match) >= 3 && cs.isLikelySecret(match[2]) {
					findings = append(findings, Finding{
						File:        path,
						Line:        lineNum + 1,
						Pattern:     "XML Secret",
						Match:       match[1] + "=" + redact(match[2]),
						Description: "Sensitive attribute in XML file",
					})
				}
			}
		}

		// Check elements
		if matches := elemRegex.FindAllStringSubmatch(line, -1); matches != nil {
			for _, match := range matches {
				if len(match) >= 3 && cs.isLikelySecret(match[2]) {
					findings = append(findings, Finding{
						File:        path,
						Line:        lineNum + 1,
						Pattern:     "XML Secret",
						Match:       "<" + match[1] + ">" + redact(match[2]),
						Description: "Sensitive element in XML file",
					})
				}
			}
		}
	}

	return findings
}

// scanINI scans INI/CFG files
func (cs *ConfigScanner) scanINI(path string) []Finding {
	var findings []Finding

	file, err := os.Open(path)
	if err != nil {
		return findings
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0
	currentSection := ""

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip comments and empty lines
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		// Section header
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			currentSection = line[1 : len(line)-1]
			continue
		}

		// Key=value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		fullKey := key
		if currentSection != "" {
			fullKey = currentSection + "." + key
		}

		if cs.isSensitiveKey(fullKey) && cs.isLikelySecret(value) {
			findings = append(findings, Finding{
				File:        path,
				Line:        lineNum,
				Pattern:     "INI Secret",
				Match:       fullKey + "=" + redact(value),
				Description: "Sensitive key in INI/config file",
			})
		}
	}

	return findings
}

// scanProperties scans Java .properties files
func (cs *ConfigScanner) scanProperties(path string) []Finding {
	// Same logic as INI files
	return cs.scanINI(path)
}
