// Package possettings bildet src/lib/pos-settings.ts ab.
package possettings

import (
	"encoding/json"
	"math"
)

type Media struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type Settings struct {
	LockScreenEnabled     bool    `json:"lockScreenEnabled"`
	IdleTimeoutSeconds    int     `json:"idleTimeoutSeconds"`
	LockWarningSeconds    int     `json:"lockWarningSeconds"`
	ShowOnLoad            bool    `json:"showOnLoad"`
	SuccessAutoLockSecond int     `json:"successAutoLockSeconds"`
	Media                 []Media `json:"media"`
	AdminEnabled          bool    `json:"adminEnabled"`
	AdminCodeHash         string  `json:"adminCodeHash"`
}

var Defaults = Settings{
	LockScreenEnabled:     true,
	IdleTimeoutSeconds:    60,
	LockWarningSeconds:    5,
	ShowOnLoad:            true,
	SuccessAutoLockSecond: 15,
	Media:                 []Media{},
	AdminEnabled:          false,
	AdminCodeHash:         "",
}

// Parse akzeptiert sowohl einen JSON-Body als auch den jsonb-Inhalt aus der DB.
func Parse(raw any) Settings {
	if raw == nil {
		return Defaults
	}
	var obj map[string]any
	switch typed := raw.(type) {
	case map[string]any:
		obj = typed
	case []byte:
		if err := json.Unmarshal(typed, &obj); err != nil {
			return Defaults
		}
	case string:
		if err := json.Unmarshal([]byte(typed), &obj); err != nil {
			return Defaults
		}
	default:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return Defaults
		}
		if err := json.Unmarshal(encoded, &obj); err != nil {
			return Defaults
		}
	}
	if obj == nil {
		return Defaults
	}

	settings := Defaults
	if value, ok := obj["lockScreenEnabled"].(bool); ok {
		settings.LockScreenEnabled = value
	}
	if value, ok := positiveInt(obj["idleTimeoutSeconds"]); ok && value > 0 {
		settings.IdleTimeoutSeconds = value
	}
	if value, ok := positiveInt(obj["lockWarningSeconds"]); ok && value >= 1 {
		settings.LockWarningSeconds = value
	}
	if value, ok := obj["showOnLoad"].(bool); ok {
		settings.ShowOnLoad = value
	}
	if value, ok := positiveInt(obj["successAutoLockSeconds"]); ok && value >= 0 {
		settings.SuccessAutoLockSecond = value
	}
	if value, ok := obj["adminEnabled"].(bool); ok {
		settings.AdminEnabled = value
	}
	if value, ok := obj["adminCodeHash"].(string); ok {
		settings.AdminCodeHash = value
	}

	media := []Media{}
	if entries, ok := obj["media"].([]any); ok {
		for _, entry := range entries {
			item, ok := entry.(map[string]any)
			if !ok {
				continue
			}
			kind, _ := item["type"].(string)
			url, _ := item["url"].(string)
			if (kind == "image" || kind == "video") && url != "" {
				media = append(media, Media{Type: kind, URL: url})
			}
			if len(media) >= 20 {
				break
			}
		}
	}
	settings.Media = media
	settings = Clamp(settings)
	return settings
}

// Clamp begrenzt die Werte wie die PUT-Route.
func Clamp(settings Settings) Settings {
	settings.IdleTimeoutSeconds = clamp(settings.IdleTimeoutSeconds, 5, 600)
	settings.LockWarningSeconds = clamp(settings.LockWarningSeconds, 1, 60)
	settings.SuccessAutoLockSecond = clamp(settings.SuccessAutoLockSecond, 0, 120)
	if len(settings.Media) > 20 {
		settings.Media = settings.Media[:20]
	}
	if settings.Media == nil {
		settings.Media = []Media{}
	}
	return settings
}

func positiveInt(value any) (int, bool) {
	number, ok := value.(float64)
	if !ok || math.IsNaN(number) {
		return 0, false
	}
	return int(math.Round(number)), true
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
