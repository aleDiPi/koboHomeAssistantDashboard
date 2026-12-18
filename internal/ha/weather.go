package ha

import (
	"encoding/json"
	"time"
)

// Forecast is the weather expected for one day.
type Forecast struct {
	Time          time.Time
	Condition     string
	Precipitation float64 // millimetres
}

func forecastRequest(entity string) map[string]any {
	return map[string]any{
		"type":            "call_service",
		"domain":          "weather",
		"service":         "get_forecasts",
		"target":          map[string]any{"entity_id": entity},
		"service_data":    map[string]any{"type": "daily"},
		"return_response": true,
	}
}

// parseForecast reads the service response for one entity.
func parseForecast(result []byte) ([]Forecast, error) {
	var raw struct {
		Response map[string]struct {
			Forecast []struct {
				Time          time.Time `json:"datetime"`
				Condition     string    `json:"condition"`
				Precipitation float64   `json:"precipitation"`
			} `json:"forecast"`
		} `json:"response"`
	}
	if err := json.Unmarshal(result, &raw); err != nil {
		return nil, err
	}
	var out []Forecast
	for _, one := range raw.Response {
		for _, f := range one.Forecast {
			out = append(out, Forecast{f.Time, f.Condition, f.Precipitation})
		}
	}
	return out, nil
}

// Forecast returns the last forecast fetched. The slice is never modified.
func (c *Client) Forecast() []Forecast {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.forecast
}
