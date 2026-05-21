// Package theme provides a comprehensive design system for Azath CLI.
//
// The design system follows modern CLI best practices:
//   - 256-color support with graceful fallback
//   - NO_COLOR environment variable support
//   - Box-drawing characters for structured output
//   - Consistent spacing and visual hierarchy
//   - Malazan Book of the Fallen thematic elements
//
// Usage:
//
//	theme := theme.Default()
//	fmt.Println(theme.Primary("Hello, Azath!"))
//	fmt.Println(theme.Icons.Secret, "Secret detected")
package theme

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Color represents an ANSI color code
type Color string

// Style represents text formatting styles
type Style string

// DesignSystem holds the complete color and style palette
type DesignSystem struct {
	// Primary colors
	PrimaryColor   Color // Soft Purple (#af87ff)
	SuccessColor   Color // Soft Green (#87d787)
	ErrorColor     Color // Soft Red (#ff5f5f)
	WarningColor   Color // Soft Orange (#ff875f)
	InfoColor      Color // Soft Blue (#5fafff)
	
	// Neutral colors
	NeutralColor   Color // Gray (#808080)
	MutedColor     Color // Dark Gray (#585858)
	DimColor       Color // Light Gray (#8a8a8a)
	WhiteColor     Color // White (#ffffff)
	
	// Text styles
	BoldStyle      Style
	ItalicStyle    Style
	UnderlineStyle Style
	DimStyleVal    Style
	ResetStyle     Style
	
	// Icons
	Icons Icons
	
	// Box drawing
	Box BoxChars
	
	// Terminal capabilities
	Capabilities Capabilities
	
	// Color scheme name
	Scheme string
}

// Icons contains all icons used in the CLI
type Icons struct {
	// Severity icons
	Critical  string // Critical severity indicator
	High      string // High severity indicator
	Medium    string // Medium severity indicator
	Low       string // Low severity indicator
	InfoIcon  string // Info severity indicator
	
	// Status icons
	SuccessIcon   string // Success indicator
	ErrorIcon     string // Error indicator
	WarningIcon   string // Warning indicator
	QuestionIcon  string // Question indicator
	Info          string // Info bullet
	
	// Action icons
	Scan      string // Scan indicator
	Lock      string // Lock indicator
	File      string // File indicator
	Folder    string // Folder indicator
	Gear      string // Gear indicator
	Rocket    string // Rocket indicator
	Sparkles  string // Sparkles indicator
	House     string // House indicator
	Eye       string // Eye indicator
	Stop      string // Stop indicator
	Key       string // Key indicator
	Chain     string // Chain indicator
	
	// Malazan-themed icons
	Azath     string // Azath indicator
	Secret    string // Secret indicator
	Hood      string // Hood indicator
	Sword     string // Sword indicator
	Trident   string // Trident indicator
	Scroll    string // Scroll indicator
	Warren    string // Warren indicator
	Moon      string // Moon indicator
}

// BoxChars contains Unicode box-drawing characters
type BoxChars struct {
	TopLeft     string
	TopRight    string
	BottomLeft  string
	BottomRight string
	Horizontal  string
	Vertical    string
	TLeft       string
	TRight      string
	TTop        string
	TBottom     string
	Cross       string
	
	// Tree characters
	TreeBranch   string
	TreeLast     string
	TreeVertical string
}

// Capabilities represents terminal capabilities
type Capabilities struct {
	HasColor    bool
	HasUnicode  bool
	Has256Color bool
	HasTrueColor bool
	Width       int
}

type ColorScheme struct {
	Name      string
	Primary   Color
	Success   Color
	Error     Color
	Warning   Color
	Info      Color
	Neutral   Color
	Muted     Color
	Dim       Color
}

