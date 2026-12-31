// Copyright (c) 2025 Asher Buk
// SPDX-License-Identifier: MIT

package recorders

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AshBuk/dabri/v2/audio/processing"
	"github.com/AshBuk/dabri/v2/config"
	"github.com/AshBuk/dabri/v2/internal/testutils"
)

// TestNewFFmpegRecorder tests the creation of FFmpegRecorder
func TestNewFFmpegRecorder(t *testing.T) {
	cfg := &config.Config{}
	cfg.Audio.Device = "default"
	cfg.Audio.Format = "S16_LE"
	cfg.Audio.SampleRate = 16000

	mockLogger := testutils.NewMockLogger()
	tempMgr := processing.NewTempFileManager(30 * time.Minute)
	recorder := NewFFmpegRecorder(cfg, mockLogger, tempMgr)
	if recorder == nil {
		t.Fatal("Expected recorder to be created, got nil")
	}

	if recorder.config != cfg {
		t.Error("Expected config to be set correctly")
	}
	// Test that BaseRecorder is properly initialized
	if recorder.config.Audio.Device != "default" {
		t.Errorf("Expected device 'default', got %s", recorder.config.Audio.Device)
	}
}

// TestFFmpegRecorder_buildBaseCommandArgs tests command argument building with real scenarios
func TestFFmpegRecorder_buildBaseCommandArgs(t *testing.T) {
	tests := []struct {
		name         string
		device       string
		sampleRate   int
		expectDevice string
		expectRate   string
	}{
		{
			name:         "basic file output",
			device:       "hw:0,0",
			sampleRate:   44100,
			expectDevice: "hw:0,0",
			expectRate:   "44100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Audio.Device = tt.device
			cfg.Audio.SampleRate = tt.sampleRate

			mockLogger := testutils.NewMockLogger()
			tempMgr := processing.NewTempFileManager(30 * time.Minute)
			recorder := NewFFmpegRecorder(cfg, mockLogger, tempMgr)
			recorder.outputFile = "/tmp/test.wav"
			args := recorder.buildBaseCommandArgs()
			verifyArgFlag(t, args, "-i", tt.expectDevice, "device")
			verifyArgFlag(t, args, "-ar", tt.expectRate, "sample rate")
			verifyArgFlag(t, args, "-q:a", "0", "quality setting")
			verifyOutputMode(t, args)
		})
	}
}

// TestFFmpegRecorder_OutputFileHandling tests proper output file management
func TestFFmpegRecorder_OutputFileHandling(t *testing.T) {
	cfg := &config.Config{}
	cfg.Audio.Device = "default"
	cfg.Audio.SampleRate = 16000

	mockLogger := testutils.NewMockLogger()
	tempMgr := processing.NewTempFileManager(30 * time.Minute)
	recorder := NewFFmpegRecorder(cfg, mockLogger, tempMgr)
	// Initially, no output file should be set
	if recorder.GetOutputFile() != "" {
		t.Errorf("Expected empty output file initially, got %s", recorder.GetOutputFile())
	}

	// Test that we can get/set output file through the interface
	tempDir := t.TempDir()
	expectedFile := filepath.Join(tempDir, "test_ffmpeg_recording.wav")
	recorder.outputFile = expectedFile
	if recorder.GetOutputFile() != expectedFile {
		t.Errorf("Expected output file %s, got %s", expectedFile, recorder.GetOutputFile())
	}
}

// TestFFmpegRecorder_StopRecording tests the stop recording functionality
func TestFFmpegRecorder_StopRecording(t *testing.T) {
	cfg := &config.Config{}
	cfg.Audio.Device = "default"
	cfg.Audio.SampleRate = 16000

	mockLogger := testutils.NewMockLogger()
	tempMgr := processing.NewTempFileManager(30 * time.Minute)
	recorder := NewFFmpegRecorder(cfg, mockLogger, tempMgr)
	// Set up output file before testing stop
	tempDir := t.TempDir()
	expectedFile := filepath.Join(tempDir, "test_ffmpeg_output.wav")
	recorder.outputFile = expectedFile
	// Test stopping without starting (should not panic)
	outputFile, err := recorder.StopRecording()
	// When no recording process is started, StopProcess() returns error
	// and the function returns empty string
	if err != nil {
		// This is expected - no recording was started
		t.Logf("StopRecording returned error as expected: %v", err)
		if outputFile != "" {
			t.Errorf("Expected empty output file on error, got %s", outputFile)
		}
	} else {
		// If no error, should return the file path
		if outputFile != expectedFile {
			t.Errorf("Expected output file %s, got %s", expectedFile, outputFile)
		}
	}
}

