package ha

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/config"
)

// server records the requests; answer decides status and body.
func server(t *testing.T, answer func(r *http.Request) (int, string)) (*Client, *[]string) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("no token")
		}
		seen = append(seen, r.Method+" "+r.URL.Path+" "+string(b))
		status, body := answer(r)
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	cfg := config.Default()
	cfg.URL, cfg.Token = srv.URL, "secret"
	return NewClient(cfg), &seen
}

var battery = []Sensor{{Entity: "sensor.kobo_batteria", State: "80",
	Attr: map[string]any{"friendly_name": "Kobo batteria", "unit_of_measurement": "%"}, Software: "v7"}}

func TestReportCreatesAnMQTTDevice(t *testing.T) {
	discoveryPause = 0
	c, seen := server(t, func(r *http.Request) (int, string) {
		if r.Method == http.MethodGet {
			return 200, `{"attributes":{"friendly_name":"Kobo batteria"}}`
		}
		return 200, "[]"
	})
	for range 2 {
		if err := c.Report(battery); err != nil {
			t.Fatal(err)
		}
	}
	// Old state removed, discovery sent and the old button dropped once, then
	// only values.
	want := []string{"GET /api/states/", "DELETE /api/states/", "POST /api/services/mqtt/publish",
		"POST /api/services/mqtt/publish", "POST /api/services/mqtt/publish", "POST /api/services/mqtt/publish"}
	if len(*seen) != len(want) {
		t.Fatalf("%q", *seen)
	}
	for i, w := range want {
		if !strings.HasPrefix((*seen)[i], w) {
			t.Errorf("request %d: %s", i, (*seen)[i])
		}
	}
	var sent struct {
		Topic, Payload string
		Retain         bool
	}
	_, body, _ := strings.Cut((*seen)[2], "publish ")
	if err := json.Unmarshal([]byte(body), &sent); err != nil || !sent.Retain ||
		sent.Topic != "homeassistant/sensor/kobodash/batteria/config" ||
		!strings.Contains(sent.Payload, `"name":"Batteria"`) ||
		!strings.Contains(sent.Payload, `"sw_version":"v7"`) ||
		!strings.Contains(sent.Payload, `"default_entity_id":"sensor.kobo_batteria"`) {
		t.Errorf("discovery %+v %v", sent, err)
	}
	if !strings.Contains((*seen)[3], `"payload":""`) || !strings.Contains((*seen)[3], "button/kobodash/aggiorna") {
		t.Errorf("old button %s", (*seen)[3])
	}
	if !strings.Contains((*seen)[4], `{\"batteria\":\"80\"}`) {
		t.Errorf("state %s", (*seen)[4])
	}
}

func TestReportWithoutMQTT(t *testing.T) {
	c, seen := server(t, func(r *http.Request) (int, string) {
		switch {
		case r.URL.Path == "/api/services/mqtt/publish":
			return 400, "unknown service"
		case r.URL.Path == "/api/config":
			return 200, `{"state":"RUNNING","components":["sensor"]}`
		case r.Method == http.MethodGet:
			return 404, ""
		}
		return 201, ""
	})
	if err := c.Report(battery); err != nil {
		t.Fatal(err)
	}
	last := (*seen)[len(*seen)-1]
	if last != `POST /api/states/sensor.kobo_batteria {"state":"80","attributes":{"friendly_name":"Kobo batteria","unit_of_measurement":"%"}}` {
		t.Errorf("%s", last)
	}
}

func TestNoPlainStatesWhileStarting(t *testing.T) {
	for _, have := range []string{
		`{"state":"STARTING","components":["sensor"]}`,
		`{"state":"RUNNING","components":["mqtt"]}`,
	} {
		c, seen := server(t, func(r *http.Request) (int, string) {
			switch {
			case r.URL.Path == "/api/services/mqtt/publish":
				return 400, "unknown service"
			case r.URL.Path == "/api/config":
				return 200, have
			case r.Method == http.MethodGet:
				return 404, ""
			}
			return 201, ""
		})
		if err := c.Report(battery); err == nil {
			t.Error("no error: it would not be tried again")
		}
		for _, q := range *seen {
			if strings.HasPrefix(q, "POST /api/states/") {
				t.Errorf("%s: %s", have, q)
			}
		}
	}
}

func TestDescribesAgainAfterReconnecting(t *testing.T) {
	discoveryPause = 0
	c, seen := server(t, func(r *http.Request) (int, string) {
		if r.Method == http.MethodGet {
			return 404, ""
		}
		return 200, "[]"
	})
	if err := c.Report(battery); err != nil {
		t.Fatal(err)
	}
	first := len(*seen)
	c.reannounce.Store(true)
	if err := c.Report(battery); err != nil {
		t.Fatal(err)
	}
	if got := len(*seen) - first; got != first {
		t.Errorf("%d requests after %d", got, first)
	}
}
