package tui

import (
	"testing"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/samsa0201/ccp/internal/config"
)

// testModel builds a Model from a small in-memory config (no filesystem).
func testModel(t *testing.T) *Model {
	t.Helper()
	cfg := &config.Config{
		Profiles: map[string]config.Profile{
			"default": {Description: "Default profile"},
			"work":    {Description: "Work profile"},
			"myproj":  {Description: "Project profile"},
		},
	}
	m := New(cfg, "")
	return &m
}

func TestBuildItems_OrderAndActions(t *testing.T) {
	m := testModel(t)
	if len(m.items) != 7 { // 3 profiles + 4 actions
		t.Fatalf("len(items) = %d, want 7", len(m.items))
	}
	// First three are profiles (sorted by name).
	want := []string{"default", "myproj", "work"}
	for i, w := range want {
		if m.items[i].name != w || m.items[i].isAction {
			t.Errorf("items[%d] = %q (action=%v), want profile %q", i, m.items[i].name, m.items[i].isAction, w)
		}
	}
	// Last four are actions.
	for i := 3; i < len(m.items); i++ {
		if !m.items[i].isAction {
			t.Errorf("items[%d] should be an action", i)
		}
	}
}

func TestApplyFilter(t *testing.T) {
	m := testModel(t)
	m.applyFilter("work")
	// Only the "work" profile matches; no action item matches "work".
	if len(m.filtered) != 1 || m.items[m.filtered[0]].name != "work" {
		t.Fatalf("filtered = %v, want [work]", m.filtered)
	}
	m.applyFilter("") // clears
	if len(m.filtered) != len(m.items) {
		t.Fatalf("after clearing, filtered len = %d, want %d", len(m.filtered), len(m.items))
	}
}

func TestProfileItems_ExcludesActions(t *testing.T) {
	m := testModel(t)
	// Filter to nothing, then profileItems should be empty.
	m.applyFilter("zzz")
	if got := m.profileItems(); len(got) != 0 {
		t.Fatalf("profileItems = %v, want empty", got)
	}
	m.applyFilter("")
	if got := m.profileItems(); len(got) != 3 {
		t.Fatalf("profileItems = %v, want 3", got)
	}
}

// keyMsg is a tiny helper to synthesize a key press.
func keyMsg(keyStr string) tea.KeyMsg {
	var kt tea.KeyType
	var runes []rune
	switch keyStr {
	case "enter":
		kt = tea.KeyEnter
	case "tab":
		kt = tea.KeyTab
	case "shift+tab":
		kt = tea.KeyShiftTab
	case "esc":
		kt = tea.KeyEscape
	default:
		kt = tea.KeyRunes
		runes = []rune(keyStr)
	}
	return tea.KeyMsg{Type: kt, Runes: runes}
}

func TestSelectCurrent_Launch(t *testing.T) {
	m := testModel(t)
	// Cursor starts at 0 = "default".
	m.cursor = 0
	updated, _ := m.selectCurrent()
	model := updated.(Model)
	if model.chosen != "default" || model.chosenAction != ActionLaunch {
		t.Fatalf("chosen = %q action = %v, want default/ActionLaunch", model.chosen, model.chosenAction)
	}
}

func TestSelectCurrent_AddEntersForm(t *testing.T) {
	m := testModel(t)
	// Action item "Add new profile" is index 3 (after 3 profiles).
	m.cursor = 3
	updated, _ := m.selectCurrent()
	model := updated.(Model)
	if model.screen != screenAddForm {
		t.Fatalf("screen = %v, want screenAddForm", model.screen)
	}
	if len(model.formFields) != len(addFormFields) {
		t.Fatalf("formFields = %d, want %d", len(model.formFields), len(addFormFields))
	}
}

func TestSelectCurrent_EditAndRemoveEnterSelect(t *testing.T) {
	m := testModel(t)
	m.cursor = 4 // "Edit profile"
	updated, _ := m.selectCurrent()
	model := updated.(Model)
	if model.screen != screenSelectProfile || model.pendingAction != ActionEdit {
		t.Fatalf("screen = %v pendingAction = %v, want screenSelectProfile/ActionEdit", model.screen, model.pendingAction)
	}

	m2 := testModel(t)
	m2.cursor = 5 // "Remove profile"
	updated2, _ := m2.selectCurrent()
	model2 := updated2.(Model)
	if model2.screen != screenSelectProfile || model2.pendingAction != ActionRemove {
		t.Fatalf("screen = %v pendingAction = %v, want screenSelectProfile/ActionRemove", model2.screen, model2.pendingAction)
	}
}

func TestSelectCurrent_ConfigQuits(t *testing.T) {
	m := testModel(t)
	m.cursor = 6 // "Open config file"
	updated, cmd := m.selectCurrent()
	model := updated.(Model)
	if model.chosenAction != ActionConfig {
		t.Fatalf("chosenAction = %v, want ActionConfig", model.chosenAction)
	}
	if cmd == nil {
		t.Fatal("expected tea.Quit cmd for config")
	}
}

func TestUpdateSelectProfile_EditQuitsWithTarget(t *testing.T) {
	m := testModel(t)
	m.cursor = 4 // "Edit profile"
	updated, _ := m.selectCurrent()
	model := updated.(Model)
	// First profile is "default" at cursor 0.
	updated2, cmd := model.updateSelectProfile(keyMsg("enter"))
	m2 := updated2.(Model)
	if m2.chosen != "default" || m2.chosenAction != ActionEdit {
		t.Fatalf("chosen = %q action = %v, want default/ActionEdit", m2.chosen, m2.chosenAction)
	}
	if cmd == nil {
		t.Fatal("expected quit cmd for edit")
	}
}