// Predefined color schemes
var (
	// DefaultScheme - Modern soft colors
	DefaultScheme = ColorScheme{
		Name:    "default",
		Primary: "\033[38;5;141m",  // Soft Purple
		Success: "\033[38;5;114m",  // Soft Green
		Error:   "\033[38;5;203m",  // Soft Red
		Warning: "\033[38;5;209m",  // Soft Orange
		Info:    "\033[38;5;75m",   // Soft Blue
		Neutral: "\033[38;5;248m",  // Gray
		Muted:   "\033[38;5;243m",  // Dark Gray
		Dim:     "\033[38;5;238m",  // Light Gray
	}
	
	// MalazanScheme - Malazan Book of the Fallen themed
	MalazanScheme = ColorScheme{
		Name:    "malazan",
		Primary: "\033[38;5;135m",  // Azath Purple
		Success: "\033[38;5;34m",   // Malaz Green
		Error:   "\033[38;5;196m",  // Hood Red
		Warning: "\033[38;5;214m",  // Daru Gold
		Info:    "\033[38;5;37m",   // Warren Teal
		Neutral: "\033[38;5;245m",  // Chain Grey
		Muted:   "\033[38;5;240m",  // Chain Dim
		Dim:     "\033[38;5;236m",  // Moon Black
	}
	
	// MinimalScheme - For minimal/no color terminals
	MinimalScheme = ColorScheme{
		Name:    "minimal",
		Primary: "\033[1m",         // Bold
		Success: "\033[32m",        // Green
		Error:   "\033[31m",        // Red
		Warning: "\033[33m",        // Yellow
		Info:    "\033[36m",        // Cyan
		Neutral: "\033[37m",        // White
		Muted:   "\033[90m",        // Bright Black
		Dim:     "\033[2m",         // Dim
	}
	
	// NoColorScheme - For NO_COLOR mode
	NoColorScheme = ColorScheme{
		Name:    "none",
		Primary: "",
		Success: "",
		Error:   "",
		Warning: "",
		Info:    "",
		Neutral: "",
		Muted:   "",
		Dim:     "",
	}
)

// Styles
const (
	BoldStyle      Style = "\033[1m"
	ItalicStyle    Style = "\033[3m"
	UnderlineStyle Style = "\033[4m"
	DimStyle       Style = "\033[2m"
	ResetStyle     Style = "\033[0m"
)

// Unicode box characters
var unicodeBox = BoxChars{
	TopLeft:     "╭",
	TopRight:    "╮",
	BottomLeft:  "╰",
	BottomRight: "╯",
	Horizontal:  "─",
	Vertical:    "│",
	TLeft:       "├",
	TRight:      "┤",
	TTop:        "┬",
	TBottom:     "┴",
	Cross:       "┼",
	TreeBranch:  "├──",
	TreeLast:    "└──",
	TreeVertical: "│   ",
}

// ASCII box characters (fallback)
var asciiBox = BoxChars{
	TopLeft:     "+",
	TopRight:    "+",
	BottomLeft:  "+",
	BottomRight: "+",
	Horizontal:  "-",
	Vertical:    "|",
	TLeft:       "+",
	TRight:      "+",
	TTop:        "+",
	TBottom:     "+",
	Cross:       "+",
	TreeBranch:  "|--",
	TreeLast:    "`--",
	TreeVertical: "|   ",
}

// Unicode icons
var unicodeIcons = Icons{
	Critical:  "!",
	High:      "!",
	Medium:    "i",
	Low:       "i",
	InfoIcon:  "i",
	Info:      "i",
	SuccessIcon:   "OK",
	ErrorIcon:     "FAIL",
	WarningIcon:   "!",
	QuestionIcon:  "?",
	Scan:      ">",
	Lock:      "[]",
	File:      "[]",
	Folder:    "[]",
	Gear:      "*",
	Rocket:    "->",
	Sparkles:  "*",
	House:     "[]",
	Eye:       "o",
	Stop:      "X",
	Key:       "-",
	Chain:     "=",
	Azath:     "[]",
	Secret:    "=",
	Hood:      "x",
	Sword:     "/",
	Trident:   "Y",
	Scroll:    "~",
	Warren:    "*",
	Moon:      "O",
}

