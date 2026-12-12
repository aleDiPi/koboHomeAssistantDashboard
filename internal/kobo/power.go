package kobo

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const batteryStatus = "/sys/class/power_supply/mc13892_bat/status"

// BatteryStatus is the raw charging state, for the log.
func BatteryStatus() string {
	b, _ := os.ReadFile(batteryStatus)
	return strings.TrimSpace(string(b))
}

// Plugged reports whether the device is on external power. Unknown counts as
// plugged.
func Plugged() bool {
	b, err := os.ReadFile(batteryStatus)
	return err != nil || strings.TrimSpace(string(b)) != "Discharging"
}

func write(path, value string) error {
	return os.WriteFile(path, []byte(value), 0o644)
}

// wifi runs a function of wifi.sh, next to the program.
func wifi(function string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Dir(exe)
	// To a file rather than a pipe: the daemons started here keep it open.
	out, err := os.OpenFile(filepath.Join(dir, "wifi.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	fmt.Fprintf(out, "--- %s %s"+string(rune(10)), time.Now().UTC().Format("15:04:05"), function)
	cmd := exec.Command("/bin/sh", "-c", ". ./wifi.sh && "+function)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, out, out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w (see wifi.log)", function, err)
	}
	return nil
}

// WifiAwake keeps the radio from dozing between packets.
func WifiAwake() error { return wifi("wifi_powersave off") }
