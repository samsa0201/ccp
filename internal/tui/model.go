package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/samsa0201/ccp/internal/config"
)

// Action identifies what the TUI resolved to when it quit: launching a
// profile, or one of the management actions (add/edit/remove/open config).
type Action int

const (
	ActionNone Action = iota
	ActionLaunch
	ActionAdd
	ActionEdit
	ActionRemove
	ActionConfig
)

type item struct {
	name        string
	description string
	isAction    bool
	action      Action
	icon        string
}

type Model struct {
	cfg          *config.Config
	items        []item
	filtered     []int
	cursor       int
	filterInput  textinput.Model
	filtering    bool
	chosen       string
	chosenAction Action
	quitting     bool
	width        int
	height       int
}

// Result is the outcome of a TUI session: the profile the user selected (if
// any) and the action they took.
type Result struct {
	Profile string
	Action  Action
}

func New(cfg *config.Config) Model {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.PromptStyle = styleFilterPrompt
	ti.TextStyle = styleFilterInput

	m := Model{
		cfg:         cfg,
		filterInput: ti,
	}
	m.buildItems()
	return m
}

func (m *Model) buildItems() {
	m.items = nil

	names := config.ProfileNames(m.cfg)
	sort.Strings(names)
	for _, name := range names {
		p := m.cfg.Profiles[name]
		m.items = append(m.items, item{
			name:        name,
			description: p.Description,
		})
	}

	m.items = append(m.items, item{isAction: true, action: ActionAdd, name: "Add new profile", icon: "+"})
	m.items = append(m.items, item{isAction: true, action: ActionEdit, name: "Edit profile", icon: "~"})
	m.items = append(m.items, item{isAction: true, action: ActionRemove, name: "Remove profile", icon: "x"})
	m.items = append(m.items, item{isAction: true, action: ActionConfig, name: "Open config file", icon: "*"})

	m.resetFilter()
}

func (m *Model) resetFilter() {
	m.filtered = make([]int, len(m.items))
	for i := range m.items {
		m.filtered[i] = i
	}
}

func (m *Model) applyFilter(query string) {
	if query == "" {
		m.resetFilter()
		return
	}
	query = strings.ToLower(query)
	m.filtered = nil
	for i, it := range m.items {
		if strings.Contains(strings.ToLower(it.name), query) ||
			strings.Contains(strings.ToLower(it.description), query) {
			m.filtered = append(m.filtered, i)
		}
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.filtering {
			switch {
			case key.Matches(msg, keys.Escape):
				m.filtering = false
				m.filterInput.SetValue("")
				m.resetFilter()
				return m, nil
			case key.Matches(msg, keys.Enter):
				if len(m.filtered) > 0 {
					return m.selectCurrent()
				}
				return m, nil
			}

			var cmd tea.Cmd
			m.filterInput, cmd = m.filterInput.Update(msg)
			m.applyFilter(m.filterInput.Value())
			return m, cmd
		}

		switch {
		case key.Matches(msg, keys.Quit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, keys.Down):
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}
		case key.Matches(msg, keys.Enter):
			if len(m.filtered) > 0 {
				return m.selectCurrent()
			}
		case key.Matches(msg, keys.Filter):
			m.filtering = true
			m.filterInput.Focus()
			return m, textinput.Blink
		}
	}
	return m, nil
}

func (m Model) selectCurrent() (tea.Model, tea.Cmd) {
	idx := m.filtered[m.cursor]
	it := m.items[idx]

	if it.isAction {
		m.chosenAction = it.action
	} else {
		m.chosen = it.name
		m.chosenAction = ActionLaunch
	}
	return m, tea.Quit
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(styleCursor.Render("  ⬡ "))
	b.WriteString(styleTitle.Render("Claude Code Profiles"))
	b.WriteString("\n")
	b.WriteString("    " + styleSubtitle.Render("Select a profile to launch Claude Code"))
	b.WriteString("\n\n")

	sep := styleSeparator.Render("  " + strings.Repeat("─", 44))

	profileItems := []int{}
	actionItems := []int{}
	for _, fi := range m.filtered {
		if m.items[fi].isAction {
			actionItems = append(actionItems, fi)
		} else {
			profileItems = append(profileItems, fi)
		}
	}

	cursorPos := 0
	for _, fi := range profileItems {
		it := m.items[fi]
		isSelected := cursorPos == m.cursor

		badgeText, badgeKd := getBadge(it.name)
		badge := badgeStyle(badgeKd).Render(badgeText)

		if isSelected {
			line := styleSelected.Render(fmt.Sprintf("❯ %-16s", it.name))
			desc := styleDescription.Render(it.description)
			b.WriteString(fmt.Sprintf("  %s %s %s\n", line, desc, badge))
		} else {
			line := styleNormal.Render(fmt.Sprintf("  %-16s", it.name))
			desc := styleDescription.Render(it.description)
			b.WriteString(fmt.Sprintf("  %s %s %s\n", line, desc, badge))
		}
		cursorPos++
	}

	if len(profileItems) > 0 && len(actionItems) > 0 {
		b.WriteString(sep + "\n")
	}

	for _, fi := range actionItems {
		it := m.items[fi]
		isSelected := cursorPos == m.cursor

		var iconStyle lipgloss.Style
		switch it.action {
		case ActionAdd:
			iconStyle = lipgloss.NewStyle().Foreground(colorGreen)
		case ActionEdit:
			iconStyle = lipgloss.NewStyle().Foreground(colorAmber)
		case ActionRemove:
			iconStyle = lipgloss.NewStyle().Foreground(colorRed)
		default:
			iconStyle = lipgloss.NewStyle().Foreground(colorGray)
		}

		icon := iconStyle.Render(it.icon)
		if isSelected {
			cursor := styleCursor.Render("❯")
			name := styleAction.Bold(true).Render(it.name)
			b.WriteString(fmt.Sprintf("    %s %s %s\n", cursor, icon, name))
		} else {
			name := styleAction.Render(it.name)
			b.WriteString(fmt.Sprintf("      %s %s\n", icon, name))
		}
		cursorPos++
	}

	b.WriteString("\n")

	if m.filtering {
		b.WriteString("  " + m.filterInput.View() + "\n\n")
	}

	hints := []string{
		styleHintKey.Render("↑↓") + " " + styleHintDesc.Render("navigate"),
		styleHintKey.Render("enter") + " " + styleHintDesc.Render("select"),
		styleHintKey.Render("/") + " " + styleHintDesc.Render("filter"),
		styleHintKey.Render("q") + " " + styleHintDesc.Render("quit"),
	}
	b.WriteString("  " + strings.Join(hints, "  "))
	b.WriteString("\n")

	return b.String()
}

func (m Model) GetResult() Result {
	return Result{
		Profile: m.chosen,
		Action:  m.chosenAction,
	}
}

// Run starts the TUI program and blocks until the user quits, returning the
// selected profile/action as a Result.
func Run(cfg *config.Config) (Result, error) {
	m := New(cfg)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return Result{}, fmt.Errorf("TUI error: %w", err)
	}
	return finalModel.(Model).GetResult(), nil
}
