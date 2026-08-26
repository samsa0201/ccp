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

// screen is the current view of the TUI.
type screen int

const (
	screenMain          screen = iota
	screenSelectProfile        // picking a profile for edit/remove
	screenAddForm              // filling the add-profile form
	screenConfirmRemove        // y/n confirmation for remove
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

	// State machine
	screen        screen
	pendingAction Action // action awaiting profile selection (Edit/Remove)
	confirmName   string // profile being confirmed for removal
	formFields    []textinput.Model
	formCursor    int
	formError     string
	// Form result set when the user submits the add form.
	formResultProfile config.Profile
}

// Result is the outcome of a TUI session: the profile the user selected (if
// any) and the action they took. For add it also carries the parsed profile.
type Result struct {
	Profile string
	Action  Action

	// Add form result.
	AddProfile config.Profile
}

// New builds the TUI. When initialName is non-empty the add form is opened
// immediately with the Name field pre-filled (used by `ccp add <name>`).
func New(cfg *config.Config, initialName string) Model {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.PromptStyle = styleFilterPrompt
	ti.TextStyle = styleFilterInput

	m := Model{
		cfg:         cfg,
		filterInput: ti,
	}
	m.buildItems()

	if initialName != "" {
		m.screen = screenAddForm
		m.formFields = m.newFormFields()
		m.formFields[0].SetValue(initialName)
		m.formFields[0].CursorEnd()
	}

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

// profileItems returns the filtered indices that are actual profiles (not
// actions).
func (m *Model) profileItems() []int {
	var out []int
	for _, fi := range m.filtered {
		if !m.items[fi].isAction {
			out = append(out, fi)
		}
	}
	return out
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
		switch m.screen {
		case screenMain:
			return m.updateMain(msg)
		case screenSelectProfile:
			return m.updateSelectProfile(msg)
		case screenAddForm:
			return m.updateAddForm(msg)
		case screenConfirmRemove:
			return m.updateConfirmRemove(msg)
		}
	}
	return m, nil
}

// updateMain handles keys on the main list screen.
func (m Model) updateMain(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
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
	return m, nil
}

// selectCurrent resolves the current selection on the main screen: launching
// a profile, or entering the appropriate sub-screen for an action.
func (m Model) selectCurrent() (tea.Model, tea.Cmd) {
	idx := m.filtered[m.cursor]
	it := m.items[idx]

	if !it.isAction {
		m.chosen = it.name
		m.chosenAction = ActionLaunch
		return m, tea.Quit
	}

	switch it.action {
	case ActionAdd:
		m.screen = screenAddForm
		m.formFields = m.newFormFields()
		m.formCursor = 0
		m.formError = ""
		return m, nil
	case ActionEdit, ActionRemove:
		m.screen = screenSelectProfile
		m.pendingAction = it.action
		m.cursor = 0
		return m, nil
	case ActionConfig:
		m.chosenAction = ActionConfig
		return m, tea.Quit
	}
	return m, nil
}

// updateSelectProfile handles the sub-list for choosing a profile to edit or
// remove.
func (m Model) updateSelectProfile(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	profiles := m.profileItems()
	switch {
	case key.Matches(msg, keys.Escape):
		m.screen = screenMain
		m.pendingAction = ActionNone
		return m, nil
	case key.Matches(msg, keys.Up):
		if m.cursor > 0 {
			m.cursor--
		}
	case key.Matches(msg, keys.Down):
		if m.cursor < len(profiles)-1 {
			m.cursor++
		}
	case key.Matches(msg, keys.Enter):
		if len(profiles) == 0 {
			return m, nil
		}
		idx := profiles[m.cursor]
		name := m.items[idx].name
		if m.pendingAction == ActionEdit {
			m.chosen = name
			m.chosenAction = ActionEdit
			return m, tea.Quit
		}
		if m.pendingAction == ActionRemove {
			m.screen = screenConfirmRemove
			m.confirmName = name
			return m, nil
		}
	}
	return m, nil
}

// newFormFields creates textinput models for the add-profile form.
func (m Model) newFormFields() []textinput.Model {
	fields := make([]textinput.Model, len(addFormFields))
	for i, f := range addFormFields {
		ti := textinput.New()
		ti.Prompt = ""
		if f.required {
			ti.Placeholder = "required"
		}
		ti.Width = 40
		fields[i] = ti
	}
	fields[0].Focus()
	return fields
}

// updateAddForm handles keys on the add-profile form screen.
func (m Model) updateAddForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Escape):
		m.screen = screenMain
		m.formFields = nil
		m.formError = ""
		return m, nil
	case key.Matches(msg, keys.Submit):
		// Submit the form.
		values := make([]string, len(m.formFields))
		for i, f := range m.formFields {
			values[i] = f.Value()
		}
		name, p, err := parseAddForm(values)
		if err != nil {
			m.formError = err.Error()
			return m, nil
		}
		m.formResultProfile = p
		m.chosen = name
		m.chosenAction = ActionAdd
		return m, tea.Quit
	case key.Matches(msg, keys.NextField):
		// Move to next field (skip last).
		if m.formCursor < len(m.formFields)-1 {
			m.formFields[m.formCursor].Blur()
			m.formCursor++
			m.formFields[m.formCursor].Focus()
			return m, nil
		}
		return m, nil
	case key.Matches(msg, keys.PrevField):
		if m.formCursor > 0 {
			m.formFields[m.formCursor].Blur()
			m.formCursor--
			m.formFields[m.formCursor].Focus()
			return m, nil
		}
		return m, nil
	}

	// Let the focused field consume the key.
	var cmd tea.Cmd
	m.formFields[m.formCursor], cmd = m.formFields[m.formCursor].Update(msg)
	return m, cmd
}

