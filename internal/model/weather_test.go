package model

import (
	"encoding/json"
	"testing"
)

func TestWeatherResponse_Unmarshal(t *testing.T) {
	raw := `{
		"location": {"name": "Bucharest", "country": "Romania"},
		"current": {"temp_c": 21.5, "last_updated": "2026-09-21 12:00", "condition": {"text": "Sunny"}},
		"forecast": {"forecastday": [{
			"day": {"maxtemp_c": 25.0, "daily_chance_of_rain": 10},
			"hour": [{"time_epoch": 1790000000, "temp_c": 20.0, "condition": {"text": "Clear"}}]
		}]}
	}`

	var got WeatherResponse
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if got.Location.Name != "Bucharest" || got.Location.Country != "Romania" {
		t.Errorf("unexpected location: %+v", got.Location)
	}
	if got.Current.TempC != 21.5 {
		t.Errorf("current temp = %v, want 21.5", got.Current.TempC)
	}
	if len(got.Forecast.Days) != 1 || len(got.Forecast.Days[0].Hours) != 1 {
		t.Fatalf("unexpected forecast shape: %+v", got.Forecast)
	}
}

func TestWeatherSummary_JSONFieldNames(t *testing.T) {
	b, err := json.Marshal(WeatherSummary{City: "Bucharest", TempC: 21.5})
	if err != nil {
		t.Fatal(err)
	}

	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"city", "country", "current_temp", "condition", "forecast"} {
		if _, ok := m[key]; !ok {
			t.Errorf("missing key %q in %s", key, b)
		}
	}
}
