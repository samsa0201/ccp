package tui

import (
	"strings"

	"github.com/samsa0201/ccp/internal/config"
)

// formField describes one field of the add-profile form.
type formField struct {
	label    string
	key      string // env key it writes, or "" for profile fields
	required bool
}

// addFormFields is the ordered list of fields in the add-profile form.
var addFormFields = []formField{
	{label: "Name", required: true},
	{label: "Description"},
	{label: "Base URL (ANTHROPIC_BASE_URL)", required: true},
	{label: "API Key (ANTHROPIC_API_KEY)", required: true},
	{label: "Model (ANTHROPIC_MODEL)"},
	{label: "Opus model (ANTHROPIC_DEFAULT_OPUS_MODEL)"},
	{label: "Sonnet model (ANTHROPIC_DEFAULT_SONNET_MODEL)"},
	{label: "Haiku model (ANTHROPIC_DEFAULT_HAIKU_MODEL)"},
	{label: "Flags (space-separated, e.g. --effort high)"},
	{label: "Working dir"},
}

// parseAddForm converts form field values into a config.Profile. It validates
// required fields (name, base URL, API key) and returns an error if any is
// empty. Empty optional fields are omitted.
func parseAddForm(values []string) (name string, p config.Profile, err error) {
	if len(values) != len(addFormFields) {
		return "", config.Profile{}, errFormLength
	}

	name = strings.TrimSpace(values[0])
	if name == "" {
		return "", config.Profile{}, errRequired("name")
	}
	if err := config.ValidateProfileName(name); err != nil {
		return "", config.Profile{}, err
	}

	env := map[string]string{}
	setEnv := func(key, val string) {
		if v := strings.TrimSpace(val); v != "" {
			env[key] = v
		}
	}

	// Field 2: description
	desc := strings.TrimSpace(values[1])

	// Fields 3,4: required base URL + API key
	baseURL := strings.TrimSpace(values[2])
	if baseURL == "" {
		return "", config.Profile{}, errRequired("base URL")
	}
	setEnv("ANTHROPIC_BASE_URL", baseURL)

	apiKey := strings.TrimSpace(values[3])
	if apiKey == "" {
		return "", config.Profile{}, errRequired("API key")
	}
	setEnv("ANTHROPIC_API_KEY", apiKey)

	// Field 5: model
	setEnv("ANTHROPIC_MODEL", values[4])

	// Fields 6-8: tier models (default to main model if main is set)
	mainModel := strings.TrimSpace(values[4])
	tiers := []struct {
		key string
		val string
	}{
		{"ANTHROPIC_DEFAULT_OPUS_MODEL", values[5]},
		{"ANTHROPIC_DEFAULT_SONNET_MODEL", values[6]},
		{"ANTHROPIC_DEFAULT_HAIKU_MODEL", values[7]},
	}
	for _, t := range tiers {
		if v := strings.TrimSpace(t.val); v != "" {
			setEnv(t.key, v)
		} else if mainModel != "" {
			setEnv(t.key, mainModel)
		}
	}

	// Field 9: flags (space-separated)
	var flags []string
	if f := strings.TrimSpace(values[8]); f != "" {
		flags = strings.Fields(f)
	}

	// Field 10: working dir
	workDir := strings.TrimSpace(values[9])

	p = config.Profile{
		Description: desc,
		WorkingDir:  workDir,
	}
	if len(env) > 0 {
		p.Env = env
	}
	if len(flags) > 0 {
		p.Flags = flags
	}
	return name, p, nil
}

type errRequired string

func (e errRequired) Error() string { return "field " + string(e) + " is required" }

var errFormLength = errRequired("form length")
