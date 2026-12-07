package api

import (
	"strings"
	"testing"
)

func TestFetchWeather_MissingAPIKey(t *testing.T) {
	data, err := FetchWeather("", "Bucharest")
	if err == nil {
		t.Fatal("expected an error for empty API key, got nil")
	}
	if data != nil {
		t.Errorf("expected nil data, got %+v", data)
	}
	if !strings.Contains(err.Error(), "WEATHER_API_KEY") {
		t.Errorf("error should mention WEATHER_API_KEY, got: %v", err)
	}
}
