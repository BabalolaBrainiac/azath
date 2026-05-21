// Package output provides enhanced help formatting for Azath CLI.
//
// The help system provides:
//   - Categorized command listings
//   - Rich examples with syntax highlighting
//   - Related command suggestions
//   - Tier indicators for Pro/Enterprise features
//   - Search functionality
package output

import (
	"fmt"
	"strings"

	"github.com/azathsh/azath/internal/theme"
	"github.com/azathsh/azath/internal/tier"
)

// HelpFormatter formats help output with beautiful styling
type HelpFormatter struct {
	Theme   *theme.DesignSystem
	Printer *Printer
	Width   int
}

// NewHelpFormatter creates a new help formatter
func NewHelpFormatter() *HelpFormatter {
	t := theme.Default()
	return &HelpFormatter{
		Theme:   t,
		Printer: NewPrinterWithTheme(t),
		Width:   80,
	}
}

// Banner represents a welcome banner
type Banner struct {
	Theme *theme.DesignSystem
}

// NewBannerWithTheme creates a new banner with the given theme
func NewBannerWithTheme(t *theme.DesignSystem) *Banner {
	return &Banner{Theme: t}
}

// Welcome returns the welcome banner text
func (b *Banner) Welcome(version string) string {
	var sb strings.Builder
	t := b.Theme
	sb.WriteString("\n")
	sb.WriteString(t.PrimaryBold("Azath"))
	sb.WriteString(t.Dim(" v" + version))
	sb.WriteString("\n\n")
	return sb.String()
}

// CommandInfo holds information about a command
type CommandInfo struct {
	Name        string
	Short       string
	Long        string
	Usage       string
	Examples    []Example
	Flags       []FlagInfo
	Category    string
	Tier        tier.Tier
	Related     []string
	Aliases     []string
}

// Example represents a command example
type Example struct {
	Command     string
	Description string
	Tier        tier.Tier
}

// FlagInfo represents a command flag
type FlagInfo struct {
	Name        string
	Shorthand   string
	Description string
	Default     string
	Required    bool
}

// Category represents a command category
type Category struct {
	Name        string
	Description string
	Commands    []CommandInfo
}

// ═══════════════════════════════════════════════════════════════
// Main Help Display
// ═══════════════════════════════════════════════════════════════

// PrintMainHelp prints the main help page
func (h *HelpFormatter) PrintMainHelp(version string, categories []Category) {
	t := h.Theme
	
	// Welcome banner
	banner := NewBannerWithTheme(t)
	fmt.Print(banner.Welcome(version))
	
	// Description
	fmt.Println()
	fmt.Println("  " + t.Muted("Azath protects your secrets from leaking into git."))
	fmt.Println("  " + t.Muted("Scan for API keys, tokens, and credentials before they escape."))
	fmt.Println()
	
	// Categories
	for _, cat := range categories {
		h.printCategory(cat)
	}
	
	// Quick help footer
	h.printQuickHelp()
}

// PrintCommandHelp prints detailed help for a specific command
func (h *HelpFormatter) PrintCommandHelp(cmd CommandInfo) {
	t := h.Theme
	
	// Command header
	fmt.Println()
	fmt.Printf("  %s %s\n", t.Primary(t.Icons.Gear), t.PrimaryBold(cmd.Name))
	fmt.Println()
	
	// Description
	if cmd.Long != "" {
		fmt.Println("  " + cmd.Long)
	} else if cmd.Short != "" {
		fmt.Println("  " + cmd.Short)
	}
	fmt.Println()
	
	// Usage
	if cmd.Usage != "" {
		fmt.Println(t.Bold("  USAGE"))
		fmt.Printf("    %s\n", t.Muted(cmd.Usage))
		fmt.Println()
	}
	
	// Tier indicator (if not core)
	if cmd.Tier > tier.CoreTier {
		h.printTierBadge(cmd.Tier)
	}
	
	// Aliases
	if len(cmd.Aliases) > 0 {
		fmt.Println(t.Bold("  ALIASES"))
		fmt.Printf("    %s\n", strings.Join(cmd.Aliases, ", "))
		fmt.Println()
	}
	
	// Flags
	if len(cmd.Flags) > 0 {
		h.printFlags(cmd.Flags)
	}
	
	// Examples
	if len(cmd.Examples) > 0 {
		h.printExamples(cmd.Examples)
	}
	
	// Related commands
	if len(cmd.Related) > 0 {
		h.printRelated(cmd.Related)
	}
}

// ═══════════════════════════════════════════════════════════════
// Section Printers
// ═══════════════════════════════════════════════════════════════

