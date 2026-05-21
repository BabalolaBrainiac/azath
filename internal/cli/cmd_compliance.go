package cli

import (
	"fmt"
	"time"

	"github.com/azathsh/azath/internal/compliance"
	"github.com/spf13/cobra"
)

func newComplianceCmd() *cobra.Command {
	var framework string
	var outputDir string
	var period int

	cmd := &cobra.Command{
		Use:   "compliance",
		Short: "Generate compliance reports",
		Long:  "Generates SOC2, ISO 27001, GDPR, PCI-DSS, HIPAA, or NIST CSF compliance reports.",
		RunE: func(cmd *cobra.Command, args []string) error {
			gen := compliance.NewGenerator(&compliance.GeneratorConfig{
				OutputDir:       outputDir,
				DefaultPeriod:   time.Duration(period) * 24 * time.Hour,
				IncludeRawData:  true,
			})

			var fw compliance.Framework
			switch framework {
			case "soc2":
				fw = compliance.FrameworkSOC2
			case "iso27001":
				fw = compliance.FrameworkISO27001
			case "gdpr":
				fw = compliance.FrameworkGDPR
			case "pcidss":
				fw = compliance.FrameworkPCIDSS
			case "hipaa":
				fw = compliance.FrameworkHIPAA
			case "nist":
				fw = compliance.FrameworkNISTCSF
			default:
				return fmt.Errorf("unknown framework: %s (valid: soc2, iso27001, gdpr, pcidss, hipaa, nist)", framework)
			}

			report, err := gen.Generate(compliance.ReportOptions{
				Name:        fmt.Sprintf("%s Compliance Report", fw),
				Frameworks:  []compliance.Framework{fw},
				PeriodStart: time.Now().Add(-time.Duration(period) * 24 * time.Hour),
				PeriodEnd:   time.Now(),
			})
			if err != nil {
				return fmt.Errorf("failed to generate report: %w", err)
			}

			jsonPath := fmt.Sprintf("%s/%s_report_%s.json", outputDir, framework, time.Now().Format("20060102"))
			if err := gen.ExportJSON(report, jsonPath); err != nil {
				return fmt.Errorf("failed to export JSON: %w", err)
			}

			htmlPath := fmt.Sprintf("%s/%s_report_%s.html", outputDir, framework, time.Now().Format("20060102"))
			if err := gen.ExportHTML(report, htmlPath); err != nil {
				return fmt.Errorf("failed to export HTML: %w", err)
			}

			fmt.Printf("Generated %s compliance report:\n", framework)
			fmt.Printf("  JSON: %s\n", jsonPath)
			fmt.Printf("  HTML: %s\n", htmlPath)
			return nil
		},
	}

	cmd.Flags().StringVar(&framework, "framework", "soc2", "Compliance framework (soc2, iso27001, gdpr, pcidss, hipaa, nist)")
	cmd.Flags().StringVar(&outputDir, "output", ".", "Output directory for reports")
	cmd.Flags().IntVar(&period, "period", 90, "Reporting period in days")
	return cmd
}
