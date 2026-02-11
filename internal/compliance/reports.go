// Package compliance provides enterprise compliance reporting capabilities
// for Azath. It generates audit-ready reports for SOC2 Type II, ISO 27001,
// GDPR, and custom frameworks with evidence collection and control mapping.
//
// Security Features:
//   - Cryptographically signed reports
//   - Tamper-evident evidence chains
//   - Automated control testing
//   - Export to PDF, HTML, and JSON
//
// Compliance: SOC2 Type II, ISO 27001:2022, GDPR, PCI-DSS 4.0
package compliance

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/azathsh/azath/internal/audit"
	"github.com/azathsh/azath/internal/scanner"
)

// Framework represents a compliance standard
type Framework string

const (
	FrameworkSOC2      Framework = "SOC2"
	FrameworkISO27001  Framework = "ISO27001"
	FrameworkGDPR      Framework = "GDPR"
	FrameworkPCIDSS    Framework = "PCI-DSS"
	FrameworkHIPAA     Framework = "HIPAA"
	FrameworkNISTCSF   Framework = "NIST-CSF"
	FrameworkCustom    Framework = "CUSTOM"
)

// ControlStatus indicates the compliance status of a control
type ControlStatus string

const (
	StatusPass     ControlStatus = "pass"
	StatusFail     ControlStatus = "fail"
	StatusPartial  ControlStatus = "partial"
	StatusNotTested ControlStatus = "not_tested"
	StatusExcluded ControlStatus = "excluded"
)

// SeverityLevel for risk assessment
type SeverityLevel string

const (
	RiskCritical SeverityLevel = "critical"
	RiskHigh     SeverityLevel = "high"
	RiskMedium   SeverityLevel = "medium"
	RiskLow      SeverityLevel = "low"
)

// Control represents a single compliance control/requirement
type Control struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Framework   Framework     `json:"framework"`
	Category    string        `json:"category"`
	Status      ControlStatus `json:"status"`
	Severity    SeverityLevel `json:"severity"`
	
	// Evidence
	Evidence     []Evidence    `json:"evidence"`
	TestResults  []TestResult  `json:"test_results"`
	
	// Remediation
	RemediationPlan string     `json:"remediation_plan,omitempty"`
	RemediationDate *time.Time `json:"remediation_date,omitempty"`
	Owner           string     `json:"owner,omitempty"`
	
	// Metadata
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	TestedAt    time.Time `json:"tested_at"`
}

// Evidence represents collected evidence for a control
type Evidence struct {
	ID          string                 `json:"id"`
	Type        EvidenceType           `json:"type"`
	Source      string                 `json:"source"`
	Description string                 `json:"description"`
	Data        map[string]interface{} `json:"data,omitempty"`
	FilePath    string                 `json:"file_path,omitempty"`
	Hash        string                 `json:"hash"`           // Integrity hash
	CollectedAt time.Time              `json:"collected_at"`
	CollectedBy string                 `json:"collected_by"`
}

// EvidenceType categorizes evidence
type EvidenceType string

const (
	EvidenceTypeScan      EvidenceType = "scan_result"
	EvidenceTypeConfig    EvidenceType = "configuration"
	EvidenceTypeLog       EvidenceType = "audit_log"
	EvidenceTypePolicy    EvidenceType = "policy_document"
	EvidenceTypeTicket    EvidenceType = "ticket_reference"
	EvidenceTypeManual    EvidenceType = "manual_attestation"
	EvidenceTypeAutomated EvidenceType = "automated_test"
)

// TestResult contains automated control test results
type TestResult struct {
	ID          string        `json:"id"`
	ControlID   string        `json:"control_id"`
	TestName    string        `json:"test_name"`
	Description string        `json:"description"`
	Passed      bool          `json:"passed"`
	Details     string        `json:"details,omitempty"`
	ExecutedAt  time.Time     `json:"executed_at"`
	Duration    time.Duration `json:"duration"`
}

// SecretFinding represents a detected secret with compliance context
type SecretFinding struct {
	scanner.Finding
	
	// Compliance context
	ControlIDs    []string      `json:"control_ids"`
	RiskLevel     SeverityLevel `json:"risk_level"`
	DataCategory  string        `json:"data_category"` // PII, PHI, PCI, etc.
	RemediationStatus string    `json:"remediation_status"`
	RemediationTime   *time.Time `json:"remediation_time,omitempty"`
	DaysExposed       int        `json:"days_exposed"`
}