func (h *HelpFormatter) printCategory(cat Category) {
	t := h.Theme
	
	fmt.Println()
	fmt.Printf("  %s %s\n", t.Primary(t.Icons.Folder), t.PrimaryBold(cat.Name))
	if cat.Description != "" {
		fmt.Printf("  %s\n", t.Muted(cat.Description))
	}
	fmt.Println()
	
	for _, cmd := range cat.Commands {
		tierIndicator := ""
		if cmd.Tier == tier.ProTier {
			tierIndicator = t.Warning(" [PRO]")
		} else if cmd.Tier == tier.EnterpriseTier {
			tierIndicator = t.Primary(" [ENT]")
		}
		
		fmt.Printf("    %s %-15s %s%s\n",
			t.Dim("•"),
			t.Bold(cmd.Name),
			cmd.Short,
			tierIndicator)
	}
}

func (h *HelpFormatter) printFlags(flags []FlagInfo) {
	t := h.Theme
	
	fmt.Println(t.Bold("  FLAGS"))
	
	// Find max flag name length for alignment
	maxLen := 0
	for _, f := range flags {
		nameLen := len(f.Name)
		if f.Shorthand != "" {
			nameLen += 4 // "-x, "
		}
		if nameLen > maxLen {
			maxLen = nameLen
		}
	}
	
	for _, f := range flags {
		var flagDisplay string
		if f.Shorthand != "" {
			flagDisplay = fmt.Sprintf("-%s, --%s", f.Shorthand, f.Name)
		} else {
			flagDisplay = fmt.Sprintf("    --%s", f.Name)
		}
		
		required := ""
		if f.Required {
			required = t.Error(" (required)")
		}
		
		fmt.Printf("    %s %s%s\n",
			theme.PadRight(flagDisplay, maxLen+2),
			f.Description,
			required)
		
		if f.Default != "" {
			fmt.Printf("    %sDefault: %s%s\n",
				strings.Repeat(" ", maxLen+2),
				t.Dim(""),
				f.Default)
		}
	}
	fmt.Println()
}

func (h *HelpFormatter) printExamples(examples []Example) {
	t := h.Theme
	
	fmt.Println(t.Bold("  EXAMPLES"))
	fmt.Println()
	
	for i, ex := range examples {
		// Tier badge for example
		if ex.Tier > tier.CoreTier {
			tierBadge := ""
			if ex.Tier == tier.ProTier {
				tierBadge = t.Warning(" [PRO]")
			} else {
				tierBadge = t.Primary(" [ENT]")
			}
			fmt.Printf("    %s%s\n", ex.Description, tierBadge)
		} else {
			fmt.Printf("    %s\n", ex.Description)
		}
		
		// Syntax-highlighted command
		h.printHighlightedCommand(ex.Command)
		
		if i < len(examples)-1 {
			fmt.Println()
		}
	}
	fmt.Println()
}

func (h *HelpFormatter) printHighlightedCommand(cmd string) {
	t := h.Theme
	
	// Simple syntax highlighting
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return
	}
	
	result := "    " + t.Primary(parts[0]) // command name
	
	for i := 1; i < len(parts); i++ {
		part := parts[i]
		
		// Highlight flags
		if strings.HasPrefix(part, "--") {
			result += " " + t.Warning(part)
		} else if strings.HasPrefix(part, "-") && len(part) == 2 {
			result += " " + t.Warning(part)
		} else if strings.Contains(part, "=") {
			// flag=value
			eqIdx := strings.Index(part, "=")
			result += " " + t.Warning(part[:eqIdx+1]) + part[eqIdx+1:]
		} else {
			result += " " + part
		}
	}
	
	fmt.Println(result)
}

func (h *HelpFormatter) printRelated(related []string) {
	t := h.Theme
	
	fmt.Println(t.Bold("  SEE ALSO"))
	relatedStr := make([]string, len(related))
	for i, r := range related {
		relatedStr[i] = t.Primary(r)
	}
	fmt.Printf("    %s\n", strings.Join(relatedStr, ", "))
	fmt.Println()
}

func (h *HelpFormatter) printTierBadge(tierLevel tier.Tier) {
	t := h.Theme
	
	var badge string
	switch tierLevel {
	case tier.ProTier:
		badge = fmt.Sprintf("%s PRO FEATURE %s", t.Warning(t.Box.Horizontal), t.Warning(t.Box.Horizontal))
	case tier.EnterpriseTier:
		badge = fmt.Sprintf("%s ENTERPRISE FEATURE %s", t.Primary(t.Box.Horizontal), t.Primary(t.Box.Horizontal))
	default:
		return
	}
	
	fmt.Println("  " + badge)
	fmt.Println()
}

