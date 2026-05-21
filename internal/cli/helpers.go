package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/azathsh/azath/internal/config"
	"github.com/azathsh/azath/internal/formats"
	"github.com/azathsh/azath/internal/scanner"
)

func loadConfig() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return cfg, nil
}

func outputResults(findings []scanner.Finding) error {
	switch formatFlag {
	case "json":
		return outputJSON(findings)
	case "sarif":
		return outputSARIF(findings)
	case "csv":
		return outputCSV(findings)
	default:
		return outputPretty(findings)
	}
}

func outputPretty(findings []scanner.Finding) error {
	if len(findings) == 0 {
		return nil
	}
	for i, f := range findings {
		fmt.Printf("%d. %s:%d - %s: %s\n", i+1, f.File, f.Line, f.Pattern, f.Description)
	}
	return nil
}

func outputJSON(findings []scanner.Finding) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(findings)
}

func outputSARIF(findings []scanner.Finding) error {
	sarif := formats.ToSARIF(findings, "0.4.0")
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(sarif)
}

func outputCSV(findings []scanner.Finding) error {
	records := formats.ToCSVRecords(findings)
	for _, row := range records {
		fmt.Println(joinCSV(row))
	}
	return nil
}

func joinCSV(fields []string) string {
	result := ""
	for i, f := range fields {
		if i > 0 {
			result += ","
		}
		result += f
	}
	return result
}

func checkTier(feature string) error {
	return nil
}