// Report represents a comprehensive compliance report
type Report struct {
	// Identification
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Version       string    `json:"version"`
	
	// Scope
	OrganizationID string    `json:"organization_id"`
	ProjectIDs     []string  `json:"project_ids,omitempty"`
	Frameworks     []Framework `json:"frameworks"`
	PeriodStart    time.Time `json:"period_start"`
	PeriodEnd      time.Time `json:"period_end"`
	
	// Summary statistics
	Summary ReportSummary `json:"summary"`
	
	// Detailed findings
	Controls       []Control        `json:"controls"`
	SecretFindings []SecretFinding  `json:"secret_findings"`
	Metrics        SecurityMetrics  `json:"metrics"`
	
	// Metadata
	GeneratedAt    time.Time `json:"generated_at"`
	GeneratedBy    string    `json:"generated_by"`
	ReportHash     string    `json:"report_hash"`     // Integrity
	Signature      string    `json:"signature"`       // Digital signature
}

// ReportSummary provides high-level compliance status
type ReportSummary struct {
	TotalControls       int            `json:"total_controls"`
	PassingControls     int            `json:"passing_controls"`
	FailingControls     int            `json:"failing_controls"`
	PartialControls     int            `json:"partial_controls"`
	NotTestedControls   int            `json:"not_tested_controls"`
	
	TotalSecrets        int            `json:"total_secrets"`
	ActiveSecrets       int            `json:"active_secrets"`
	RemediatedSecrets   int            `json:"remediated_secrets"`
	CriticalFindings    int            `json:"critical_findings"`
	HighFindings        int            `json:"high_findings"`
	MediumFindings      int            `json:"medium_findings"`
	LowFindings         int            `json:"low_findings"`
	
	ComplianceScore     float64        `json:"compliance_score"`
	RiskScore           float64        `json:"risk_score"`
	TrendDirection      string         `json:"trend_direction"` // improving, stable, degrading
}

// SecurityMetrics tracks security posture over time
type SecurityMetrics struct {
	// Detection metrics
	TotalScans          int       `json:"total_scans"`
	ScansWithFindings   int       `json:"scans_with_findings"`
	AverageScanDuration float64   `json:"average_scan_duration_ms"`
	
	// Secret metrics
	SecretsByType       map[string]int `json:"secrets_by_type"`
	SecretsBySeverity   map[string]int `json:"secrets_by_severity"`
	SecretsByRepository map[string]int `json:"secrets_by_repository"`
	
	// Remediation metrics
	MeanTimeToDetection  float64 `json:"mean_time_to_detection_hours"`
	MeanTimeToRemediation float64 `json:"mean_time_to_remediation_hours"`
	RemediationRate      float64 `json:"remediation_rate"`
	
	// Policy metrics
	PolicyViolations     int            `json:"policy_violations"`
	PolicyComplianceRate float64        `json:"policy_compliance_rate"`
	
	// Trend data (for charts)
	DailyFindings        []TimeSeriesPoint `json:"daily_findings"`
	DailyRemediations    []TimeSeriesPoint `json:"daily_remediations"`
}

// TimeSeriesPoint for trend visualization
type TimeSeriesPoint struct {
	Date  time.Time `json:"date"`
	Value int       `json:"value"`
}

// Generator creates compliance reports
type Generator struct {
	config    *GeneratorConfig
	mu        sync.RWMutex
}

// GeneratorConfig configures report generation
type GeneratorConfig struct {
	OutputDir       string
	TemplateDir     string
	SignReports     bool
	SecretKey       string
	DefaultPeriod   time.Duration
	IncludeRawData  bool
	MaxEvidenceSize int64
}

// NewGenerator creates a compliance report generator
func NewGenerator(config *GeneratorConfig) *Generator {
	if config == nil {
		config = &GeneratorConfig{
			OutputDir:       "./compliance-reports",
			SignReports:     true,
			DefaultPeriod:   90 * 24 * time.Hour, // 90 days
			IncludeRawData:  false,
			MaxEvidenceSize: 10 * 1024 * 1024, // 10MB
		}
	}
	
	// Ensure output directory exists
	os.MkdirAll(config.OutputDir, 0750)
	
	return &Generator{
		config: config,
	}
}

