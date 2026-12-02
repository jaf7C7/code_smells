package settings_test

import (
	"testing"

	settings "game_settings"
)

func load(t *testing.T, data string) *settings.Settings {
	t.Helper()
	s, err := settings.Load([]byte(data))
	if err != nil {
		t.Fatalf("Load(%s): %v", data, err)
	}
	return s
}

func TestDefaults(t *testing.T) {
	s := settings.Defaults()
	if s.Volume() != 80 || s.Difficulty() != "normal" || s.Subtitles() {
		t.Errorf("defaults = volume %d, %s, subtitles %v, want 80, normal, false", s.Volume(), s.Difficulty(), s.Subtitles())
	}
}

func TestLoadedSettingsOverrideTheDefaults(t *testing.T) {
	s := load(t, `{"volume": 35, "subtitles": true}`)
	if s.Volume() != 35 || s.Difficulty() != "normal" || !s.Subtitles() {
		t.Errorf("loaded = volume %d, %s, subtitles %v, want 35, normal, true", s.Volume(), s.Difficulty(), s.Subtitles())
	}
}

func TestLoadRejectsUnknownSettings(t *testing.T) {
	if _, err := settings.Load([]byte(`{"colour": "blue"}`)); err == nil {
		t.Error("Load with an unknown setting succeeded, want an error")
	}
}

func TestLoadRejectsBrokenJSON(t *testing.T) {
	if _, err := settings.Load([]byte(`{"volume": `)); err == nil {
		t.Error("Load with broken JSON succeeded, want an error")
	}
}

func TestSetChangesASetting(t *testing.T) {
	s := settings.Defaults()
	if err := s.Set("difficulty", "hard"); err != nil {
		t.Fatal(err)
	}
	if got := s.Difficulty(); got != "hard" {
		t.Errorf("Difficulty = %q, want hard", got)
	}
}

func TestVolumeGoesFromZeroToOneHundred(t *testing.T) {
	s := settings.Defaults()
	if err := s.Set("volume", 100); err != nil {
		t.Errorf("Set(volume, 100) = %v, want no error", err)
	}
	if err := s.Set("volume", 101); err == nil {
		t.Error("Set(volume, 101) succeeded, want an error")
	}
}

func TestSetRejectsAValueOfTheWrongKind(t *testing.T) {
	s := settings.Defaults()
	if err := s.Set("subtitles", "yes"); err == nil {
		t.Error(`Set(subtitles, "yes") succeeded, want an error`)
	}
	if err := s.Set("difficulty", "nightmare"); err == nil {
		t.Error(`Set(difficulty, "nightmare") succeeded, want an error`)
	}
}

func TestSettingsSurviveASaveAndLoad(t *testing.T) {
	s := settings.Defaults()
	if err := s.Set("volume", 55); err != nil {
		t.Fatal(err)
	}
	data, err := s.Save()
	if err != nil {
		t.Fatal(err)
	}
	if got := load(t, string(data)).Volume(); got != 55 {
		t.Errorf("Volume after save and load = %d, want 55", got)
	}
}