// TestFFmpegRecorder_InvalidConfiguration tests error handling with bad configs
func TestFFmpegRecorder_InvalidConfiguration(t *testing.T) {
	tests := []struct {
		name        string
		setupConfig func() *config.Config
		expectError bool
	}{
		{
			name: "empty device name",
			setupConfig: func() *config.Config {
				cfg := &config.Config{}
				cfg.Audio.Device = ""
				cfg.Audio.SampleRate = 16000
				return cfg
			},
			expectError: false, // ffmpeg might handle empty device
		},
		{
			name: "zero sample rate",
			setupConfig: func() *config.Config {
				cfg := &config.Config{}
				cfg.Audio.Device = "default"
				cfg.Audio.SampleRate = 0
				return cfg
			},
			expectError: true, // This should cause issues
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.setupConfig()
			mockLogger := testutils.NewMockLogger()
			tempMgr := processing.NewTempFileManager(30 * time.Minute)
			recorder := NewFFmpegRecorder(cfg, mockLogger, tempMgr)

			// Build args to see if they're reasonable
			args := recorder.buildBaseCommandArgs()

			if tt.expectError {
				// Check for obviously problematic arguments
				for i, arg := range args {
					if arg == "-ar" && i+1 < len(args) && args[i+1] == "0" {
						t.Log("Correctly detected zero sample rate in args")
						return
					}
				}
				t.Error("Expected to detect invalid configuration in command args")
			}
		})
	}
}

// TestExecuteRecordingCommand_EarlyExit tests that a recorder dying on start is reported
func TestExecuteRecordingCommand_EarlyExit(t *testing.T) {
	cfg := &config.Config{}
	cfg.Security.AllowedCommands = []string{"false"}
	tempMgr := processing.NewTempFileManager(30 * time.Minute)
	recorder := NewFFmpegRecorder(cfg, testutils.NewMockLogger(), tempMgr)
	defer func() { _ = recorder.CleanupFile() }()

	// Twice: a failed start must not leave the recorder busy
	for range 2 {
		err := recorder.ExecuteRecordingCommand("false", nil)
		if err == nil || !strings.Contains(err.Error(), "exited immediately") {
			t.Fatalf("Expected early exit error, got %v", err)
		}
	}
}

// TestFFmpegRecorder_CleanupFile tests file cleanup functionality
func TestFFmpegRecorder_CleanupFile(t *testing.T) {
	cfg := &config.Config{}
	mockLogger := testutils.NewMockLogger()
	tempMgr := processing.NewTempFileManager(30 * time.Minute)
	recorder := NewFFmpegRecorder(cfg, mockLogger, tempMgr)

	// Create a temporary file to test cleanup
	tempFile, err := os.CreateTemp("", "ffmpeg_test_*.wav")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tempFile.Close()

	fileName := tempFile.Name()
	recorder.outputFile = fileName

	// Verify file exists
	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		t.Fatal("Temp file should exist before cleanup")
	}

	// Test cleanup
	err = recorder.CleanupFile()
	if err != nil {
		t.Errorf("CleanupFile returned error: %v", err)
	}

	// File should be removed
	if _, err := os.Stat(fileName); !os.IsNotExist(err) {
		t.Error("File should be removed after cleanup")
		os.Remove(fileName) // Clean up in case test failed
	}
}

// verifyArgFlag checks if a command-line flag and its value are present in args
func verifyArgFlag(t *testing.T, args []string, flag, expectedValue, description string) {
	for i, arg := range args {
		if arg == flag && i+1 < len(args) && args[i+1] == expectedValue {
			return
		}
	}
	t.Errorf("Expected %s %s not found in args: %v", description, expectedValue, args)
}

// verifyOutputMode validates that FFmpeg writes WAV to a file, not stdout
func verifyOutputMode(t *testing.T, args []string) {
	if args[len(args)-2] != "-f" || args[len(args)-1] != "wav" {
		t.Errorf("Expected args to end with wav file output (-f wav), got %v", args)
	}
}
