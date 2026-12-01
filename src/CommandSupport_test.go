package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestInitCommandAllowList(t *testing.T) {
	previousAllowList := allowList
	t.Cleanup(func() { allowList = previousAllowList })

	for _, name := range []string{
		"COMMANDS_ALL", "COMMANDS_LOGGING", "COMMANDS_WAKE", "COMMANDS_ALERT",
		"COMMANDS_REMOTESTART", "COMMANDS_HOMELINK", "COMMANDS_SPEEDLIMIT",
		"COMMANDS_VALET", "COMMANDS_SENTRYMODE", "COMMANDS_DOORS", "COMMANDS_TRUNK",
		"COMMANDS_WINDOWS", "COMMANDS_SUNROOF", "COMMANDS_CHARGING", "COMMANDS_CLIMATE",
		"COMMANDS_MEDIA", "COMMANDS_SHARING", "COMMANDS_SOFTWAREUPDATE", "COMMANDS_UNKNOWN",
	} {
		t.Setenv(name, "false")
	}

	file := filepath.Join(t.TempDir(), "allow_list.json")
	if err := os.WriteFile(file, []byte(`["/wake_up","/command/flash_lights"]`), 0600); err != nil {
		t.Fatal(err)
	}

	t.Run("load file when no groups enabled", func(t *testing.T) {
		allowList = nil
		t.Setenv("COMMANDS_ALLOWLIST", file)
		initCommandAllowList()
		want := []string{"/wake_up", "/command/flash_lights"}
		if !reflect.DeepEqual(allowList, want) {
			t.Errorf("allowList = %v, want %v", allowList, want)
		}
	})

	t.Run("enabled group takes precedence over file", func(t *testing.T) {
		allowList = nil
		t.Setenv("COMMANDS_ALLOWLIST", file)
		t.Setenv("COMMANDS_DOORS", "true")
		initCommandAllowList()
		want := []string{"/command/door_unlock", "/command/door_lock"}
		if !reflect.DeepEqual(allowList, want) {
			t.Errorf("allowList = %v, want %v", allowList, want)
		}
	})

	t.Run("invalid file does not allow commands", func(t *testing.T) {
		allowList = nil
		invalidFile := filepath.Join(t.TempDir(), "invalid.json")
		if err := os.WriteFile(invalidFile, []byte(`["/wake_up",`), 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("COMMANDS_ALLOWLIST", invalidFile)
		initCommandAllowList()
		if len(allowList) != 0 {
			t.Errorf("invalid file allowed commands: %v", allowList)
		}
	})
}
