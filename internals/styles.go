package internals

import (
	"github.com/charmbracelet/lipgloss"
)

// Catppuccin Mocha Theme Color Palette
// Official colors from https://github.com/catppuccin/catppuccin
var (
	// Base colors
	base   = lipgloss.Color("#1e1e2e") // Dark background
	mantle = lipgloss.Color("#181825") // Darker background
	crust  = lipgloss.Color("#11111b") // Darkest background

	// Surface colors
	surface0 = lipgloss.Color("#313244") // Elevated surface
	surface1 = lipgloss.Color("#45475a") // More elevated
	surface2 = lipgloss.Color("#585b70") // Even more elevated

	// Overlay colors
	overlay0 = lipgloss.Color("#6c7086") // Muted foreground
	overlay1 = lipgloss.Color("#7f849c") // Less muted
	overlay2 = lipgloss.Color("#9399b2") // Even less muted

	// Text colors
	subtext0 = lipgloss.Color("#a6adc8") // Dimmed text
	subtext1 = lipgloss.Color("#bac2de") // Slightly dimmed text
	text     = lipgloss.Color("#cdd6f4") // Normal text

	// Accent colors - Catppuccin rainbow
	rosewater = lipgloss.Color("#f5e0dc")
	flamingo  = lipgloss.Color("#f2cdcd")
	pink      = lipgloss.Color("#f5c2e7")
	mauve     = lipgloss.Color("#cba6f7") // Purple
	red       = lipgloss.Color("#f38ba8")
	maroon    = lipgloss.Color("#eba0ac")
	peach     = lipgloss.Color("#fab387") // Orange
	yellow    = lipgloss.Color("#f9e2af")
	green     = lipgloss.Color("#a6e3a1")
	teal      = lipgloss.Color("#94e2d5")
	sky       = lipgloss.Color("#89dceb")
	sapphire  = lipgloss.Color("#74c7ec")
	blue      = lipgloss.Color("#89b4fa")
	lavender  = lipgloss.Color("#b4befe")

	// Semantic colors
	success    = green
	warning    = peach
	errorColor = red
)

// Base Styles
var (
	ThickBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.ThickBorder()).
				BorderForeground(mauve)

	// Double line border
	DoubleBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.DoubleBorder()).
				BorderForeground(lavender)

	// Rounded corners
	RoundedBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(blue)

	// Normal/thin border
	NormalBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(surface2)

	// Hidden border (only top)
	TopBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), true, false, false, false).
			BorderForeground(mauve)

	// Hidden border (only bottom)
	BottomBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder(), false, false, true, false).
				BorderForeground(blue)

	// Hidden border (only left)
	LeftBorderStyle = lipgloss.NewStyle().
			BorderLeft(true).
			BorderStyle(lipgloss.ThickBorder()).
			BorderForeground(green)

	// Hidden border (only right)
	RightBorderStyle = lipgloss.NewStyle().
				BorderRight(true).
				BorderStyle(lipgloss.NormalBorder()).
				BorderForeground(peach)

	// Accent box with shadow effect
	ShadowBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(surface2).
				Background(mantle).
				Foreground(text)

	// Highlighted/focused border
	FocusedBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.ThickBorder()).
				BorderForeground(lavender).
				Bold(true)

	// Dimmed/inactive border
	DimmedBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(overlay0)
	// Document base style - dark background with light text
	BaseStyle = lipgloss.NewStyle().
			Foreground(text).
			Background(base).Padding()

	// Title style - bold, centered, with lavender accent
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(crust).
			Background(lavender).
			Padding(1, 4).
			Align(lipgloss.Center).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(mauve)

	// Header style - medium emphasis with mauve
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lavender).
			Background(surface0).
			Padding(0, 2).
			MarginTop(1).
			MarginBottom(1).
			Border(lipgloss.RoundedBorder(), false, false, true, false).
			BorderForeground(mauve)

	// Body text style
	TextStyle = lipgloss.NewStyle().
			Foreground(text).
			Padding(0, 2)

	// Highlighted text / code block
	CodeStyle = lipgloss.NewStyle().
			Foreground(blue).
			Background(surface0).
			Padding(1, 2).
			Border(lipgloss.NormalBorder()).
			BorderForeground(surface2)

	// Quote style
	QuoteStyle = lipgloss.NewStyle().
			Foreground(subtext1).
			Italic(true).
			BorderLeft(true).
			BorderStyle(lipgloss.ThickBorder()).
			BorderForeground(mauve).
			PaddingLeft(2).
			MarginLeft(2)

	// Button/Action style
	ButtonStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(base).
			Background(mauve).
			Padding(0, 3).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lavender)

	// Card/Panel style
	CardStyle = lipgloss.NewStyle().
			Foreground(text).
			Background(mantle).
			Padding(1, 2).
			Margin(1).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(surface2)

	// Success message
	SuccessStyle = lipgloss.NewStyle().
			Foreground(success).
			Bold(true).
			Padding(0, 1)

	// Warning message
	WarningStyle = lipgloss.NewStyle().
			Foreground(warning).
			Bold(true).
			Padding(0, 1)

	// Error message
	ErrorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true).
			Padding(0, 1)

	// Additional useful styles

	// Link style - sky blue for links
	LinkStyle = lipgloss.NewStyle().
			Foreground(sky).
			Underline(true)

	// Dimmed/subtle text
	DimStyle = lipgloss.NewStyle().
			Foreground(overlay0)

	// Highlighted/selected item
	SelectedStyle = lipgloss.NewStyle().
			Foreground(base).
			Background(mauve).
			Bold(true)

	// List item style
	ListItemStyle = lipgloss.NewStyle().
			Foreground(text).
			PaddingLeft(2)

	// Active/focused border
	ActiveBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lavender)

	// Inactive/unfocused border
	InactiveBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(surface1)
)

// Helper function to create a styled box with title
func StyledBox(title, content string) string {
	titleBar := lipgloss.NewStyle().
		Foreground(base).
		Background(blue).
		Padding(0, 1).
		Render(title)

	contentBox := lipgloss.NewStyle().
		Foreground(text).
		Background(mantle).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(surface2).
		Render(content)

	return lipgloss.JoinVertical(lipgloss.Left, titleBar, contentBox)
}

// Color scheme reference for easy access
var ColorScheme = map[string]lipgloss.Color{
	"base":      base,
	"mantle":    mantle,
	"crust":     crust,
	"surface0":  surface0,
	"surface1":  surface1,
	"surface2":  surface2,
	"overlay0":  overlay0,
	"overlay1":  overlay1,
	"overlay2":  overlay2,
	"subtext0":  subtext0,
	"subtext1":  subtext1,
	"text":      text,
	"rosewater": rosewater,
	"flamingo":  flamingo,
	"pink":      pink,
	"mauve":     mauve,
	"red":       red,
	"maroon":    maroon,
	"peach":     peach,
	"yellow":    yellow,
	"green":     green,
	"teal":      teal,
	"sky":       sky,
	"sapphire":  sapphire,
	"blue":      blue,
	"lavender":  lavender,
}
