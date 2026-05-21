// Package output provides utilities for beautiful, consistent CLI output.
//
// Features:
//   - Box drawing with consistent styling
//   - Table formatting with alignment
//   - Progress bars and spinners
//   - Tree visualization
//   - Confirmation prompts
package output

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/azathsh/azath/internal/theme"
)

// Printer provides beautiful output utilities
type Printer struct {
	Theme *theme.DesignSystem
	Out   *os.File
	Err   *os.File
}

// NewPrinter creates a new printer with default theme
func NewPrinter() *Printer {
	return &Printer{
		Theme: theme.Default(),
		Out:   os.Stdout,
		Err:   os.Stderr,
	}
}

// NewPrinterWithTheme creates a printer with a custom theme
func NewPrinterWithTheme(t *theme.DesignSystem) *Printer {
	return &Printer{
		Theme: t,
		Out:   os.Stdout,
		Err:   os.Stderr,
	}
}

// Print prints text to stdout
func (p *Printer) Print(text string) {
	fmt.Fprint(p.Out, text)
}

// Println prints a line to stdout
func (p *Printer) Println(text ...string) {
	if len(text) == 0 {
		fmt.Fprintln(p.Out)
	} else {
		fmt.Fprintln(p.Out, text[0])
	}
}

// Printf prints formatted text to stdout
func (p *Printer) Printf(format string, args ...interface{}) {
	fmt.Fprintf(p.Out, format, args...)
}

// ErrorPrint prints to stderr
func (p *Printer) ErrorPrint(text string) {
	fmt.Fprint(p.Err, text)
}

// Errorln prints a line to stderr
func (p *Printer) Errorln(text string) {
	fmt.Fprintln(p.Err, text)
}

// ═══════════════════════════════════════════════════════════════
// Box Drawing
// ═══════════════════════════════════════════════════════════════

// BoxOptions configures box drawing
type BoxOptions struct {
	Width       int
	Title       string
	BorderColor theme.Color
	TitleColor  theme.Color
	Padding     int
}

// DefaultBoxOptions returns sensible defaults
func DefaultBoxOptions() BoxOptions {
	return BoxOptions{
		Width:   60,
		Padding: 1,
	}
}

// Box draws a bordered box with content
func (p *Printer) Box(content string, opts BoxOptions) {
	t := p.Theme
	box := t.Box
	
	// Use theme colors if not specified
	if opts.BorderColor == "" {
		opts.BorderColor = t.PrimaryColor
	}
	if opts.TitleColor == "" {
		opts.TitleColor = t.PrimaryColor
	}
	
	innerWidth := opts.Width - 2 // Account for borders
	
	// Top border with optional title
	if opts.Title != "" {
		titleLen := theme.VisualLength(opts.Title)
		leftPad := (innerWidth - titleLen - 2) / 2 // -2 for spaces around title
		rightPad := innerWidth - titleLen - 2 - leftPad
		
		p.Print(t.Colorize(opts.BorderColor, box.TopLeft))
		p.Print(t.Colorize(opts.BorderColor, strings.Repeat(box.Horizontal, leftPad+1)))
		p.Print(" ")
		p.Print(t.Colorize(opts.TitleColor, t.Bold(opts.Title)))
		p.Print(" ")
		p.Print(t.Colorize(opts.BorderColor, strings.Repeat(box.Horizontal, rightPad+1)))
		p.Println(t.Colorize(opts.BorderColor, box.TopRight))
	} else {
		p.Println(t.Colorize(opts.BorderColor, box.TopLeft+strings.Repeat(box.Horizontal, innerWidth)+box.TopRight))
	}
	
	// Content lines
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		paddedLine := " " + theme.PadRight(line, innerWidth-2) + " "
		p.Println(t.Colorize(opts.BorderColor, box.Vertical) + paddedLine + t.Colorize(opts.BorderColor, box.Vertical))
	}
	
	// Bottom border
	p.Println(t.Colorize(opts.BorderColor, box.BottomLeft+strings.Repeat(box.Horizontal, innerWidth)+box.BottomRight))
}

// InfoBox draws an info-styled box
func (p *Printer) InfoBox(content string) {
	opts := DefaultBoxOptions()
	opts.BorderColor = p.Theme.InfoColor
	opts.TitleColor = p.Theme.InfoColor
	opts.Title = "Info"
	p.Box(content, opts)
}

// SuccessBox draws a success-styled box
func (p *Printer) SuccessBox(content string) {
	opts := DefaultBoxOptions()
	opts.BorderColor = p.Theme.SuccessColor
	opts.TitleColor = p.Theme.SuccessColor
	opts.Title = "Success"
	p.Box(content, opts)
}