func (h *HelpFormatter) printQuickHelp() {
	t := h.Theme
	
	fmt.Println()
	fmt.Println("  " + t.Muted("Use \"azath help <command>\" for more information about a command."))
	fmt.Println()
	fmt.Printf("  %s %s  %s\n",
		t.Dim("•"),
		t.Primary("https://azath.sh/docs"),
		t.Muted("Documentation"))
	fmt.Printf("  %s %s  %s\n",
		t.Dim("•"),
		t.Primary("https://github.com/azathsh/azath"),
		t.Muted("GitHub"))
	fmt.Println()
}

// ═══════════════════════════════════════════════════════════════
// Search Functionality
// ═══════════════════════════════════════════════════════════════

// SearchResult represents a search result
type SearchResult struct {
	Command     CommandInfo
	Relevance   int
	MatchType   string // "name", "description", "example"
	MatchText   string
}

// SearchCommands searches through commands
func SearchCommands(query string, commands []CommandInfo) []SearchResult {
	query = strings.ToLower(query)
	var results []SearchResult
	
	for _, cmd := range commands {
		relevance := 0
		matchType := ""
		matchText := ""
		
		// Exact name match (highest priority)
		if strings.ToLower(cmd.Name) == query {
			relevance = 100
			matchType = "name"
			matchText = cmd.Name
		} else if strings.Contains(strings.ToLower(cmd.Name), query) {
			// Partial name match
			relevance = 80
			matchType = "name"
			matchText = cmd.Name
		} else if strings.Contains(strings.ToLower(cmd.Short), query) ||
			strings.Contains(strings.ToLower(cmd.Long), query) {
			// Description match
			relevance = 60
			matchType = "description"
			matchText = cmd.Short
		}
		
		// Check examples
		if relevance == 0 {
			for _, ex := range cmd.Examples {
				if strings.Contains(strings.ToLower(ex.Description), query) ||
					strings.Contains(strings.ToLower(ex.Command), query) {
					relevance = 40
					matchType = "example"
					matchText = ex.Description
					break
				}
			}
		}
		
		if relevance > 0 {
			results = append(results, SearchResult{
				Command:   cmd,
				Relevance: relevance,
				MatchType: matchType,
				MatchText: matchText,
			})
		}
	}
	
	// Sort by relevance (simple bubble sort for now)
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].Relevance > results[i].Relevance {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
	
	return results
}

// PrintSearchResults prints search results
func (h *HelpFormatter) PrintSearchResults(query string, results []SearchResult) {
	t := h.Theme
	
	fmt.Println()
	fmt.Printf("  %s Search results for \"%s\":\n", t.Icons.Scan, t.Bold(query))
	fmt.Println()
	
	if len(results) == 0 {
		fmt.Println("  " + t.Muted("No commands found matching your search."))
		fmt.Println()
		fmt.Println("  " + t.Muted("Try:"))
		fmt.Println("    • Using different keywords")
		fmt.Println("    • Checking for typos")
		fmt.Println("    • Running \"azath help\" to see all commands")
		return
	}
	
	for _, result := range results {
		tierIndicator := ""
		if result.Command.Tier == tier.ProTier {
			tierIndicator = t.Warning(" [PRO]")
		} else if result.Command.Tier == tier.EnterpriseTier {
			tierIndicator = t.Primary(" [ENT]")
		}
		
		fmt.Printf("    %s %-15s %s%s\n",
			t.Primary("→"),
			t.Bold(result.Command.Name),
			result.Command.Short,
			tierIndicator)
		
		if result.MatchType != "name" {
			fmt.Printf("      %s\n", t.Muted(result.MatchText))
		}
		
		fmt.Println()
	}
}

// ═══════════════════════════════════════════════════════════════
// Pre-defined Categories
// ═══════════════════════════════════════════════════════════════