// ASCII icons (fallback)
var asciiIcons = Icons{
	Critical:  "!",
	High:      "!",
	Medium:    "i",
	Low:       "i",
	InfoIcon:  "i",
	Info:      "i",
	SuccessIcon:   "OK",
	ErrorIcon:     "FAIL",
	WarningIcon:   "!",
	QuestionIcon:  "?",
	Scan:      ">",
	Lock:      "[]",
	File:      "[]",
	Folder:    "[]",
	Gear:      "*",
	Rocket:    "->",
	Sparkles:  "*",
	House:     "[]",
	Eye:       "o",
	Stop:      "X",
	Key:       "-",
	Chain:     "=",
	Azath:     "[]",
	Secret:    "=",
	Hood:      "x",
	Sword:     "/",
	Trident:   "Y",
	Scroll:    "~",
	Warren:    "*",
	Moon:      "O",
}

// Default returns the default design system based on terminal capabilities
func Default() *DesignSystem {
	return New(DefaultScheme)
}

// Malazan returns the Malazan-themed design system
func Malazan() *DesignSystem {
	return New(MalazanScheme)
}

// New creates a new design system with the given color scheme
func New(scheme ColorScheme) *DesignSystem {
	caps := detectCapabilities()
	
	// Apply NO_COLOR
	if os.Getenv("NO_COLOR") != "" {
		scheme = NoColorScheme
		caps.HasColor = false
	}
	
	// Force ASCII if terminal doesn't support Unicode
	icons := unicodeIcons
	box := unicodeBox
	if !caps.HasUnicode {
		icons = asciiIcons
		box = asciiBox
	}
	
	ds := &DesignSystem{
		PrimaryColor:   scheme.Primary,
		SuccessColor:   scheme.Success,
		ErrorColor:     scheme.Error,
		WarningColor:   scheme.Warning,
		InfoColor:      scheme.Info,
		NeutralColor:   scheme.Neutral,
		MutedColor:     scheme.Muted,
		DimColor:       scheme.Dim,
		WhiteColor:     "\033[97m",
		BoldStyle:      BoldStyle,
		ItalicStyle:    ItalicStyle,
		UnderlineStyle: UnderlineStyle,
		DimStyleVal:    DimStyle,
		ResetStyle:     ResetStyle,
		Icons:          icons,
		Box:            box,
		Capabilities:   caps,
		Scheme:         scheme.Name,
	}
	
	return ds
}

// WithScheme creates a new design system with a specific scheme name
func WithScheme(name string) *DesignSystem {
	switch strings.ToLower(name) {
	case "malazan":
		return New(MalazanScheme)
	case "minimal":
		return New(MinimalScheme)
	case "none", "nocolor":
		return New(NoColorScheme)
	default:
		return New(DefaultScheme)
	}
}

// Color methods for easy text coloring

func (ds *DesignSystem) Primaryf(format string, args ...interface{}) string {
	return ds.colorize(ds.PrimaryColor, fmt.Sprintf(format, args...))
}

func (ds *DesignSystem) Successf(format string, args ...interface{}) string {
	return ds.colorize(ds.SuccessColor, fmt.Sprintf(format, args...))
}

func (ds *DesignSystem) Errorf(format string, args ...interface{}) string {
	return ds.colorize(ds.ErrorColor, fmt.Sprintf(format, args...))
}

func (ds *DesignSystem) Warningf(format string, args ...interface{}) string {
	return ds.colorize(ds.WarningColor, fmt.Sprintf(format, args...))
}

func (ds *DesignSystem) Infof(format string, args ...interface{}) string {
	return ds.colorize(ds.InfoColor, fmt.Sprintf(format, args...))
}

func (ds *DesignSystem) Mutedf(format string, args ...interface{}) string {
	return ds.colorize(ds.MutedColor, fmt.Sprintf(format, args...))
}

