// Copyright (c) 2025 Asher Buk
// SPDX-License-Identifier: MIT

package models

import (
	"fmt"
	"strings"
)

// OutputMode constants define the supported methods for delivering the transcribed text.
// Using constants avoids magic strings and ensures consistency across the application.
const (
	OutputModeClipboard    = "clipboard"     // Copy text to the clipboard
	OutputModeActiveWindow = "active_window" // Type text into the currently active window
)

// HotkeyMode constants define how the recording hotkey drives recording.
const (
	HotkeyModeToggle = "toggle" // Press to start, press again to stop
	HotkeyModePTT    = "ptt"    // Record while the key is held
)

// Config defines the application's configuration structure, organized into logical groups.
// It uses YAML tags for serialization and deserialization.
type Config struct {
	General struct {
		Debug         bool   `yaml:"debug"`
		Model         string `yaml:"model"`                   // Speech model ID (Whisper or Parakeet)
		LegacyModel   string `yaml:"whisper_model,omitempty"` // Deprecated: old name of model, migrated on load
		TempAudioPath string `yaml:"temp_audio_path"`         // Directory to store temporary audio files
		Language      string `yaml:"language"`                // Language for speech recognition (e.g., "en", "ru")
	} `yaml:"general"`

	Hotkeys struct {
		// Hotkey provider: "dbus" (default, portal-based) | "evdev" (direct input, requires udev rule or input group).
		// Omit or leave empty for auto-selection: dbus → evdev → disabled.
		Provider string `yaml:"provider"`
		// Recording hotkey mode: "toggle" (default, press to start and again to stop) | "ptt" (record while held, uses evdev).
		Mode            string `yaml:"mode"`
		StartRecording  string `yaml:"start_recording"`
		StopRecording   string `yaml:"stop_recording"`
		ShowConfig      string `yaml:"show_config"`
		ResetToDefaults string `yaml:"reset_to_defaults"`
	} `yaml:"hotkeys"`

	Audio struct {
		Device              string `yaml:"device"`
		SampleRate          int    `yaml:"sample_rate"`
		Format              string `yaml:"format"`
		RecordingMethod     string `yaml:"recording_method"`       // Recording backend: "arecord" or "ffmpeg"
		MaxRecordingTime    int    `yaml:"max_recording_time"`     // Maximum recording time in seconds to prevent runaway recordings
		TempFileCleanupTime int    `yaml:"temp_file_cleanup_time"` // Cleanup timeout for temp files in minutes (default: 30)
	} `yaml:"audio"`

	Output struct {
		DefaultMode   string `yaml:"default_mode"`   // Default output mode: "clipboard" or "active_window"
		ClipboardTool string `yaml:"clipboard_tool"` // Tool for clipboard operations (e.g., "wl-copy", "xsel"). "auto" for detection
		TypeTool      string `yaml:"type_tool"`      // Tool for typing text (e.g., "xdotool", "wtype"). "auto" for detection
	} `yaml:"output"`

	Notifications struct {
		EnableWorkflowNotifications bool `yaml:"enable_workflow_notifications"` // If true, show notifications for events like "Recording started"
	} `yaml:"notifications"`

	WebServer struct {
		Enabled     bool   `yaml:"enabled"`
		Port        int    `yaml:"port"`
		Host        string `yaml:"host"`
		AuthToken   string `yaml:"auth_token"`   // Optional Bearer token for API authentication
		APIVersion  string `yaml:"api_version"`  // API version string
		LogRequests bool   `yaml:"log_requests"` // If true, log incoming HTTP requests
		CORSOrigins string `yaml:"cors_origins"` // CORS origins to allow (e.g., "*" or "http://localhost:3000")
		MaxClients  int    `yaml:"max_clients"`  // Maximum number of concurrent WebSocket clients
	} `yaml:"web_server"`

	Security struct {
		AllowedCommands []string `yaml:"allowed_commands"`   // Whitelist of external commands the application is allowed to execute
		CheckIntegrity  bool     `yaml:"check_integrity"`    // If true, verify the config file's hash on startup
		ConfigHash      string   `yaml:"config_hash"`        // The SHA-256 hash of the config file for integrity checking
		MaxTempFileSize int64    `yaml:"max_temp_file_size"` // Maximum allowed size for temporary audio files in bytes
	} `yaml:"security"`
}

// Dictionary maps a correct spelling to what the model writes instead.
// Kept in its own file, so a long list does not bury the settings.
// In YAML each word takes one line: "Dabri: dabry, debry"
type Dictionary map[string][]string

// MarshalYAML joins the misspellings with commas
func (d Dictionary) MarshalYAML() (any, error) {
	lines := make(map[string]string, len(d))
	for word, misspellings := range d {
		lines[word] = strings.Join(misspellings, ", ")
	}
	return lines, nil
}

// UnmarshalYAML splits the comma-separated misspellings
func (d *Dictionary) UnmarshalYAML(unmarshal func(any) error) error {
	var lines map[string]string
	if err := unmarshal(&lines); err != nil {
		return err
	}
	*d = make(Dictionary, len(lines))
	for word, line := range lines {
		if strings.TrimSpace(word) == "" {
			return fmt.Errorf("no correct word for %q", line)
		}
		(*d)[word] = SplitMisspellings(line)
	}
	return nil
}

// SplitMisspellings parses a comma-separated list, skipping blanks
func SplitMisspellings(line string) []string {
	var list []string
	for m := range strings.SplitSeq(line, ",") {
		if m = strings.TrimSpace(m); m != "" {
			list = append(list, m)
		}
	}
	return list
}