// GetDefaultCategories returns the default command categories
func GetDefaultCategories() []Category {
	return []Category{
		{
			Name:        "Core Commands",
			Description: "Essential secret scanning operations",
			Commands: []CommandInfo{
				{
					Name:     "scan",
					Short:    "Scan staged files for secrets",
					Long:     "Scan all staged files before committing to prevent secrets from entering git history.",
					Usage:    "azath scan [--force]",
					Category: "core",
					Tier:     tier.CoreTier,
					Examples: []Example{
						{
							Command:     "azath scan",
							Description: "Scan staged files and block commit if secrets found",
						},
						{
							Command:     "azath scan --force",
							Description: "Scan but allow commit even if secrets found (not recommended)",
						},
					},
					Flags: []FlagInfo{
						{Name: "force", Shorthand: "", Description: "Bypass and allow commit even if secrets found", Default: "false"},
					},
					Related: []string{"scan-all", "init"},
				},
				{
					Name:     "scan-all",
					Short:    "Deep scan entire directory for secrets",
					Long:     "Recursively scan all files in a directory for secrets, including advanced patterns and config files.",
					Usage:    "azath scan-all [directory] [flags]",
					Category: "core",
					Tier:     tier.CoreTier,
					Examples: []Example{
						{
							Command:     "azath scan-all",
							Description: "Scan current directory",
						},
						{
							Command:     "azath scan-all ./src --depth 3",
							Description: "Scan with maximum depth of 3 levels",
						},
						{
							Command:     "azath scan-all . --summary",
							Description: "Show compact summary instead of detailed findings",
						},
					},
					Flags: []FlagInfo{
						{Name: "depth", Shorthand: "d", Description: "Maximum depth to scan (-1 for unlimited)", Default: "-1"},
						{Name: "hidden", Shorthand: "", Description: "Include hidden files and directories", Default: "false"},
						{Name: "all", Shorthand: "a", Description: "Show all findings including low severity", Default: "false"},
						{Name: "ignore", Shorthand: "", Description: "Comma-separated list of files/directories to ignore", Default: ""},
						{Name: "summary", Shorthand: "s", Description: "Show compact summary instead of detailed findings", Default: "false"},
						{Name: "strict", Shorthand: "", Description: "Exit with error on any medium+ severity findings", Default: "false"},
					},
					Related: []string{"scan", "check"},
				},
				{
					Name:     "check",
					Short:    "Check a specific file or directory",
					Long:     "Scan a specific file or directory for secrets with focused output.",
					Usage:    "azath check <path>",
					Category: "core",
					Tier:     tier.CoreTier,
					Examples: []Example{
						{
							Command:     "azath check config.env",
							Description: "Check a specific file",
						},
						{
							Command:     "azath check ./secrets/",
							Description: "Check a specific directory",
						},
					},
					Related: []string{"scan", "scan-all"},
				},
			},
		},
		{
			Name:        "Setup",
			Description: "Configure Azath for your repository",
			Commands: []CommandInfo{
				{
					Name:     "init",
					Short:    "Initialize Azath in the current repository",
					Long:     "Install git pre-commit hooks that automatically scan for secrets before each commit.",
					Usage:    "azath init",
					Category: "setup",
					Tier:     tier.CoreTier,
					Examples: []Example{
						{
							Command:     "azath init",
							Description: "Install pre-commit hooks in current repository",
						},
					},
					Related: []string{"scan"},
				},
			},
		},
		{
			Name:        "Monitoring",
			Description: "Real-time secret detection",
			Commands: []CommandInfo{
				{
					Name:     "watch",
					Short:    "Real-time file monitoring for secrets",
					Long:     "Watch a directory for file changes and scan for secrets in real-time.",
					Usage:    "azath watch [directory] [flags]",
					Category: "monitoring",
					Tier:     tier.CoreTier,
					Examples: []Example{
						{
							Command:     "azath watch",
							Description: "Watch current directory",
						},
						{
							Command:     "azath watch ./src --config-only",
							Description: "Only watch config files",
						},
						{
							Command:     "azath watch --ext .py,.js,.env",
							Description: "Watch only specific file extensions",
						},
					},
					Flags: []FlagInfo{
						{Name: "hidden", Shorthand: "", Description: "Include hidden files and directories", Default: "false"},
						{Name: "verbose", Shorthand: "v", Description: "Show all scanned files", Default: "false"},
						{Name: "debounce", Shorthand: "", Description: "Debounce time in milliseconds", Default: "500"},
						{Name: "config-only", Shorthand: "", Description: "Only watch config files", Default: "false"},
						{Name: "low-resource", Shorthand: "", Description: "Minimize CPU impact", Default: "false"},
						{Name: "ext", Shorthand: "", Description: "Only watch specific extensions (comma-separated)", Default: ""},
						{Name: "rate-limit", Shorthand: "", Description: "Minimum ms between scans", Default: "100"},
					},
					Related: []string{"scan", "scan-all"},
				},
			},
		},
	}
}

// ═══════════════════════════════════════════════════════════════
// Convenience Functions
// ═══════════════════════════════════════════════════════════════

// PrintMainHelp prints the main help page using default formatter
func PrintMainHelp(version string) {
	formatter := NewHelpFormatter()
	formatter.PrintMainHelp(version, GetDefaultCategories())
}

// PrintCommandHelp prints command help using default formatter
func PrintCommandHelp(cmd CommandInfo) {
	NewHelpFormatter().PrintCommandHelp(cmd)
}

// PrintSearchResults prints search results using default formatter
func PrintSearchResults(query string, results []SearchResult) {
	NewHelpFormatter().PrintSearchResults(query, results)
}
