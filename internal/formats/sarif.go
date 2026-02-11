// Package formats provides output formatters for Azath scan results.
// Includes SARIF for GitHub/CodeQL integration, JSON, and CSV formats.
package formats

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/azathsh/azath/internal/scanner"
)

// SARIFVersion is the SARIF specification version
const SARIFVersion = "2.1.0"

// SARIFSchema is the SARIF schema URL
const SARIFSchema = "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/master/Schemata/sarif-schema-2.1.0.json"

// SARIF represents the root SARIF document
type SARIF struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []SARIFRun `json:"runs"`
}

// SARIFRun represents a single run of a tool
type SARIFRun struct {
	Tool        SARIFTool         `json:"tool"`
	Results     []SARIFResult     `json:"results"`
	Invocations []SARIFInvocation `json:"invocations,omitempty"`
}

// SARIFTool describes the analysis tool
type SARIFTool struct {
	Driver SARIFDriver `json:"driver"`
}

// SARIFDriver contains tool metadata
type SARIFDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version"`
	InformationURI string      `json:"informationUri"`
	Rules          []SARIFRule `json:"rules"`
}

// SARIFRule describes a detection rule
type SARIFRule struct {
	ID                   string              `json:"id"`
	Name                 string              `json:"name"`
	ShortDescription     SARIFMessage        `json:"shortDescription"`
	FullDescription      SARIFMessage        `json:"fullDescription,omitempty"`
	DefaultConfiguration SARIFConfiguration  `json:"defaultConfiguration,omitempty"`
	Properties           SARIFRuleProperties `json:"properties,omitempty"`
}

// SARIFConfiguration contains rule configuration
type SARIFConfiguration struct {
	Level string `json:"level"`
}

// SARIFRuleProperties contains additional rule metadata
type SARIFRuleProperties struct {
	Category   string   `json:"category,omitempty"`
	Precision  string   `json:"precision,omitempty"`
	Tags       []string `json:"tags,omitempty"`
	SecretType string   `json:"secretType,omitempty"`
}

// SARIFResult represents a single finding
type SARIFResult struct {
	RuleID              string                   `json:"ruleId"`
	RuleIndex           int                      `json:"ruleIndex"`
	Level               string                   `json:"level"`
	Message             SARIFMessage             `json:"message"`
	Locations           []SARIFLocation          `json:"locations"`
	PartialFingerprints SARIFPartialFingerprints `json:"partialFingerprints,omitempty"`
}

// SARIFMessage contains message text
type SARIFMessage struct {
	Text string `json:"text"`
}

// SARIFLocation describes where the finding occurred
type SARIFLocation struct {
	PhysicalLocation SARIFPhysicalLocation `json:"physicalLocation"`
}

// SARIFPhysicalLocation contains file location details
type SARIFPhysicalLocation struct {
	ArtifactLocation SARIFArtifactLocation `json:"artifactLocation"`
	Region           SARIFRegion           `json:"region"`
}

// SARIFArtifactLocation identifies the file
type SARIFArtifactLocation struct {
	URI string `json:"uri"`
}

// SARIFRegion describes the location within a file
type SARIFRegion struct {
	StartLine   int           `json:"startLine"`
	StartColumn int           `json:"startColumn,omitempty"`
	EndLine     int           `json:"endLine,omitempty"`
	EndColumn   int           `json:"endColumn,omitempty"`
	Snippet     *SARIFSnippet `json:"snippet,omitempty"`
}

// SARIFSnippet contains the matched text
type SARIFSnippet struct {
	Text string `json:"text"`
}

// SARIFPartialFingerprints contains unique identifiers
type SARIFPartialFingerprints struct {
	SecretHash string `json:"secretHash,omitempty"`
}

// SARIFInvocation describes the scan invocation
type SARIFInvocation struct {
	ExecutionSuccessful bool      `json:"executionSuccessful"`
	StartTimeUtc        time.Time `json:"startTimeUtc,omitempty"`
	EndTimeUtc          time.Time `json:"endTimeUtc,omitempty"`
}

// ToSARIF converts findings to SARIF format
func ToSARIF(findings []scanner.Finding, toolVersion string) *SARIF {
	sarif := &SARIF{
		Schema:  SARIFSchema,
		Version: SARIFVersion,
		Runs:    []SARIFRun{},
	}

	if len(findings) == 0 {
		// Empty run with no results
		sarif.Runs = append(sarif.Runs, SARIFRun{
			Tool:    createTool(toolVersion),
			Results: []SARIFResult{},
		})
		return sarif
	}

	// Build rules from unique patterns
	rules := []SARIFRule{}
	ruleIndex := make(map[string]int)
	for _, f := range findings {
		if _, exists := ruleIndex[f.Pattern]; !exists {
			ruleIndex[f.Pattern] = len(rules)
			rules = append(rules, createRule(f))
		}
	}

	// Build results
	results := []SARIFResult{}
	for _, f := range findings {
		results = append(results, createResult(f, ruleIndex[f.Pattern]))
	}

	run := SARIFRun{
		Tool: SARIFTool{
			Driver: SARIFDriver{
				Name:           "Azath",
				Version:        toolVersion,
				InformationURI: "https://azath.sh",
				Rules:          rules,
			},
		},
		Results: results,
		Invocations: []SARIFInvocation{
			{
				ExecutionSuccessful: true,
				EndTimeUtc:          time.Now().UTC(),
			},
		},
	}

	sarif.Runs = append(sarif.Runs, run)
	return sarif
}

