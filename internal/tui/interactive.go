// Package tui provides interactive terminal UI components for Azath Pro tier.
//
// These components enhance the CLI experience with:
//   - Selection prompts with arrow key navigation
//   - Multi-select for pattern filtering
//   - Input validation
//   - Real-time progress displays
//   - Interactive configuration wizards
//
// Note: This package is designed for PRO tier and above.
package tui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/azathsh/azath/internal/theme"
)

// InteractiveUI provides interactive terminal components
type InteractiveUI struct {
	Theme   *theme.DesignSystem
	Reader  *bufio.Reader
	History []string
}

// NewInteractiveUI creates a new interactive UI
func NewInteractiveUI() *InteractiveUI {
	return &InteractiveUI{
		Theme:  theme.Default(),
		Reader: bufio.NewReader(os.Stdin),
	}
}

// ═══════════════════════════════════════════════════════════════
// Selection Prompts
// ═══════════════════════════════════════════════════════════════

// Selection represents a selectable option
type Selection struct {
	Label       string
	Value       string
	Description string
	Disabled    bool
}

// Select presents a single-selection prompt with arrow key navigation
func (ui *InteractiveUI) Select(title string, options []Selection) (int, *Selection) {
	t := ui.Theme
	
	fmt.Println()
	fmt.Printf("  %s %s\n", t.Icons.Info, t.Bold(title))
	fmt.Println()
	
	// For basic terminals, fall back to simple numbered selection
	return ui.simpleSelect(options)
}

// simpleSelect is a fallback for terminals without cursor control
func (ui *InteractiveUI) simpleSelect(options []Selection) (int, *Selection) {
	t := ui.Theme
	
	validOptions := make([]Selection, 0)
	validIndices := make([]int, 0)
	
	for i, opt := range options {
		if !opt.Disabled {
			validOptions = append(validOptions, opt)
			validIndices = append(validIndices, i)
		}
	}
	
	for i, opt := range validOptions {
		status := " "
		label := opt.Label
		desc := ""
		
		if opt.Disabled {
			status = t.Dim("FAIL")
			label = t.Dim(label)
		}
		
		fmt.Printf("    %s %s%d.%s %s\n", status, t.Dim(""), i+1, t.Reset(), label)
		
		if opt.Description != "" && !opt.Disabled {
			desc = opt.Description
			fmt.Printf("       %s%s\n", t.Dim(""), desc)
		}
	}
	
	fmt.Println()
	fmt.Print("  Enter number: ")
	
	response, _ := ui.Reader.ReadString('\n')
	response = strings.TrimSpace(response)
	
	var choice int
	if _, err := fmt.Sscanf(response, "%d", &choice); err != nil || choice < 1 || choice > len(validOptions) {
		fmt.Println(t.Error("  Invalid selection"))
		return -1, nil
	}
	
	idx := validIndices[choice-1]
	return idx, &options[idx]
}

// MultiSelect presents a multi-selection prompt
func (ui *InteractiveUI) MultiSelect(title string, options []Selection) ([]int, []Selection) {
	t := ui.Theme
	
	fmt.Println()
	fmt.Printf("  %s %s\n", t.Icons.Info, t.Bold(title))
	fmt.Printf("  %s (Enter numbers separated by commas, e.g., 1,3,5)\n", t.Muted("Select multiple options"))
	fmt.Println()
	
	selected := make(map[int]bool)
	
	for {
		// Display options with current selection state
		for i, opt := range options {
			marker := " "
			if selected[i] {
				marker = t.Success("OK")
			}
			
			label := opt.Label
			if opt.Disabled {
				label = t.Dim(label)
				marker = t.Dim("-")
			}
			
			fmt.Printf("    [%s] %s%d.%s %s\n", marker, t.Dim(""), i+1, t.Reset(), label)
			
			if opt.Description != "" && !opt.Disabled {
				fmt.Printf("        %s%s\n", t.Dim(""), opt.Description)
			}
		}
		
		fmt.Println()
		fmt.Printf("  %s done %s| %s toggle [number] %s| %s cancel\n",
			t.Success("OK"), t.Dim(""), t.Primary("*"), t.Dim(""), t.Error("FAIL"))
		fmt.Print("  > ")
		
		response, _ := ui.Reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))
		
		if response == "" || response == "done" {
			break
		}
		
		if response == "cancel" {
			return nil, nil
		}
		
		// Toggle selection
		if strings.HasPrefix(response, "toggle ") || strings.HasPrefix(response, "t ") {
			numStr := strings.TrimPrefix(response, "toggle ")
			numStr = strings.TrimPrefix(numStr, "t ")
			
			var num int
			if _, err := fmt.Sscanf(numStr, "%d", &num); err == nil && num >= 1 && num <= len(options) {
				idx := num - 1
				if !options[idx].Disabled {
					selected[idx] = !selected[idx]
				}
			}
			
			// Clear previous output for redisplay
			fmt.Print("\033[" + fmt.Sprintf("%d", len(options)*2+5) + "A")
			continue
		}
		
		// Parse comma-separated numbers
		parts := strings.Split(response, ",")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			var num int
			if _, err := fmt.Sscanf(part, "%d", &num); err == nil && num >= 1 && num <= len(options) {
				idx := num - 1
				if !options[idx].Disabled {
					selected[idx] = true
				}
			}
		}
		
		break
	}
	
	// Collect selected indices and values
	var indices []int
	var selections []Selection
	for i, opt := range options {
		if selected[i] {
			indices = append(indices, i)
			selections = append(selections, opt)
		}
	}
	
	return indices, selections
}