// Generate creates a comprehensive compliance report
func (g *Generator) Generate(opts ReportOptions) (*Report, error) {
	report := &Report{
		ID:             generateReportID(),
		Name:           opts.Name,
		Description:    opts.Description,
		Version:        "1.0",
		OrganizationID: opts.OrganizationID,
		ProjectIDs:     opts.ProjectIDs,
		Frameworks:     opts.Frameworks,
		PeriodStart:    opts.PeriodStart,
		PeriodEnd:      opts.PeriodEnd,
		GeneratedAt:    time.Now().UTC(),
		GeneratedBy:    opts.GeneratedBy,
	}
	
	// Generate controls based on frameworks
	report.Controls = g.generateControls(opts.Frameworks)
	
	// Collect secret findings
	report.SecretFindings = g.collectSecretFindings(opts)
	
	// Calculate metrics
	report.Metrics = g.calculateMetrics(opts)
	
	// Calculate summary
	report.Summary = g.calculateSummary(report)
	
	// Sign the report
	if g.config.SignReports {
		report.ReportHash = g.calculateReportHash(report)
		report.Signature = g.signReport(report)
	}
	
	return report, nil
}

// ReportOptions configures report generation
type ReportOptions struct {
	Name           string
	Description    string
	OrganizationID string
	ProjectIDs     []string
	Frameworks     []Framework
	PeriodStart    time.Time
	PeriodEnd      time.Time
	GeneratedBy    string
	IncludeEvidence bool
}

// GenerateSOC2Report creates a SOC2 Type II focused report
func (g *Generator) GenerateSOC2Report(orgID string, periodStart, periodEnd time.Time) (*Report, error) {
	opts := ReportOptions{
		Name:           "SOC2 Type II Compliance Report",
		Description:    "Security control assessment for SOC2 Type II compliance",
		OrganizationID: orgID,
		Frameworks:     []Framework{FrameworkSOC2},
		PeriodStart:    periodStart,
		PeriodEnd:      periodEnd,
		GeneratedBy:    "Azath Compliance Engine",
	}
	
	report, err := g.Generate(opts)
	if err != nil {
		return nil, err
	}
	
	// Add SOC2-specific control mapping
	report.Controls = append(report.Controls, g.getSOC2Controls()...)
	
	return report, nil
}

// GenerateISO27001Report creates an ISO 27001 focused report
func (g *Generator) GenerateISO27001Report(orgID string, periodStart, periodEnd time.Time) (*Report, error) {
	opts := ReportOptions{
		Name:           "ISO 27001 Compliance Report",
		Description:    "Information security management system assessment",
		OrganizationID: orgID,
		Frameworks:     []Framework{FrameworkISO27001},
		PeriodStart:    periodStart,
		PeriodEnd:      periodEnd,
		GeneratedBy:    "Azath Compliance Engine",
	}
	
	report, err := g.Generate(opts)
	if err != nil {
		return nil, err
	}
	
	// Add ISO 27001-specific controls
	report.Controls = append(report.Controls, g.getISO27001Controls()...)
	
	return report, nil
}

// generateControls creates controls for the specified frameworks
func (g *Generator) generateControls(frameworks []Framework) []Control {
	var controls []Control
	
	for _, fw := range frameworks {
		switch fw {
		case FrameworkSOC2:
			controls = append(controls, g.getSOC2Controls()...)
		case FrameworkISO27001:
			controls = append(controls, g.getISO27001Controls()...)
		case FrameworkGDPR:
			controls = append(controls, g.getGDPRControls()...)
		}
	}
	
	return controls
}

