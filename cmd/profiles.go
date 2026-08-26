package cmd

import (
	"fmt"
	"os"

	"github.com/samsa0201/ccp/internal/config"
)

// saveNewProfile writes a profile created by the TUI add form. The name was
// already validated and the profile parsed by the form, so no prompting is
// needed here.
func saveNewProfile(cfg *config.Config, name string, p config.Profile) error {
	if name == "" {
		return fmt.Errorf("internal error: add form returned empty name")
	}
	if err := cfg.AddProfile(name, p); err != nil {
		return err
	}
	if err := config.Save(cfg); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Profile %q added.\n", name)
	return nil
}

// editProfile opens the profile in $EDITOR (blocking, outside the TUI) and
// applies the result. The caller reloads the config afterwards.
func editProfile(cfg *config.Config, name string) error {
	p, ok := cfg.Profiles[name]
	if !ok {
		return fmt.Errorf("profile %q not found", name)
	}

	tmpFile, err := config.WriteProfileToTemp(name, p)
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	defer os.Remove(tmpFile)

	if err := config.OpenInEditor(tmpFile); err != nil {
		return fmt.Errorf("editor: %w", err)
	}

	editedName, editedProfile, err := config.ReadProfileFromFile(tmpFile)
	if err != nil {
		return fmt.Errorf("reading edited profile: %w", err)
	}

	if err := config.ValidateProfileName(editedName); err != nil {
		return err
	}

	delete(cfg.Profiles, name)
	cfg.Profiles[editedName] = editedProfile

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Profile %q updated.\n", editedName)
	return nil
}

// removeProfile deletes a profile already confirmed by the TUI.
func removeProfile(cfg *config.Config, name string) error {
	if err := cfg.RemoveProfile(name); err != nil {
		return err
	}
	if err := config.Save(cfg); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Profile %q removed.\n", name)
	return nil
}
