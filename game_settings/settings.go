package settings

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

const maxVolume = 100

var difficulties = []string{"easy", "normal", "hard"}

type Settings struct {
	values map[string]any
}

func Defaults() *Settings {
	return &Settings{values: map[string]any{
		"volume":     80,
		"difficulty": "normal",
		"subtitles":  false,
	}}
}

func Load(data []byte) (*Settings, error) {
	var saved map[string]any
	if err := json.Unmarshal(data, &saved); err != nil {
		return nil, fmt.Errorf("settings file: %w", err)
	}
	s := Defaults()
	for key, value := range saved {
		if _, known := s.values[key]; !known {
			return nil, fmt.Errorf("settings file: unknown setting %q", key)
		}
		s.values[key] = value
	}
	return s, nil
}

func (s *Settings) Set(key string, value any) error {
	switch key {
	case "volume":
		n, ok := value.(int)
		if !ok || n < 0 || n > maxVolume {
			return fmt.Errorf("volume must be a whole number from 0 to %d, not %v", maxVolume, value)
		}
	case "difficulty":
		d, ok := value.(string)
		if !ok || !slices.Contains(difficulties, d) {
			return fmt.Errorf("difficulty must be one of %v, not %v", difficulties, value)
		}
	case "subtitles":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("subtitles must be on or off, not %v", value)
		}
	default:
		return fmt.Errorf("unknown setting %q", key)
	}
	s.values[key] = value
	return nil
}

func (s *Settings) Volume() int {
	switch v := s.values["volume"].(type) {
	case int:
		return v
	case float64:
		return int(v)
	default:
		return 0
	}
}

func (s *Settings) Difficulty() string {
	d, _ := s.values["difficulty"].(string)
	return d
}

func (s *Settings) Subtitles() bool {
	on, _ := s.values["subtitles"].(bool)
	return on
}

func (s *Settings) Save() ([]byte, error) {
	return json.Marshal(maps.Clone(s.values))
}
