package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A dashboard.ini written for an earlier version must still load, or an update
// over Wi-Fi would be rolled back.
func TestObsoletePowerSettingsStillLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dashboard.ini")
	ini := strings.Join([]string{"[power]", "saving = true", "standby = true", "presence = person.a",
		"idle = 20s", "home_refresh = 5m", "away_refresh = 15m", "report_on_battery = 15m"}, string(rune(10)))
	if err := os.WriteFile(path, []byte(ini), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
}