// WriteSARIF writes SARIF output to a writer
func WriteSARIF(w io.Writer, findings []scanner.Finding, toolVersion string) error {
	sarif := ToSARIF(findings, toolVersion)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(sarif)
}

// WriteSARIFFile writes SARIF output to a file
func WriteSARIFFile(filename string, findings []scanner.Finding, toolVersion string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	return WriteSARIF(file, findings, toolVersion)
}

func createTool(version string) SARIFTool {
	return SARIFTool{
		Driver: SARIFDriver{
			Name:           "Azath",
			Version:        version,
			InformationURI: "https://azath.sh",
			Rules:          []SARIFRule{},
		},
	}
}

func createRule(finding scanner.Finding) SARIFRule {
	severity := scanner.GetSeverityLevel(finding.Pattern)
	level := severityToSARIFLevel(severity)
	category := getCategoryFromPattern(finding.Pattern)

	return SARIFRule{
		ID:   sanitizeRuleID(finding.Pattern),
		Name: finding.Pattern,
		ShortDescription: SARIFMessage{
			Text: finding.Description,
		},
		FullDescription: SARIFMessage{
			Text: fmt.Sprintf("Detects %s in source code", finding.Pattern),
		},
		DefaultConfiguration: SARIFConfiguration{
			Level: level,
		},
		Properties: SARIFRuleProperties{
			Category:   category,
			Precision:  "high",
			Tags:       []string{"security", "secrets", category},
			SecretType: finding.Pattern,
		},
	}
}

func createResult(finding scanner.Finding, ruleIndex int) SARIFResult {
	severity := scanner.GetSeverityLevel(finding.Pattern)
	level := severityToSARIFLevel(severity)

	result := SARIFResult{
		RuleID:    sanitizeRuleID(finding.Pattern),
		RuleIndex: ruleIndex,
		Level:     level,
		Message: SARIFMessage{
			Text: fmt.Sprintf("%s: %s", finding.Pattern, finding.Match),
		},
		Locations: []SARIFLocation{
			{
				PhysicalLocation: SARIFPhysicalLocation{
					ArtifactLocation: SARIFArtifactLocation{
						URI: finding.File,
					},
					Region: SARIFRegion{
						StartLine: finding.Line,
						Snippet: &SARIFSnippet{
							Text: finding.Match,
						},
					},
				},
			},
		},
		PartialFingerprints: SARIFPartialFingerprints{
			SecretHash: hashSecret(finding.Match),
		},
	}

	return result
}

func severityToSARIFLevel(severity string) string {
	switch severity {
	case "critical":
		return "error"
	case "high":
		return "error"
	case "medium":
		return "warning"
	case "low":
		return "note"
	default:
		return "warning"
	}
}

func sanitizeRuleID(pattern string) string {
	// SARIF rule IDs should be alphanumeric with dashes/underscores
	id := strings.ToLower(pattern)
	id = strings.ReplaceAll(id, " ", "-")
	id = strings.ReplaceAll(id, "/", "-")
	id = strings.ReplaceAll(id, "(", "")
	id = strings.ReplaceAll(id, ")", "")
	id = strings.ReplaceAll(id, ".", "-")
	return "azath-" + id
}

func getCategoryFromPattern(pattern string) string {
	switch {
	case strings.Contains(pattern, "Password") || strings.Contains(pattern, "Secret") || strings.Contains(pattern, "Credential"):
		return "credentials"
	case strings.Contains(pattern, "API") || strings.Contains(pattern, "Token"):
		return "api-keys"
	case strings.Contains(pattern, "Key") || strings.Contains(pattern, "Private"):
		return "cryptographic-keys"
	case strings.Contains(pattern, "Connection") || strings.Contains(pattern, "Database"):
		return "database-credentials"
	case strings.Contains(pattern, "Config") || strings.Contains(pattern, "Env"):
		return "configuration"
	case strings.Contains(pattern, "File"):
		return "sensitive-files"
	case strings.Contains(pattern, "Entropy"):
		return "high-entropy"
	default:
		return "secrets"
	}
}

func hashSecret(match string) string {
	// Simple hash for fingerprinting (in production, use proper hashing)
	if len(match) < 8 {
		return match
	}
	return match[:4] + "..." + match[len(match)-4:]
}

