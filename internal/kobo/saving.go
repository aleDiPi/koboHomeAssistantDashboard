package kobo

import (
	"os"
	"slices"
	"strconv"
	"strings"
)

const cpufreq = "/sys/devices/system/cpu/cpu0/cpufreq/"

// governor picks how the processor should scale. Saving: one that holds the
// lowest clock, as "conservative" keeps whatever speed it climbed to while
// there is even a little to do. Otherwise a fast one. With "userspace" the clock
// stays wherever it happens to be, so it is then set by hand.
func governor(available []string, saving bool, original string) string {
	wanted := []string{"ondemand", "performance", "userspace"}
	if saving {
		wanted = []string{"powersave", "userspace", "conservative", "ondemand"}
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
			if g == "userspace" {
				speed := "scaling_max_freq"
				if saving {
					speed = "scaling_min_freq"
				}
				if err := write(cpufreq+"scaling_setspeed", read(speed)); err != nil {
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

// Frequencies lists, without changing anything, the clocks in MHz and the
// governors the kernel offers; empty if it does not tell.
func Frequencies() string {
	read := func(name string) []string {
		b, _ := os.ReadFile(cpufreq + name)
		return strings.Fields(string(b))
	}
	return describe(read("scaling_available_frequencies"), read("scaling_available_governors"))
}

// describe turns the kernel's lists, clocks in kHz, into one line.
func describe(khz, governors []string) string {
	var mhz []string
	for _, f := range khz {
		if n, err := strconv.Atoi(f); err == nil {
			mhz = append(mhz, strconv.Itoa(n/1000))
		}
	}
	var parts []string
	if len(mhz) > 0 {
		parts = append(parts, strings.Join(mhz, " ")+" MHz")
	}
	if len(governors) > 0 {
		parts = append(parts, strings.Join(governors, " "))
	}
	return strings.Join(parts, "; ")
}
