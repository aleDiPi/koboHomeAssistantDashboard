package kobo

import (
	"os"
	"slices"
	"strconv"
	"strings"
)

const cpufreq = "/sys/devices/system/cpu/cpu0/cpufreq/"

// governor picks how the processor should scale. Saving: the most frugal
// governor that still speeds up when there is something to draw. Otherwise a
// fast one; "userspace" counts as fast because the clock is then set to the
// maximum, while left alone it stays wherever it happens to be.
func governor(available []string, saving bool, original string) string {
	wanted := []string{"ondemand", "performance", "userspace"}
	if saving {
		wanted = []string{"conservative", "ondemand"}
	}
	for _, g := range wanted {
		if slices.Contains(available, g) {
			return g
		}
	}
	return original
}

var originalGovernor string

// PowerSave lets the processor rest, or puts it back. The result says what was
// done, for the log.
func PowerSave(saving bool) string {
	var done []string
	read := func(name string) string {
		b, _ := os.ReadFile(cpufreq + name)
		return strings.TrimSpace(string(b))
	}
	if current := read("scaling_governor"); current != "" {
		if originalGovernor == "" {
			originalGovernor = current
		}
		g := governor(strings.Fields(read("scaling_available_governors")), saving, originalGovernor)
		if err := write(cpufreq+"scaling_governor", g); err != nil {
			done = append(done, "cpu: "+err.Error())
		} else {
			done = append(done, "cpu "+g)
			if g == "userspace" && !saving {
				if err := write(cpufreq+"scaling_setspeed", read("scaling_max_freq")); err != nil {
					done = append(done, "clock: "+err.Error())
				}
			}
			done = append(done, "available "+read("scaling_available_governors"))
		}
	}
	return strings.Join(done, ", ")
}

// Processor reads, without changing anything, the governor in use and the
// current clock in MHz; empty and 0 if the kernel does not tell.
func Processor() (governor string, mhz int) {
	read := func(name string) string {
		b, _ := os.ReadFile(cpufreq + name)
		return strings.TrimSpace(string(b))
	}
	khz, _ := strconv.Atoi(read("scaling_cur_freq"))
	return read("scaling_governor"), khz / 1000
}