// updateConfirmRemove handles the y/n removal confirmation.
func (m Model) updateConfirmRemove(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Confirm):
		m.chosen = m.confirmName
		m.chosenAction = ActionRemove
		return m, tea.Quit
	case key.Matches(msg, keys.Cancel):
		m.screen = screenSelectProfile
		m.confirmName = ""
		return m, nil
	case key.Matches(msg, keys.Escape):
		m.screen = screenSelectProfile
		m.confirmName = ""
		return m, nil
	}
	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	switch m.screen {
	case screenAddForm:
		return m.viewAddForm()
	case screenConfirmRemove:
		return m.viewConfirmRemove()
	case screenSelectProfile:
		return m.viewSelectProfile()
	default:
		return m.viewMain()
	}
}

func (m Model) viewMain() string {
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

func (m Model) viewSelectProfile() string {
	var b strings.Builder

	var title string
	if m.pendingAction == ActionRemove {
		title = "Select a profile to remove"
	} else {
		title = "Select a profile to edit"
	}

	b.WriteString("\n")
	b.WriteString(styleCursor.Render("  ⬡ "))
	b.WriteString(styleTitle.Render(title))
	b.WriteString("\n\n")

	profiles := m.profileItems()
	cursorPos := 0
	for _, fi := range profiles {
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

	b.WriteString("\n")
	hints := []string{
		styleHintKey.Render("↑↓") + " " + styleHintDesc.Render("navigate"),
		styleHintKey.Render("enter") + " " + styleHintDesc.Render("select"),
		styleHintKey.Render("esc") + " " + styleHintDesc.Render("back"),
	}
	b.WriteString("  " + strings.Join(hints, "  "))
	b.WriteString("\n")

	return b.String()
}

func (m Model) viewAddForm() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(styleCursor.Render("  ⬡ "))
	b.WriteString(styleTitle.Render("Add new profile"))
	b.WriteString("\n\n")

	for i, f := range m.formFields {
		label := styleDescription.Render(addFormFields[i].label)
		if addFormFields[i].required {
			label = styleHintKey.Render("*") + " " + label
		}
		if i == m.formCursor {
			label = styleCursor.Render("❯ ") + label
		} else {
			label = "  " + label
		}
		b.WriteString("  " + label + "\n")
		b.WriteString("    " + f.View() + "\n\n")
	}

	if m.formError != "" {
		b.WriteString(styleError.Render("  ⚠ "+m.formError) + "\n\n")
	}

	hints := []string{
		styleHintKey.Render("tab") + " " + styleHintDesc.Render("next"),
		styleHintKey.Render("shift+tab") + " " + styleHintDesc.Render("prev"),
		styleHintKey.Render("enter") + " " + styleHintDesc.Render("submit"),
		styleHintKey.Render("esc") + " " + styleHintDesc.Render("cancel"),
	}
	b.WriteString("  " + strings.Join(hints, "  "))
	b.WriteString("\n")

	return b.String()
}

func (m Model) viewConfirmRemove() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(styleCursor.Render("  ⬡ "))
	b.WriteString(styleTitle.Render("Remove profile"))
	b.WriteString("\n\n")

	b.WriteString(styleWarning.Render("  Are you sure you want to remove profile ") +
		styleSelected.Render(m.confirmName) + styleWarning.Render("?"))
	b.WriteString("\n\n")

	hints := []string{
		styleHintKey.Render("y") + " " + styleHintDesc.Render("yes, remove"),
		styleHintKey.Render("n") + " " + styleHintDesc.Render("no"),
		styleHintKey.Render("esc") + " " + styleHintDesc.Render("back"),
	}
	b.WriteString("  " + strings.Join(hints, "  "))
	b.WriteString("\n")

	return b.String()
}

func (m Model) GetResult() Result {
	return Result{
		Profile:    m.chosen,
		Action:     m.chosenAction,
		AddProfile: m.formResultProfile,
	}
}

// Run starts the TUI program and blocks until the user quits, returning the
// selected profile/action as a Result.
func Run(cfg *config.Config) (Result, error) {
	return RunWithName(cfg, "")
}

// RunWithName starts the TUI with the add form open and the given name
// pre-filled. See New.
func RunWithName(cfg *config.Config, initialName string) (Result, error) {
	m := New(cfg, initialName)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return Result{}, fmt.Errorf("TUI error: %w", err)
	}
	return finalModel.(Model).GetResult(), nil
}