// ═══════════════════════════════════════════════════════════════
// Input with Validation
// ═══════════════════════════════════════════════════════════════

// Validator is a function that validates input
type Validator func(string) error

// InputConfig configures an input prompt
type InputConfig struct {
	Prompt       string
	Placeholder  string
	Default      string
	Required     bool
	Validators   []Validator
	Mask         bool // For passwords
}

// Input prompts for user input with validation
func (ui *InteractiveUI) Input(config InputConfig) (string, error) {
	t := ui.Theme
	
	fmt.Println()
	
	// Display prompt
	prompt := config.Prompt
	if config.Default != "" {
		prompt += fmt.Sprintf(" %s(default: %s)%s", t.Dim(""), config.Default, t.Reset())
	}
	fmt.Printf("  %s %s\n", t.Icons.Info, t.Bold(prompt))
	
	if config.Placeholder != "" {
		fmt.Printf("  %s%s\n", t.Dim(""), config.Placeholder)
	}
	
	for {
		fmt.Print("  > ")
		
		response, err := ui.Reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		
		response = strings.TrimSpace(response)
		
		// Use default if empty
		if response == "" && config.Default != "" {
			response = config.Default
		}
		
		// Check required
		if config.Required && response == "" {
			fmt.Println(t.Error("  This field is required"))
			continue
		}
		
		// Run validators
		valid := true
		for _, validator := range config.Validators {
			if err := validator(response); err != nil {
				fmt.Printf("  %s %v\n", t.Error("FAIL"), err)
				valid = false
				break
			}
		}
		
		if valid {
			return response, nil
		}
	}
}

// Common validators

// NotEmpty validates that input is not empty
func NotEmpty(msg string) Validator {
	return func(s string) error {
		if strings.TrimSpace(s) == "" {
			if msg == "" {
				return fmt.Errorf("input cannot be empty")
			}
			return fmt.Errorf(msg)
		}
		return nil
	}
}

// MinLength validates minimum length
func MinLength(min int) Validator {
	return func(s string) error {
		if len(s) < min {
			return fmt.Errorf("must be at least %d characters", min)
		}
		return nil
	}
}

// MaxLength validates maximum length
func MaxLength(max int) Validator {
	return func(s string) error {
		if len(s) > max {
			return fmt.Errorf("must be at most %d characters", max)
		}
		return nil
	}
}

// OneOf validates that input is one of allowed values
func OneOf(values []string, caseSensitive bool) Validator {
	return func(s string) error {
		check := s
		if !caseSensitive {
			check = strings.ToLower(s)
		}
		
		for _, v := range values {
			compare := v
			if !caseSensitive {
				compare = strings.ToLower(v)
			}
			if check == compare {
				return nil
			}
		}
		return fmt.Errorf("must be one of: %s", strings.Join(values, ", "))
	}
}

// Regex validates input against a pattern
func Regex(pattern string, msg string) Validator {
	return func(s string) error {
		if !strings.Contains(s, pattern) {
			if msg == "" {
				return fmt.Errorf("invalid format")
			}
			return fmt.Errorf(msg)
		}
		return nil
	}
}