// WarningBox draws a warning-styled box
func (p *Printer) WarningBox(content string) {
	opts := DefaultBoxOptions()
	opts.BorderColor = p.Theme.WarningColor
	opts.TitleColor = p.Theme.WarningColor
	opts.Title = "Warning"
	p.Box(content, opts)
}

// ErrorBox draws an error-styled box
func (p *Printer) ErrorBox(content string) {
	opts := DefaultBoxOptions()
	opts.BorderColor = p.Theme.ErrorColor
	opts.TitleColor = p.Theme.ErrorColor
	opts.Title = "Error"
	p.Box(content, opts)
}

// Section draws a section header
func (p *Printer) Section(title string) {
	t := p.Theme
	p.Println()
	p.Println(t.PrimaryBold(title))
	p.Println(t.Muted(strings.Repeat("─", theme.VisualLength(title))))
}

// Subsection draws a subsection header
func (p *Printer) Subsection(title string) {
	t := p.Theme
	p.Println()
	p.Println(t.Bold(title))
}

// ═══════════════════════════════════════════════════════════════
// Tables
// ═══════════════════════════════════════════════════════════════

// Table represents a formatted table
type Table struct {
	Headers []string
	Rows    [][]string
	Widths  []int
	Theme   *theme.DesignSystem
}

// NewTable creates a new table
func (p *Printer) NewTable(headers ...string) *Table {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = theme.VisualLength(h)
	}
	return &Table{
		Headers: headers,
		Rows:    [][]string{},
		Widths:  widths,
		Theme:   p.Theme,
	}
}

// AddRow adds a row to the table
func (t *Table) AddRow(cells ...string) {
	// Pad or truncate cells to match header count
	row := make([]string, len(t.Headers))
	for i, h := range t.Headers {
		if i < len(cells) {
			row[i] = cells[i]
		} else {
			row[i] = ""
		}
		// Update column widths
		visLen := theme.VisualLength(row[i])
		if visLen > t.Widths[i] {
			t.Widths[i] = visLen
		}
		// Ensure minimum width matches header
		headerLen := theme.VisualLength(h)
		if headerLen > t.Widths[i] {
			t.Widths[i] = headerLen
		}
	}
	t.Rows = append(t.Rows, row)
}

// Render renders the table to string
func (t *Table) Render() string {
	var result strings.Builder
	th := t.Theme
	
	// Top border
	result.WriteString(th.Box.TopLeft)
	for i, w := range t.Widths {
		result.WriteString(strings.Repeat(th.Box.Horizontal, w+2)) // +2 for padding
		if i < len(t.Widths)-1 {
			result.WriteString(th.Box.TTop)
		}
	}
	result.WriteString(th.Box.TopRight)
	result.WriteString("\n")
	
	// Headers
	result.WriteString(th.Box.Vertical)
	for i, h := range t.Headers {
		result.WriteString(" ")
		result.WriteString(th.Bold(theme.PadRight(h, t.Widths[i])))
		result.WriteString(" ")
		result.WriteString(th.Box.Vertical)
	}
	result.WriteString("\n")
	
	// Separator
	result.WriteString(th.Box.TLeft)
	for i, w := range t.Widths {
		result.WriteString(strings.Repeat(th.Box.Horizontal, w+2))
		if i < len(t.Widths)-1 {
			result.WriteString(th.Box.Cross)
		}
	}
	result.WriteString(th.Box.TRight)
	result.WriteString("\n")
	
	// Rows
	for _, row := range t.Rows {
		result.WriteString(th.Box.Vertical)
		for i, cell := range row {
			result.WriteString(" ")
			result.WriteString(theme.PadRight(cell, t.Widths[i]))
			result.WriteString(" ")
			result.WriteString(th.Box.Vertical)
		}
		result.WriteString("\n")
	}
	
	// Bottom border
	result.WriteString(th.Box.BottomLeft)
	for i, w := range t.Widths {
		result.WriteString(strings.Repeat(th.Box.Horizontal, w+2))
		if i < len(t.Widths)-1 {
			result.WriteString(th.Box.TBottom)
		}
	}
	result.WriteString(th.Box.BottomRight)
	
	return result.String()
}

// Print renders and prints the table
func (t *Table) Print() {
	fmt.Println(t.Render())
}

// ═══════════════════════════════════════════════════════════════
// Lists
// ═══════════════════════════════════════════════════════════════

