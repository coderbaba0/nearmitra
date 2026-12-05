package iot

import (
	"net/http"
	"testing"
)

func TestScaleConfigurationRevisionChangesOnlyWithScale(t *testing.T) {
	withGateway(t, func(http.ResponseWriter, *http.Request) {})
	first := GetScaleConfiguration()
	cfg := GetGatewayConfig()
	cfg.SensorURL = "http://127.0.0.1:1/sensor"
	if err := SaveGatewayConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if GetScaleConfiguration() != first {
		t.Fatal("unrelated settings changed scale identity")
	}
	cfg.ScaleURL = "http://127.0.0.1:1/new-scale"
	if err := SaveGatewayConfig(cfg); err != nil {
		t.Fatal(err)
	}
	cfg.ScaleURL = first.Endpoint
	if err := SaveGatewayConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if current := GetScaleConfiguration(); current.Endpoint != first.Endpoint || current.Revision != first.Revision+2 {
		t.Fatal("A -> B -> A not detected")
	}
}
