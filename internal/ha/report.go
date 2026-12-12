package ha

// Publishes the device's own sensors. With the MQTT integration, Home
// Assistant gets a "Kobo" device through MQTT discovery; the messages go through
// the mqtt.publish service, so the broker's credentials are not needed. Without
// MQTT they are plain states of the REST API, which vanish when Home Assistant
// restarts until the next report.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Sensor is one value published to Home Assistant.
type Sensor struct {
	Entity   string         `json:"-"`
	State    string         `json:"state"`
	Attr     map[string]any `json:"attributes"`
	Software string         `json:"-"` // version of the program, shown on the device
}

const (
	deviceName = "Kobo"
	deviceID   = "kobodash"
	stateTopic = deviceID + "/state"
	// UpdateButton is pressed in Home Assistant to install a new version at
	// once. Its state is the time of the last press, which is all the device
	// needs: it does not listen to the broker.
	UpdateButton = "button.kobo_aggiorna"
	// Without news for this long, in seconds, the sensors become unavailable.
	expireAfter = 900
)

var (
	reportClient = &http.Client{Timeout: 10 * time.Second}
	errNoMQTT    = errors.New("no MQTT in Home Assistant")
	// Time for Home Assistant to create new entities before their first value.
	discoveryPause = 2 * time.Second
)

// request calls the REST API and returns the status and the answer.
func (c *Client) request(method, path string, body any) (int, []byte, error) {
	base := strings.TrimRight(c.cfg.URL, "/")
	if !strings.Contains(base, "://") {
		base = "http://" + base
	}
	var data io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		data = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, base+path, data)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := reportClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	return resp.StatusCode, answer, err
}

// Report publishes the sensors.
func (c *Client) Report(sensors []Sensor) error {
	c.reporting.Lock()
	defer c.reporting.Unlock()
	err := c.reportMQTT(sensors)
	if errors.Is(err, errNoMQTT) {
		return c.reportStates(sensors)
	}
	return err
}

func (c *Client) reportStates(sensors []Sensor) error {
	for _, s := range sensors {
		if isButton(s) { // a button needs MQTT
			continue
		}
		status, _, err := c.request(http.MethodPost, "/api/states/"+s.Entity, s)
		if err != nil {
			return err
		}
		if status >= 300 {
			return fmt.Errorf("%s: %d", s.Entity, status)
		}
	}
	return nil
}

func (c *Client) publish(topic string, payload any, retain bool) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	status, _, err := c.request(http.MethodPost, "/api/services/mqtt/publish",
		map[string]any{"topic": topic, "payload": string(b), "retain": retain})
	switch {
	case err != nil:
		return err
	case status == http.StatusBadRequest: // the service does not exist
		return errNoMQTT
	case status >= 300:
		return fmt.Errorf("mqtt.publish: %d", status)
	}
	return nil
}

func isButton(s Sensor) bool { return strings.HasPrefix(s.Entity, "button.") }

// discovery describes a sensor or a button to Home Assistant.
func discovery(s Sensor) (topic string, payload map[string]any) {
	domain, object, _ := strings.Cut(s.Entity, ".")
	key := strings.TrimPrefix(object, "kobo_")
	name, _ := s.Attr["friendly_name"].(string)
	name = strings.TrimPrefix(name, deviceName+" ")
	if r, n := utf8.DecodeRuneInString(name); n > 0 {
		name = string(unicode.ToUpper(r)) + name[n:]
	}
	payload = map[string]any{
		"name":              name,
		"unique_id":         deviceID + "_" + key,
		"default_entity_id": s.Entity,
		"state_topic":       stateTopic,
		"value_template":    "{{ value_json." + key + " }}",
		"expire_after":      expireAfter,
		"device": map[string]any{
			"identifiers": []string{deviceID}, "name": deviceName, "manufacturer": "Kobo",
		},
	}
	if s.Software != "" {
		payload["device"].(map[string]any)["sw_version"] = s.Software
	}
	if domain == "button" { // it has no value, and nobody needs its messages
		delete(payload, "state_topic")
		delete(payload, "value_template")
		delete(payload, "expire_after")
		payload["command_topic"] = deviceID + "/" + key + "/press"
	}
	if domain == "binary_sensor" {
		payload["payload_on"], payload["payload_off"] = "on", "off"
	}
	for k, v := range s.Attr {
		if k != "friendly_name" {
			payload[k] = v
		}
	}
	return "homeassistant/" + domain + "/" + deviceID + "/" + key + "/config", payload
}

// forget removes a plain state left by the REST way of reporting, which would
// otherwise keep the entity id from the MQTT entity.
func (c *Client) forget(s Sensor) error {
	status, answer, err := c.request(http.MethodGet, "/api/states/"+s.Entity, nil)
	if err != nil || status != http.StatusOK {
		return err
	}
	var have struct {
		Attr map[string]any `json:"attributes"`
	}
	// The MQTT entity is named "Kobo Batteria", the plain state "Kobo batteria".
	if json.Unmarshal(answer, &have) != nil || have.Attr["friendly_name"] != s.Attr["friendly_name"] {
		return nil
	}
	_, _, err = c.request(http.MethodDelete, "/api/states/"+s.Entity, nil)
	return err
}

func (c *Client) reportMQTT(sensors []Sensor) error {
	added := false
	for _, s := range sensors {
		if c.announced[s.Entity] {
			continue
		}
		if !isButton(s) {
			if err := c.forget(s); err != nil {
				return err
			}
		}
		topic, payload := discovery(s)
		if err := c.publish(topic, payload, true); err != nil {
			return err
		}
		if c.announced == nil {
			c.announced = map[string]bool{}
		}
		c.announced[s.Entity], added = true, true
	}
	if added {
		time.Sleep(discoveryPause)
	}
	state := map[string]string{}
	for _, s := range sensors {
		if isButton(s) {
			continue
		}
		_, object, _ := strings.Cut(s.Entity, ".")
		state[strings.TrimPrefix(object, "kobo_")] = s.State
	}
	// Not retained: an old value must not come back after a restart.
	return c.publish(stateTopic, state, false)
}
