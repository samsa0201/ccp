package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	colorBlue   = lipgloss.Color("#7aa2f7")
	colorPurple = lipgloss.Color("#bb9af7")
	colorGreen  = lipgloss.Color("#9ece6a")
	colorAmber  = lipgloss.Color("#e0af68")
	colorCyan   = lipgloss.Color("#7dcfff")
	colorRed    = lipgloss.Color("#f7768e")
	colorGray   = lipgloss.Color("#565f89")
	colorFg     = lipgloss.Color("#c0caf5")
	colorFgDim  = lipgloss.Color("#a9b1d6")
	colorBg     = lipgloss.Color("#1a1b26")
	colorBgHL   = lipgloss.Color("#283457")
	colorBorder = lipgloss.Color("#292e42")

	styleTitle = lipgloss.NewStyle().
			Foreground(colorBlue).
			Bold(true)

	styleSubtitle = lipgloss.NewStyle().
			Foreground(colorGray).
			MarginBottom(1)

	styleCursor = lipgloss.NewStyle().
			Foreground(colorBlue)

	styleSelected = lipgloss.NewStyle().
			Background(colorBgHL).
			Foreground(colorFg).
			Bold(true).
			PaddingLeft(1).
			PaddingRight(1).
			BorderLeft(true).
			BorderStyle(lipgloss.ThickBorder()).
			BorderLeftForeground(colorBlue)

	styleNormal = lipgloss.NewStyle().
			Foreground(colorFgDim).
			PaddingLeft(3)

	styleDescription = lipgloss.NewStyle().
				Foreground(colorGray)

	styleSeparator = lipgloss.NewStyle().
			Foreground(colorBorder)

	styleAction = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#73daca"))

	styleHintKey = lipgloss.NewStyle().
			Foreground(colorBlue).
			Background(colorBgHL).
			Padding(0, 1)

	styleHintDesc = lipgloss.NewStyle().
			Foreground(colorGray)

	styleFilterPrompt = lipgloss.NewStyle().
				Foreground(colorBlue)

	styleFilterInput = lipgloss.NewStyle().
				Foreground(colorFg)

	styleError = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	styleWarning = lipgloss.NewStyle().
			Foreground(colorAmber)
)

type badgeKind int

const (
	badgeActive badgeKind = iota
	badgeCustom
	badgeLocal
	badgeWork
)

func badgeStyle(kind badgeKind) lipgloss.Style {
	base := lipgloss.NewStyle().
		Padding(0, 1).
		MarginLeft(1)

	switch kind {
	case badgeActive:
		return base.Foreground(colorGreen).Background(lipgloss.Color("#1a1f36"))
	case badgeCustom:
		return base.Foreground(colorAmber).Background(lipgloss.Color("#1a1f36"))
	case badgeLocal:
		return base.Foreground(colorPurple).Background(lipgloss.Color("#1a1f36"))
	case badgeWork:
		return base.Foreground(colorCyan).Background(lipgloss.Color("#1a1f36"))
	default:
		return base.Foreground(colorGray).Background(lipgloss.Color("#1a1f36"))
	}
}

func getBadge(name string) (string, badgeKind) {
	switch {
	case name == "default":
		return "active", badgeActive
	case name == "work":
		return "work", badgeWork
	case containsAny(name, "local", "ollama", "localhost"):
		return "local", badgeLocal
	default:
		return "custom", badgeCustom
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