func (ds *DesignSystem) Dimf(format string, args ...interface{}) string {
	return ds.colorize(ds.DimColor, fmt.Sprintf(format, args...))
}

func (ds *DesignSystem) Boldf(format string, args ...interface{}) string {
	return ds.style(ds.BoldStyle, fmt.Sprintf(format, args...))
}

// Direct text coloring (single argument)
func (ds *DesignSystem) Primary(text string) string {
	return ds.colorize(ds.PrimaryColor, text)
}

func (ds *DesignSystem) Success(text string) string {
	return ds.colorize(ds.SuccessColor, text)
}

func (ds *DesignSystem) Error(text string) string {
	return ds.colorize(ds.ErrorColor, text)
}

func (ds *DesignSystem) Warning(text string) string {
	return ds.colorize(ds.WarningColor, text)
}

func (ds *DesignSystem) Info(text string) string {
	return ds.colorize(ds.InfoColor, text)
}

func (ds *DesignSystem) NeutralText(text string) string {
	return ds.colorize(ds.NeutralColor, text)
}

func (ds *DesignSystem) Muted(text string) string {
	return ds.colorize(ds.MutedColor, text)
}

func (ds *DesignSystem) Dim(text string) string {
	return ds.colorize(ds.DimColor, text)
}

func (ds *DesignSystem) DimText(text string) string {
	return ds.colorize(ds.DimColor, text)
}

// Style methods
func (ds *DesignSystem) Bold(text string) string {
	return ds.style(ds.BoldStyle, text)
}

func (ds *DesignSystem) Italic(text string) string {
	return ds.style(ds.ItalicStyle, text)
}

func (ds *DesignSystem) Underline(text string) string {
	return ds.style(ds.UnderlineStyle, text)
}

func (ds *DesignSystem) DimStyleText(text string) string {
	return ds.style(ds.DimStyleVal, text)
}

// Combined styles
func (ds *DesignSystem) PrimaryBold(text string) string {
	return ds.colorize(ds.PrimaryColor, ds.style(ds.BoldStyle, text))
}

func (ds *DesignSystem) SuccessBold(text string) string {
	return ds.colorize(ds.SuccessColor, ds.style(ds.BoldStyle, text))
}

func (ds *DesignSystem) ErrorBold(text string) string {
	return ds.colorize(ds.ErrorColor, ds.style(ds.BoldStyle, text))
}

func (ds *DesignSystem) WarningBold(text string) string {
	return ds.colorize(ds.WarningColor, ds.style(ds.BoldStyle, text))
}

func (ds *DesignSystem) InfoBold(text string) string {
	return ds.colorize(ds.InfoColor, ds.style(ds.BoldStyle, text))
}

// Severity helpers
func (ds *DesignSystem) SeverityIcon(level string) string {
	switch strings.ToLower(level) {
	case "critical":
		return ds.Icons.Critical
	case "high":
		return ds.Icons.High
	case "medium":
		return ds.Icons.Medium
	case "low":
		return ds.Icons.Low
	default:
		return ds.Icons.InfoIcon
	}
}

func (ds *DesignSystem) SeverityColor(level string) Color {
	switch strings.ToLower(level) {
	case "critical":
		return ds.ErrorColor
	case "high":
		return ds.WarningColor
	case "medium":
		return Color("\033[38;5;221m") // Yellow
	case "low":
		return ds.InfoColor
	default:
		return ds.NeutralColor
	}
}

func (ds *DesignSystem) SeverityStyled(level, text string) string {
	color := ds.SeverityColor(level)
	return ds.colorize(color, text)
}

// Colorize applies a specific color to text
func (ds *DesignSystem) Colorize(color Color, text string) string {
	return ds.colorize(color, text)
}

// Reset returns the reset code
func (ds *DesignSystem) Reset() string {
	return string(ds.ResetStyle)
}

// Private helpers
func (ds *DesignSystem) colorize(color Color, text string) string {
	if !ds.Capabilities.HasColor || color == "" {
		return text
	}
	return string(color) + text + string(ds.ResetStyle)
}