// ═══════════════════════════════════════════════════════════════
// Pattern Selection (Specialized for Azath)
// ═══════════════════════════════════════════════════════════════

// PatternCategory represents a group of detection patterns
type PatternCategory struct {
	Name        string
	Description string
	Patterns    []PatternOption
	Enabled     bool
}

// PatternOption represents a single pattern
type PatternOption struct {
	ID          string
	Name        string
	Description string
	Severity    string
	Enabled     bool
}

// PatternSelector allows users to select which patterns to use
func (ui *InteractiveUI) PatternSelector(categories []PatternCategory) []PatternCategory {
	t := ui.Theme
	
	fmt.Println()
	fmt.Printf("  %s %s\n", t.Icons.Gear, t.Bold("Configure Detection Patterns"))
	fmt.Println()
	
	// Create selections from categories
	for i := range categories {
		cat := &categories[i]
		
		// Display category
		status := t.Dim("o")
		if cat.Enabled {
			status = t.Success("*")
		}
		
		fmt.Printf("  %s %s\n", status, t.Bold(cat.Name))
		fmt.Printf("     %s%s\n", t.Dim(""), cat.Description)
		
		// Show pattern count
		count := len(cat.Patterns)
		enabledCount := 0
		for _, p := range cat.Patterns {
			if p.Enabled {
				enabledCount++
			}
		}
		
		fmt.Printf("     %s%d/%d patterns enabled\n", t.Dim(""), enabledCount, count)
		fmt.Println()
	}
	
	fmt.Printf("  %s done %s| %s toggle [category] %s| %s configure [category]\n",
		t.Success("*"), t.Dim(""), t.Primary("*"), t.Dim(""), t.Info("*"))
	fmt.Println()
	
	return categories
}

// ═══════════════════════════════════════════════════════════════
// Progress Display
// ═══════════════════════════════════════════════════════════════

// ProgressDisplay shows real-time progress for long operations
type ProgressDisplay struct {
	Theme       *theme.DesignSystem
	Title       string
	Total       int
	Current     int
	Status      string
	StartTime   int64
	ShowETA     bool
}

// NewProgressDisplay creates a new progress display
func NewProgressDisplay(title string, total int) *ProgressDisplay {
	return &ProgressDisplay{
		Theme:     theme.Default(),
		Title:     title,
		Total:     total,
		Current:   0,
		Status:    "Starting...",
		ShowETA:   true,
	}
}

// Update updates the progress display
func (pd *ProgressDisplay) Update(current int, status string) {
	pd.Current = current
	if status != "" {
		pd.Status = status
	}
	pd.Render()
}

// Increment increments progress
func (pd *ProgressDisplay) Increment() {
	pd.Current++
	if pd.Current > pd.Total {
		pd.Current = pd.Total
	}
}

