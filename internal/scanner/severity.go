package scanner

// Severity represents the severity level of a finding or pattern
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