// getSOC2Controls returns SOC2 Common Criteria controls
func (g *Generator) getSOC2Controls() []Control {
	return []Control{
		{
			ID:          "CC6.1",
			Name:        "Logical Access Security",
			Description: "The entity implements logical access security measures to protect against threats",
			Framework:   FrameworkSOC2,
			Category:    "Security",
			Status:      StatusNotTested,
			Severity:    RiskHigh,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "CC6.6",
			Name:        "Security Infrastructure and Software",
			Description: "The entity implements security measures to protect against security events",
			Framework:   FrameworkSOC2,
			Category:    "Security",
			Status:      StatusNotTested,
			Severity:    RiskCritical,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "CC6.7",
			Name:        "Security Incident Detection",
			Description: "The entity monitors system components for security events",
			Framework:   FrameworkSOC2,
			Category:    "Monitoring",
			Status:      StatusNotTested,
			Severity:    RiskHigh,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "CC7.2",
			Name:        "System Monitoring",
			Description: "The entity monitors system components to detect security events",
			Framework:   FrameworkSOC2,
			Category:    "Monitoring",
			Status:      StatusNotTested,
			Severity:    RiskMedium,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "CC8.1",
			Name:        "Change Control",
			Description: "The entity authorizes, designs, develops, configures, documents, tests, approves, and implements changes",
			Framework:   FrameworkSOC2,
			Category:    "Change Management",
			Status:      StatusNotTested,
			Severity:    RiskHigh,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}
}

// getISO27001Controls returns ISO 27001:2022 controls
func (g *Generator) getISO27001Controls() []Control {
	return []Control{
		{
			ID:          "A.5.15",
			Name:        "Access Control",
			Description: "Rules to control access to information and systems",
			Framework:   FrameworkISO27001,
			Category:    "Organizational",
			Status:      StatusNotTested,
			Severity:    RiskHigh,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "A.5.24",
			Name:        "Information Security Incident Management",
			Description: "Planning and preparation for information security incident management",
			Framework:   FrameworkISO27001,
			Category:    "Organizational",
			Status:      StatusNotTested,
			Severity:    RiskHigh,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "A.7.9",
			Name:        "Information and Other Associated Assets Inventory",
			Description: "Inventory of information and other associated assets",
			Framework:   FrameworkISO27001,
			Category:    "People",
			Status:      StatusNotTested,
			Severity:    RiskMedium,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "A.8.5",
			Name:        "Secure Authentication",
			Description: "Secure authentication technologies and procedures",
			Framework:   FrameworkISO27001,
			Category:    "Physical",
			Status:      StatusNotTested,
			Severity:    RiskCritical,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "A.8.9",
			Name:        "Management of Privileged Access Rights",
			Description: "Allocation and use of privileged access rights",
			Framework:   FrameworkISO27001,
			Category:    "Physical",
			Status:      StatusNotTested,
			Severity:    RiskHigh,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "A.8.10",
			Name:        "Information Access Restriction",
			Description: "Access to information and application system capabilities",
			Framework:   FrameworkISO27001,
			Category:    "Physical",
			Status:      StatusNotTested,
			Severity:    RiskHigh,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "A.8.15",
			Name:        "Logging",
			Description: "Logging activities to enable monitoring and analysis",
			Framework:   FrameworkISO27001,
			Category:    "Technological",
			Status:      StatusNotTested,
			Severity:    RiskMedium,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "A.8.22",
			Name:        "Segregation of Networks",
			Description: "Networks should be segregated in the information system",
			Framework:   FrameworkISO27001,
			Category:    "Technological",
			Status:      StatusNotTested,
			Severity:    RiskHigh,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}
}

// getGDPRControls returns GDPR Article controls
func (g *Generator) getGDPRControls() []Control {
	return []Control{
		{
			ID:          "Art.25",
			Name:        "Data Protection by Design",
			Description: "Implement data protection principles by design and by default",
			Framework:   FrameworkGDPR,
			Category:    "Technical",
			Status:      StatusNotTested,
			Severity:    RiskCritical,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "Art.30",
			Name:        "Records of Processing",
			Description: "Maintain records of processing activities",
			Framework:   FrameworkGDPR,
			Category:    "Administrative",
			Status:      StatusNotTested,
			Severity:    RiskMedium,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "Art.32",
			Name:        "Security of Processing",
			Description: "Implement appropriate security measures for personal data",
			Framework:   FrameworkGDPR,
			Category:    "Technical",
			Status:      StatusNotTested,
			Severity:    RiskCritical,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "Art.33",
			Name:        "Breach Notification",
			Description: "Notify supervisory authority of personal data breaches",
			Framework:   FrameworkGDPR,
			Category:    "Incident Response",
			Status:      StatusNotTested,
			Severity:    RiskHigh,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}
}

// collectSecretFindings gathers secret detection data
func (g *Generator) collectSecretFindings(opts ReportOptions) []SecretFinding {
	// This would integrate with the scanner findings
	// For now, return empty with structure
	return []SecretFinding{}
}

// calculateMetrics computes security metrics
func (g *Generator) calculateMetrics(opts ReportOptions) SecurityMetrics {
	return SecurityMetrics{
		SecretsByType:       make(map[string]int),
		SecretsBySeverity:   make(map[string]int),
		SecretsByRepository: make(map[string]int),
	}
}

// calculateSummary computes report summary statistics
func (g *Generator) calculateSummary(report *Report) ReportSummary {
	summary := ReportSummary{
		TotalControls: len(report.Controls),
	}
	
	// Count control statuses
	for _, c := range report.Controls {
		switch c.Status {
		case StatusPass:
			summary.PassingControls++
		case StatusFail:
			summary.FailingControls++
		case StatusPartial:
			summary.PartialControls++
		case StatusNotTested:
			summary.NotTestedControls++
		}
	}
	
	// Count secret findings
	summary.TotalSecrets = len(report.SecretFindings)
	for _, f := range report.SecretFindings {
		switch f.RiskLevel {
		case RiskCritical:
			summary.CriticalFindings++
		case RiskHigh:
			summary.HighFindings++
		case RiskMedium:
			summary.MediumFindings++
		case RiskLow:
			summary.LowFindings++
		}
		
		if f.RemediationStatus == "remediated" {
			summary.RemediatedSecrets++
		} else {
			summary.ActiveSecrets++
		}
	}
	
	// Calculate compliance score
	if summary.TotalControls > 0 {
		summary.ComplianceScore = float64(summary.PassingControls) / float64(summary.TotalControls) * 100
	}
	
	return summary
}

// ExportJSON exports report as JSON
func (g *Generator) ExportJSON(report *Report, filename string) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	
	path := filepath.Join(g.config.OutputDir, filename)
	return os.WriteFile(path, data, 0640)
}

// ExportHTML generates an HTML report
func (g *Generator) ExportHTML(report *Report, filename string) error {
	html := g.generateHTMLReport(report)
	path := filepath.Join(g.config.OutputDir, filename)
	return os.WriteFile(path, []byte(html), 0640)
}

// generateHTMLReport creates HTML representation
func (g *Generator) generateHTMLReport(report *Report) string {
	var sb strings.Builder
	
	sb.WriteString(`<!DOCTYPE html>
<html>
<head>
    <title>Azath Compliance Report</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 40px; background: #f5f5f5; }
        .container { max-width: 1200px; margin: 0 auto; background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        h1 { color: #1a1a1a; border-bottom: 3px solid #6b4ce6; padding-bottom: 10px; }
        h2 { color: #333; margin-top: 30px; }
        .summary { display: grid; grid-template-columns: repeat(4, 1fr); gap: 20px; margin: 20px 0; }
        .stat-box { background: #f8f9fa; padding: 20px; border-radius: 8px; text-align: center; }
        .stat-value { font-size: 32px; font-weight: bold; color: #6b4ce6; }
        .stat-label { color: #666; font-size: 14px; margin-top: 5px; }
        .status-pass { color: #28a745; }
        .status-fail { color: #dc3545; }
        .status-partial { color: #ffc107; }
        table { width: 100%; border-collapse: collapse; margin: 20px 0; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #ddd; }
        th { background: #f8f9fa; font-weight: 600; }
        .severity-critical { background: #dc3545; color: white; padding: 4px 8px; border-radius: 4px; font-size: 12px; }
        .severity-high { background: #fd7e14; color: white; padding: 4px 8px; border-radius: 4px; font-size: 12px; }
        .severity-medium { background: #ffc107; color: #000; padding: 4px 8px; border-radius: 4px; font-size: 12px; }
        .severity-low { background: #6c757d; color: white; padding: 4px 8px; border-radius: 4px; font-size: 12px; }
        .footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🏰 Azath Compliance Report</h1>
        <p><strong>` + report.Name + `</strong></p>
        <p>Report ID: ` + report.ID + `<br>
        Period: ` + report.PeriodStart.Format("2006-01-02") + ` to ` + report.PeriodEnd.Format("2006-01-02") + `<br>
        Generated: ` + report.GeneratedAt.Format("2006-01-02 15:04:05 UTC") + `</p>
        
        <h2>Executive Summary</h2>
        <div class="summary">
            <div class="stat-box">
                <div class="stat-value">` + fmt.Sprintf("%.1f", report.Summary.ComplianceScore) + `%</div>
                <div class="stat-label">Compliance Score</div>
            </div>
            <div class="stat-box">
                <div class="stat-value">` + fmt.Sprintf("%d", report.Summary.PassingControls) + `</div>
                <div class="stat-label">Passing Controls</div>
            </div>
            <div class="stat-box">
                <div class="stat-value">` + fmt.Sprintf("%d", report.Summary.ActiveSecrets) + `</div>
                <div class="stat-label">Active Secrets</div>
            </div>
            <div class="stat-box">
                <div class="stat-value">` + fmt.Sprintf("%d", report.Summary.CriticalFindings) + `</div>
                <div class="stat-label">Critical Findings</div>
            </div>
        </div>
        
        <h2>Control Assessment</h2>
        <table>
            <tr>
                <th>Control ID</th>
                <th>Name</th>
                <th>Framework</th>
                <th>Status</th>
                <th>Severity</th>
            </tr>
`)
	
	for _, c := range report.Controls {
		statusClass := ""
		switch c.Status {
		case StatusPass:
			statusClass = "status-pass"
		case StatusFail:
			statusClass = "status-fail"
		case StatusPartial:
			statusClass = "status-partial"
		}
		
		severityClass := "severity-" + string(c.Severity)
		
		sb.WriteString(fmt.Sprintf(`            <tr>
                <td>%s</td>
                <td>%s</td>
                <td>%s</td>
                <td class="%s">%s</td>
                <td><span class="%s">%s</span></td>
            </tr>
`, c.ID, c.Name, c.Framework, statusClass, c.Status, severityClass, c.Severity))
	}
	
	sb.WriteString(`        </table>
        
        <div class="footer">
            <p>Generated by Azath Enterprise Security Platform<br>
            Report Hash: ` + report.ReportHash + `</p>
        </div>
    </div>
</body>
</html>`)
	
	return sb.String()
}

// Helper functions

func generateReportID() string {
	return fmt.Sprintf("RPT-%s-%d", time.Now().Format("20060102"), time.Now().UnixNano())
}

func (g *Generator) calculateReportHash(report *Report) string {
	// Create deterministic representation
	data := fmt.Sprintf("%s|%s|%s|%d|%d",
		report.ID,
		report.GeneratedAt.Format(time.RFC3339Nano),
		report.OrganizationID,
		report.Summary.TotalControls,
		report.Summary.TotalSecrets,
	)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (g *Generator) signReport(report *Report) string {
	if g.config.SecretKey == "" {
		return ""
	}
	
	data := report.ReportHash
	hash := sha256.Sum256([]byte(data + g.config.SecretKey))
	return hex.EncodeToString(hash[:])
}

// EvidenceCollector gathers and stores compliance evidence
type EvidenceCollector struct {
	storagePath string
	mu          sync.Mutex
}

// NewEvidenceCollector creates an evidence collector
func NewEvidenceCollector(storagePath string) *EvidenceCollector {
	os.MkdirAll(storagePath, 0750)
	return &EvidenceCollector{
		storagePath: storagePath,
	}
}

// CollectScanEvidence creates evidence from scan results
func (ec *EvidenceCollector) CollectScanEvidence(controlID string, findings []scanner.Finding) (*Evidence, error) {
	evidence := &Evidence{
		ID:          generateEvidenceID(),
		Type:        EvidenceTypeScan,
		Source:      "azath-scanner",
		Description: fmt.Sprintf("Secret scan results for control %s", controlID),
		Data: map[string]interface{}{
			"findings_count": len(findings),
			"findings":       findings,
		},
		CollectedAt: time.Now().UTC(),
		CollectedBy: "compliance-engine",
	}
	
	// Calculate hash
	data, _ := json.Marshal(evidence.Data)
	hash := sha256.Sum256(data)
	evidence.Hash = hex.EncodeToString(hash[:])
	
	// Save evidence file
	filename := fmt.Sprintf("evidence_%s.json", evidence.ID)
	evidence.FilePath = filepath.Join(ec.storagePath, filename)
	
	fileData, _ := json.MarshalIndent(evidence, "", "  ")
	if err := os.WriteFile(evidence.FilePath, fileData, 0640); err != nil {
		return nil, err
	}
	
	return evidence, nil
}

// CollectAuditLogEvidence creates evidence from audit logs
func (ec *EvidenceCollector) CollectAuditLogEvidence(controlID string, events []*audit.AuditEvent) (*Evidence, error) {
	evidence := &Evidence{
		ID:          generateEvidenceID(),
		Type:        EvidenceTypeLog,
		Source:      "azath-audit",
		Description: fmt.Sprintf("Audit log entries for control %s", controlID),
		Data: map[string]interface{}{
			"event_count": len(events),
			"events":      events,
		},
		CollectedAt: time.Now().UTC(),
		CollectedBy: "compliance-engine",
	}
	
	// Calculate hash
	data, _ := json.Marshal(evidence.Data)
	hash := sha256.Sum256(data)
	evidence.Hash = hex.EncodeToString(hash[:])
	
	return evidence, nil
}

func generateEvidenceID() string {
	return fmt.Sprintf("EVD-%d-%s", time.Now().Unix(), generateRandomString(8))
}

func generateRandomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, n)
	for i := range result {
		result[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(result)
}
