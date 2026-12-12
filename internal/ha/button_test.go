package ha

import "testing"

func TestButtonDiscovery(t *testing.T) {
	topic, p := discovery(Sensor{Entity: UpdateButton, Attr: map[string]any{"friendly_name": "Kobo aggiorna"}})
	if topic != "homeassistant/button/kobodash/aggiorna/config" {
		t.Error(topic)
	}
	if p["command_topic"] != "kobodash/aggiorna/press" || p["state_topic"] != nil || p["expire_after"] != nil {
		t.Error(p)
	}
}