// BulletList prints a bulleted list
func (p *Printer) BulletList(items []string) {
	for _, item := range items {
		p.Printf("  %s %s\n", p.Theme.Icons.Info, item)
	}
}

// NumberedList prints a numbered list
func (p *Printer) NumberedList(items []string) {
	for i, item := range items {
		p.Printf("  %s%d.%s %s\n", p.Theme.Dim(""), i+1, p.Theme.Reset(), item)
	}
}

// KeyValue prints key-value pairs
func (p *Printer) KeyValue(pairs map[string]string) {
	// Find max key length for alignment
	maxLen := 0
	for k := range pairs {
		if len(k) > maxLen {
			maxLen = len(k)
		}
	}
	
	for k, v := range pairs {
		p.Printf("  %s%s:%s %s\n", 
			p.Theme.Muted(""), 
			theme.PadRight(k, maxLen), 
			p.Theme.Reset(),
			v)
	}
}

// TreeNode represents a node in a tree
type TreeNode struct {
	Label    string
	Children []*TreeNode
}

// PrintTree prints a tree structure
func (p *Printer) PrintTree(node *TreeNode, prefix string, isLast bool) {
	th := p.Theme
	
	// Print current node
	if prefix == "" {
		// Root node
		p.Println(th.Primary(node.Label))
	} else {
		connector := th.Box.TreeBranch
		if isLast {
			connector = th.Box.TreeLast
		}
		p.Printf("%s%s %s\n", prefix, connector, node.Label)
	}
	
	// Print children
	for i, child := range node.Children {
		isChildLast := i == len(node.Children)-1
		childPrefix := prefix
		if prefix == "" {
			childPrefix = ""
		} else if isLast {
			childPrefix += "    "
		} else {
			childPrefix += th.Box.TreeVertical
		}
		p.PrintTree(child, childPrefix, isChildLast)
	}
}

// ═══════════════════════════════════════════════════════════════
// Progress Bars
// ═══════════════════════════════════════════════════════════════

// ProgressBar represents a progress bar
type ProgressBar struct {
	Total       int
	Current     int
	Width       int
	FilledChar  string
	EmptyChar   string
	Theme       *theme.DesignSystem
	showPercent bool
}

// NewProgressBar creates a new progress bar
func (p *Printer) NewProgressBar(total int) *ProgressBar {
	return &ProgressBar{
		Total:       total,
		Current:     0,
		Width:       40,
		FilledChar:  "█",
		EmptyChar:   "░",
		Theme:       p.Theme,
		showPercent: true,
	}
}

// Update updates the progress bar
func (pb *ProgressBar) Update(current int) string {
	pb.Current = current
	return pb.Render()
}

// Increment increments the progress bar
func (pb *ProgressBar) Increment() string {
	pb.Current++
	if pb.Current > pb.Total {
		pb.Current = pb.Total
	}
	return pb.Render()
}

// Render renders the progress bar
func (pb *ProgressBar) Render() string {
	if pb.Total == 0 {
		return ""
	}
	
	percent := float64(pb.Current) / float64(pb.Total)
	filled := int(percent * float64(pb.Width))
	if filled > pb.Width {
		filled = pb.Width
	}
	empty := pb.Width - filled
	
	var result strings.Builder
	
	// Colored filled portion
	result.WriteString(pb.Theme.Colorize(pb.Theme.SuccessColor, strings.Repeat(pb.FilledChar, filled)))
	result.WriteString(pb.Theme.DimText(strings.Repeat(pb.EmptyChar, empty)))
	
	if pb.showPercent {
		result.WriteString(fmt.Sprintf(" %3.0f%%", percent*100))
	}
	
	return result.String()
}

// RenderWithCount renders with count (e.g., "47/100")
func (pb *ProgressBar) RenderWithCount() string {
	bar := pb.Render()
	return fmt.Sprintf("%s  %s%d/%d%s", bar, pb.Theme.Dim(""), pb.Current, pb.Total, pb.Theme.Reset())
}

// ═══════════════════════════════════════════════════════════════
// Spinners
// ═══════════════════════════════════════════════════════════════

// Spinner represents an async operation indicator
type Spinner struct {
	frames  []string
	index   int
	running bool
	message string
	stop    chan bool
	theme   *theme.DesignSystem
	mu      sync.Mutex
}

