package ha

import "testing"

func TestUpdateDiscovery(t *testing.T) {
	topic, p := discovery(Sensor{Entity: UpdateEntity,
		Attr: map[string]any{"friendly_name": "Kobo aggiornamento", "release_url": "http://x"}})
	if topic != "homeassistant/update/kobodash/aggiornamento/config" {
		t.Error(topic)
	}
	if p["command_topic"] != installTopic || p["state_topic"] != versionTopic ||
		p["value_template"] != nil || p["expire_after"] != nil || p["release_url"] != nil {
		t.Error(p)
	}
	// What "Install" publishes is what the request sensor listens to.
	_, p = discovery(Sensor{Entity: UpdateRequest, Attr: map[string]any{"friendly_name": "Kobo richiesta aggiornamento"}})
	if p["state_topic"] != installTopic || p["expire_after"] != nil {
		t.Error(p)
	}
}