func TestUpdateSelectProfile_RemoveGoesToConfirm(t *testing.T) {
	m := testModel(t)
	m.cursor = 5 // "Remove profile"
	updated, _ := m.selectCurrent()
	model := updated.(Model)
	// Move cursor to the second profile ("myproj") before entering.
	model.cursor = 1
	updated2, _ := model.updateSelectProfile(keyMsg("enter"))
	m2 := updated2.(Model)
	if m2.screen != screenConfirmRemove || m2.confirmName != "myproj" {
		t.Fatalf("screen = %v confirmName = %q, want screenConfirmRemove/myproj", m2.screen, m2.confirmName)
	}
}

func TestUpdateConfirmRemove_YesRemoves(t *testing.T) {
	m := testModel(t)
	m.confirmName = "myproj"
	updated, cmd := m.updateConfirmRemove(keyMsg("y"))
	m2 := updated.(Model)
	if m2.chosen != "myproj" || m2.chosenAction != ActionRemove {
		t.Fatalf("chosen = %q action = %v, want myproj/ActionRemove", m2.chosen, m2.chosenAction)
	}
	if cmd == nil {
		t.Fatal("expected quit cmd for confirm")
	}
}

func TestUpdateConfirmRemove_NoReturnsToSelect(t *testing.T) {
	m := testModel(t)
	m.confirmName = "myproj"
	updated, _ := m.updateConfirmRemove(keyMsg("n"))
	m2 := updated.(Model)
	if m2.screen != screenSelectProfile {
		t.Fatalf("screen = %v, want screenSelectProfile", m2.screen)
	}
	if m2.confirmName != "" {
		t.Fatalf("confirmName = %q, want cleared", m2.confirmName)
	}
}

func TestUpdateAddForm_SubmitValid(t *testing.T) {
	m := testModel(t)
	m.screen = screenAddForm
	m.formFields = m.newFormFields()
	// Fill the required fields.
	values := values(nil) // defaults with name/base/key filled
	for i, v := range values {
		m.formFields[i].SetValue(v)
	}
	updated, cmd := m.updateAddForm(keyMsg("enter"))
	m2 := updated.(Model)
	if m2.chosenAction != ActionAdd || m2.chosen != "myprofile" {
		t.Fatalf("chosenAction = %v chosen = %q, want ActionAdd/myprofile", m2.chosenAction, m2.chosen)
	}
	if cmd == nil {
		t.Fatal("expected quit cmd for add submit")
	}
	if m2.formResultProfile.Env["ANTHROPIC_BASE_URL"] != "http://localhost:20127/v1" {
		t.Errorf("formResultProfile base URL = %q", m2.formResultProfile.Env["ANTHROPIC_BASE_URL"])
	}
}

func TestUpdateAddForm_SubmitInvalidShowsError(t *testing.T) {
	m := testModel(t)
	m.screen = screenAddForm
	m.formFields = m.newFormFields()
	// Missing required name.
	values := values(nil)
	values[0] = ""
	for i, v := range values {
		m.formFields[i].SetValue(v)
	}
	updated, cmd := m.updateAddForm(keyMsg("enter"))
	m2 := updated.(Model)
	if cmd != nil {
		t.Fatal("expected no quit cmd on validation error")
	}
	if m2.formError == "" {
		t.Fatal("expected formError to be set")
	}
	if m2.screen != screenAddForm {
		t.Fatalf("screen = %v, want screenAddForm (stay on form)", m2.screen)
	}
}

func TestUpdateAddForm_EscapeReturnsToMain(t *testing.T) {
	m := testModel(t)
	m.screen = screenAddForm
	m.formFields = m.newFormFields()
	updated, _ := m.updateAddForm(keyMsg("esc"))
	m2 := updated.(Model)
	if m2.screen != screenMain {
		t.Fatalf("screen = %v, want screenMain", m2.screen)
	}
	if m2.formFields != nil {
		t.Fatal("formFields should be cleared on escape")
	}
}

func TestUpdateAddForm_FieldNavigation(t *testing.T) {
	m := testModel(t)
	m.screen = screenAddForm
	m.formFields = m.newFormFields()

	// Tab moves forward.
	updated, _ := m.updateAddForm(keyMsg("tab"))
	m2 := updated.(Model)
	if m2.formCursor != 1 {
		t.Fatalf("formCursor after tab = %d, want 1", m2.formCursor)
	}

	// Shift+tab moves back.
	updated2, _ := m2.updateAddForm(keyMsg("shift+tab"))
	m3 := updated2.(Model)
	if m3.formCursor != 0 {
		t.Fatalf("formCursor after shift+tab = %d, want 0", m3.formCursor)
	}

	// Tab on last field should stay.
	m3.formCursor = len(m3.formFields) - 1
	updated3, _ := m3.updateAddForm(keyMsg("tab"))
	m4 := updated3.(Model)
	if m4.formCursor != len(m3.formFields)-1 {
		t.Fatalf("formCursor on last field = %d, want %d", m4.formCursor, len(m3.formFields)-1)
	}
}

// Verify the keys map wires the bindings the state machine relies on.
func TestKeyBindings_Exist(t *testing.T) {
	if !key.Matches(tea.KeyMsg{Type: tea.KeyTab}, keys.NextField) {
		t.Error("tab should match keys.NextField")
	}
	if !key.Matches(tea.KeyMsg{Type: tea.KeyShiftTab}, keys.PrevField) {
		t.Error("shift+tab should match keys.PrevField")
	}
	if !key.Matches(tea.KeyMsg{Type: tea.KeyEnter}, keys.Submit) {
		t.Error("enter should match keys.Submit")
	}
	if !key.Matches(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")}, keys.Confirm) {
		t.Error("y should match keys.Confirm")
	}
	if !key.Matches(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")}, keys.Cancel) {
		t.Error("n should match keys.Cancel")
	}
}