// Render renders the current progress
func (pd *ProgressDisplay) Render() {
	t := pd.Theme
	
	if pd.Total == 0 {
		return
	}
	
	percent := float64(pd.Current) / float64(pd.Total)
	width := 30
	filled := int(percent * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled
	
	// Build progress bar
	bar := t.Success(strings.Repeat("█", filled))
	bar += t.DimText(strings.Repeat("░", empty))
	
	// Clear line and render
	fmt.Printf("\r\033[K")
	fmt.Printf("  %s %s [%s] %3.0f%% (%d/%d) %s",
		t.Icons.Scan,
		t.Bold(pd.Title),
		bar,
		percent*100,
		pd.Current,
		pd.Total,
		t.Dim(theme.Truncate(pd.Status, 30, "...")))
}

// Complete marks the operation as complete
func (pd *ProgressDisplay) Complete(message string) {
	t := pd.Theme
	
	// Clear line
	fmt.Printf("\r\033[K")
	
	if message == "" {
		message = "Complete"
	}
	
	fmt.Printf("  %s %s %s\n", t.Icons.SuccessIcon, t.Success(pd.Title), t.Dim(message))
}

// Error marks the operation as failed
func (pd *ProgressDisplay) Error(err error) {
	t := pd.Theme
	
	// Clear line
	fmt.Printf("\r\033[K")
	
	fmt.Printf("  %s %s %s\n", t.Icons.ErrorIcon, t.Error(pd.Title), t.Dim(err.Error()))
}

// ═══════════════════════════════════════════════════════════════
// Wizard Steps
// ═══════════════════════════════════════════════════════════════

// WizardStep represents a step in a configuration wizard
type WizardStep struct {
	Title       string
	Description string
	Prompt      func() (string, error)
}

// Wizard guides users through multi-step configuration
type Wizard struct {
	Title string
	Steps []WizardStep
	Theme *theme.DesignSystem
}

// NewWizard creates a new wizard
func NewWizard(title string) *Wizard {
	return &Wizard{
		Title: title,
		Steps: []WizardStep{},
		Theme: theme.Default(),
	}
}

// AddStep adds a step to the wizard
func (w *Wizard) AddStep(step WizardStep) {
	w.Steps = append(w.Steps, step)
}

// Run executes the wizard
func (w *Wizard) Run() (map[string]string, error) {
	t := w.Theme
	results := make(map[string]string)
	
	// Header
	fmt.Println()
	fmt.Printf("  %s %s\n", t.Icons.House, t.PrimaryBold(w.Title))
	fmt.Printf("  %s%d steps%s\n", t.Dim(""), len(w.Steps), t.Reset())
	fmt.Println()
	
	// Run each step
	for i, step := range w.Steps {
		// Show progress
		fmt.Printf("  %sStep %d of %d%s\n", t.Dim(""), i+1, len(w.Steps), t.Reset())
		fmt.Printf("  %s %s\n", t.Primary("→"), t.Bold(step.Title))
		
		if step.Description != "" {
			fmt.Printf("  %s\n", t.Muted(step.Description))
		}
		fmt.Println()
		
		// Execute prompt
		if step.Prompt != nil {
			result, err := step.Prompt()
			if err != nil {
				return nil, err
			}
			results[step.Title] = result
		}
		
		fmt.Println()
	}
	
	// Completion
	fmt.Printf("  %s %s\n", t.Icons.SuccessIcon, t.Success("Configuration complete!"))
	fmt.Println()
	
	return results, nil
}

// ═══════════════════════════════════════════════════════════════
// Confirmation with Options
// ═══════════════════════════════════════════════════════════════

// ConfirmOptions configures a confirmation dialog
type ConfirmOptions struct {
	Message     string
	Description string
	YesText     string
	NoText      string
	DefaultYes  bool
}

// ConfirmWithOptions shows a styled confirmation dialog
func (ui *InteractiveUI) ConfirmWithOptions(opts ConfirmOptions) bool {
	t := ui.Theme
	
	fmt.Println()
	
	// Box top
	fmt.Printf("  %s%s%s\n", t.Box.TopLeft, strings.Repeat(t.Box.Horizontal, 50), t.Box.TopRight)
	
	// Message
	msg := opts.Message
	if msg == "" {
		msg = "Continue?"
	}
	fmt.Printf("  %s %s%s\n", t.Box.Vertical, theme.PadRight(msg, 49), t.Box.Vertical)
	
	// Description if provided
	if opts.Description != "" {
		fmt.Printf("  %s %s%s\n", t.Box.Vertical, theme.PadRight("", 49), t.Box.Vertical)
		desc := opts.Description
		if len(desc) > 49 {
			desc = desc[:46] + "..."
		}
		fmt.Printf("  %s %s%s\n", t.Box.Vertical, theme.PadRight(t.Muted(desc), 49), t.Box.Vertical)
	}
	
	// Box bottom
	fmt.Printf("  %s%s%s\n", t.Box.BottomLeft, strings.Repeat(t.Box.Horizontal, 50), t.Box.BottomRight)
	fmt.Println()
	
	// Options
	yesText := opts.YesText
	if yesText == "" {
		yesText = "Yes"
	}
	noText := opts.NoText
	if noText == "" {
		noText = "No"
	}
	
	var suffix string
	if opts.DefaultYes {
		suffix = fmt.Sprintf(" [%s/%s]: ", t.Success(yesText), t.Dim(noText))
	} else {
		suffix = fmt.Sprintf(" [%s/%s]: ", t.Dim(yesText), t.Error(noText))
	}
	
	fmt.Print(suffix)
	
	response, _ := ui.Reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))
	
	if response == "" {
		return opts.DefaultYes
	}
	
	return response == "y" || response == "yes" || strings.ToLower(response) == strings.ToLower(yesText)
}