func (ds *DesignSystem) style(style Style, text string) string {
	if !ds.Capabilities.HasColor || style == "" {
		return text
	}
	return string(style) + text + string(ds.ResetStyle)
}

// detectCapabilities detects terminal capabilities
func detectCapabilities() Capabilities {
	caps := Capabilities{
		HasColor:    true,
		HasUnicode:  true,
		Has256Color: true,
		HasTrueColor: false,
		Width:       80,
	}
	
	// Check NO_COLOR
	if os.Getenv("NO_COLOR") != "" {
		caps.HasColor = false
		caps.Has256Color = false
		caps.HasUnicode = false
	}
	
	// Check TERM
	term := os.Getenv("TERM")
	if term == "dumb" || term == "" {
		caps.HasColor = false
		caps.Has256Color = false
		caps.HasUnicode = false
	}
	
	// Check for 256 color support
	if strings.Contains(term, "256") {
		caps.Has256Color = true
	}
	
	// Check for true color support
	if os.Getenv("COLORTERM") == "truecolor" {
		caps.HasTrueColor = true
	}
	
	// Check terminal width
	if w := os.Getenv("COLUMNS"); w != "" {
		if width, err := strconv.Atoi(w); err == nil {
			caps.Width = width
		}
	}
	
	// Detect unicode support
	// Most modern terminals support unicode, but we can be conservative
	if os.Getenv("LANG") != "" && !strings.Contains(os.Getenv("LANG"), "UTF-8") {
		// Non-UTF-8 locale might not support unicode
		caps.HasUnicode = false
	}
	
	return caps
}

// StripANSI removes ANSI escape codes from text
func StripANSI(text string) string {
	// Simple regex-free ANSI stripping
	var result strings.Builder
	inEscape := false
	for _, r := range text {
		if r == '\033' {
			inEscape = true
			continue
		}
		if inEscape {
			if r == 'm' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
				inEscape = false
			}
			continue
		}
		result.WriteRune(r)
	}
	return result.String()
}

// VisualLength returns the display length of a string (ignoring ANSI codes)
func VisualLength(text string) int {
	return len(StripANSI(text))
}

// PadRight pads text to a specific visual width
func PadRight(text string, width int) string {
	visLen := VisualLength(text)
	if visLen >= width {
		return text
	}
	return text + strings.Repeat(" ", width-visLen)
}

// PadLeft pads text to a specific visual width
func PadLeft(text string, width int) string {
	visLen := VisualLength(text)
	if visLen >= width {
		return text
	}
	return strings.Repeat(" ", width-visLen) + text
}

// Truncate truncates text to a specific visual width
func Truncate(text string, width int, suffix string) string {
	visLen := VisualLength(text)
	if visLen <= width {
		return text
	}
	
	suffixLen := VisualLength(suffix)
	available := width - suffixLen
	if available < 1 {
		return suffix
	}
	
	// Find position to truncate (respecting ANSI codes)
	var result strings.Builder
	currentVis := 0
	inEscape := false
	for _, r := range text {
		if r == '\033' {
			inEscape = true
			result.WriteRune(r)
			continue
		}
		if inEscape {
			result.WriteRune(r)
			if r == 'm' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
				inEscape = false
			}
			continue
		}
		if currentVis >= available {
			break
		}
		result.WriteRune(r)
		currentVis++
	}
	result.WriteString(suffix)
	return result.String()
}

// Center centers text within a given width
func Center(text string, width int) string {
	visLen := VisualLength(text)
	if visLen >= width {
		return text
	}
	padding := (width - visLen) / 2
	return strings.Repeat(" ", padding) + text + strings.Repeat(" ", width-visLen-padding)
}

// DefaultDesignSystem is the global default instance
var DefaultDesignSystem = Default()

// ResetDefault resets the global design system
func ResetDefault() {
	DefaultDesignSystem = Default()
}
