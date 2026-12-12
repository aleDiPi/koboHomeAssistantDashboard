package kobo

import "testing"

func TestGovernor(t *testing.T) {
	for _, c := range []struct {
		available []string
		saving    bool
		want      string
	}{
		{[]string{"conservative", "userspace", "ondemand", "performance"}, true, "userspace"},
		{[]string{"conservative", "userspace", "ondemand", "performance"}, false, "ondemand"},
		{[]string{"conservative", "userspace", "performance"}, false, "performance"},
		{[]string{"conservative", "userspace"}, false, "userspace"},
		{[]string{"conservative", "userspace", "powersave"}, true, "powersave"},
		{[]string{"conservative", "performance"}, true, "conservative"},
		{[]string{"powersave"}, false, "original"},
	} {
		if g := governor(c.available, c.saving, "original"); g != c.want {
			t.Errorf("%v saving %v: %s", c.available, c.saving, g)
		}
	}
}

func TestVolts(t *testing.T) {
	for raw, want := range map[string]float64{"4012000" + string(rune(10)): 4.012, "3950": 3.95, "x": 0} {
		if got := volts(raw); got != want {
			t.Errorf("volts(%q) = %v", raw, got)
		}
	}
}

func TestDescribe(t *testing.T) {
	got := describe([]string{"1000000", "166666"}, []string{"userspace", "performance"})
	if got != "1000 166 MHz; userspace performance" {
		t.Error(got)
	}
	if got := describe(nil, nil); got != "" {
		t.Error(got)
	}
}