// JSONOutput represents a simplified JSON output format
type JSONOutput struct {
	Version  string        `json:"version"`
	ScanTime time.Time     `json:"scan_time"`
	Findings []JSONFinding `json:"findings"`
	Summary  JSONSummary   `json:"summary"`
}

// JSONFinding is a simplified finding for JSON output
type JSONFinding struct {
	File        string `json:"file"`
	Line        int    `json:"line"`
	Type        string `json:"type"`
	Match       string `json:"match"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Category    string `json:"category"`
}

// JSONSummary provides scan statistics
type JSONSummary struct {
	TotalFiles      int            `json:"total_files"`
	FilesWithIssues int            `json:"files_with_issues"`
	TotalIssues     int            `json:"total_issues"`
	BySeverity      map[string]int `json:"by_severity"`
	ByCategory      map[string]int `json:"by_category"`
}

// ToJSON converts findings to JSON format
func ToJSON(findings []scanner.Finding, totalFiles int, version string) *JSONOutput {
	jsonFindings := make([]JSONFinding, len(findings))
	bySeverity := make(map[string]int)
	byCategory := make(map[string]int)
	filesWithIssues := make(map[string]bool)

	for i, f := range findings {
		severity := scanner.GetSeverityLevel(f.Pattern)
		category := getCategoryFromPattern(f.Pattern)

		jsonFindings[i] = JSONFinding{
			File:        f.File,
			Line:        f.Line,
			Type:        f.Pattern,
			Match:       f.Match,
			Description: f.Description,
			Severity:    severity,
			Category:    category,
		}

		bySeverity[severity]++
		byCategory[category]++
		filesWithIssues[f.File] = true
	}

	return &JSONOutput{
		Version:  version,
		ScanTime: time.Now().UTC(),
		Findings: jsonFindings,
		Summary: JSONSummary{
			TotalFiles:      totalFiles,
			FilesWithIssues: len(filesWithIssues),
			TotalIssues:     len(findings),
			BySeverity:      bySeverity,
			ByCategory:      byCategory,
		},
	}
}

// WriteJSON writes JSON output to a writer
func WriteJSON(w io.Writer, findings []scanner.Finding, totalFiles int, version string) error {
	output := ToJSON(findings, totalFiles, version)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}

// WriteJSONFile writes JSON output to a file
func WriteJSONFile(filename string, findings []scanner.Finding, totalFiles int, version string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	return WriteJSON(file, findings, totalFiles, version)
}

// CSVRecord represents a row in CSV output
type CSVRecord struct {
	File        string
	Line        int
	Type        string
	Match       string
	Description string
	Severity    string
	Category    string
}

// ToCSVRecords converts findings to CSV records
func ToCSVRecords(findings []scanner.Finding) [][]string {
	records := [][]string{
		{"File", "Line", "Type", "Match", "Description", "Severity", "Category"},
	}

	for _, f := range findings {
		severity := scanner.GetSeverityLevel(f.Pattern)
		category := getCategoryFromPattern(f.Pattern)

		records = append(records, []string{
			f.File,
			fmt.Sprintf("%d", f.Line),
			f.Pattern,
			f.Match,
			f.Description,
			severity,
			category,
		})
	}

	return records
}

// WriteCSV writes CSV output to a writer
func WriteCSV(w io.Writer, findings []scanner.Finding) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	records := ToCSVRecords(findings)
	return writer.WriteAll(records)
}

// WriteCSVFile writes CSV output to a file
func WriteCSVFile(filename string, findings []scanner.Finding) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	return WriteCSV(file, findings)
}

// Format represents the output format type
type Format string

const (
	FormatDefault Format = "default"
	FormatJSON    Format = "json"
	FormatSARIF   Format = "sarif"
	FormatCSV     Format = "csv"
)

// FormatFromString parses a format string
func FormatFromString(s string) Format {
	switch strings.ToLower(s) {
	case "json":
		return FormatJSON
	case "sarif":
		return FormatSARIF
	case "csv":
		return FormatCSV
	default:
		return FormatDefault
	}
}

// WriteOutput writes findings in the specified format
func WriteOutput(w io.Writer, format Format, findings []scanner.Finding, totalFiles int, version string) error {
	switch format {
	case FormatJSON:
		return WriteJSON(w, findings, totalFiles, version)
	case FormatSARIF:
		return WriteSARIF(w, findings, version)
	case FormatCSV:
		return WriteCSV(w, findings)
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
}

// WriteOutputFile writes findings to a file in the specified format
func WriteOutputFile(filename string, format Format, findings []scanner.Finding, totalFiles int, version string) error {
	// Auto-detect format from extension if not specified
	if format == FormatDefault && filename != "" {
		ext := strings.ToLower(filepath.Ext(filename))
		switch ext {
		case ".json":
			format = FormatJSON
		case ".sarif":
			format = FormatSARIF
		case ".csv":
			format = FormatCSV
		}
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return WriteOutput(file, format, findings, totalFiles, version)
}