// Common spinner frames
var (
	DotSpinner    = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	LineSpinner   = []string{"-", "\\", "|", "/"}
	ArrowSpinner  = []string{"←", "↖", "↑", "↗", "→", "↘", "↓", "↙"}
	PulseSpinner  = []string{"◐", "◓", "◑", "◒"}
	MoonSpinner   = []string{"o", "O", "o", "O", "o", "O", "o", "O"}
	StarSpinner   = []string{"*", "+", "*", "+", "*", "+"}
)

// NewSpinner creates a new spinner
func (p *Printer) NewSpinner(message string) *Spinner {
	return &Spinner{
		frames:  DotSpinner,
		index:   0,
		message: message,
		stop:    make(chan bool),
		theme:   p.Theme,
	}
}

// NewSpinnerWithFrames creates a spinner with custom frames
func (p *Printer) NewSpinnerWithFrames(message string, frames []string) *Spinner {
	s := p.NewSpinner(message)
	s.frames = frames
	return s
}

// Start starts the spinner animation
func (s *Spinner) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()
	
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		
		for {
			select {
			case <-ticker.C:
				s.mu.Lock()
				if !s.running {
					s.mu.Unlock()
					return
				}
				frame := s.frames[s.index]
				s.index = (s.index + 1) % len(s.frames)
				msg := s.message
				s.mu.Unlock()
				
				// Clear line and print spinner
				fmt.Printf("\r\033[K%s %s %s", s.theme.Info(frame), s.theme.DimText(msg), s.theme.Reset())
				
			case <-s.stop:
				// Clear line
				fmt.Printf("\r\033[K")
				return
			}
		}
	}()
}

// Stop stops the spinner animation
func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	s.mu.Unlock()
	
	close(s.stop)
	time.Sleep(50 * time.Millisecond) // Brief pause to ensure cleanup
}

// SetMessage updates the spinner message
func (s *Spinner) SetMessage(msg string) {
	s.mu.Lock()
	s.message = msg
	s.mu.Unlock()
}

// Success stops the spinner with a success message
func (s *Spinner) Success(msg string) {
	s.Stop()
	fmt.Printf("%s %s\n", s.theme.Icons.SuccessIcon, s.theme.Success(msg))
}

// Error stops the spinner with an error message
func (s *Spinner) Error(msg string) {
	s.Stop()
	fmt.Printf("%s %s\n", s.theme.Icons.ErrorIcon, s.theme.Error(msg))
}

// ═══════════════════════════════════════════════════════════════
// Confirmation Prompts
// ═══════════════════════════════════════════════════════════════

// Confirm asks for yes/no confirmation
func (p *Printer) Confirm(prompt string, defaultYes bool) bool {
	th := p.Theme
	
	var suffix string
	if defaultYes {
		suffix = " [Y/n]: "
	} else {
		suffix = " [y/N]: "
	}
	
	fmt.Printf("%s %s%s", th.Icons.QuestionIcon, prompt, suffix)
	
	reader := bufio.NewReader(os.Stdin)
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))
	
	if response == "" {
		return defaultYes
	}
	
	return response == "y" || response == "yes"
}

// Select presents a selection prompt (single choice)
func (p *Printer) Select(prompt string, options []string) (int, string) {
	th := p.Theme
	
	fmt.Printf("\n%s %s\n", th.Icons.Info, th.Bold(prompt))
	
	for i, opt := range options {
		fmt.Printf("  %s%d.%s %s\n", th.Dim(""), i+1, th.Reset(), opt)
	}
	
	fmt.Print("\nEnter number: ")
	
	reader := bufio.NewReader(os.Stdin)
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(response)
	
	var choice int
	if _, err := fmt.Sscanf(response, "%d", &choice); err != nil || choice < 1 || choice > len(options) {
		return -1, ""
	}
	
	return choice - 1, options[choice-1]
}

// ═══════════════════════════════════════════════════════════════
// Helper methods for theme access
// ═══════════════════════════════════════════════════════════════

func (p *Printer) Colorize(color theme.Color, text string) string {
	return p.Theme.Colorize(color, text)
}

func (p *Printer) Primary(text string) string {
	return p.Theme.Primary(text)
}

func (p *Printer) Success(text string) string {
	return p.Theme.Success(text)
}

func (p *Printer) Error(text string) string {
	return p.Theme.Error(text)
}

func (p *Printer) Warning(text string) string {
	return p.Theme.Warning(text)
}

func (p *Printer) Info(text string) string {
	return p.Theme.Info(text)
}

func (p *Printer) Muted(text string) string {
	return p.Theme.Muted(text)
}

func (p *Printer) Bold(text string) string {
	return p.Theme.Bold(text)
}

// DefaultPrinter is the global default printer instance
var DefaultPrinter = NewPrinter()
