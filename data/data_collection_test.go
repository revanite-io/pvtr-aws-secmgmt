package data

import (
	"testing"

	"github.com/privateerproj/privateer-sdk/config"
)

func TestLoader(t *testing.T) {
	tests := []struct {
		name string
		cfg  *config.Config
	}{
		{name: "with config", cfg: &config.Config{}},
		{name: "nil config", cfg: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Loader(tt.cfg)
			if err != nil {
				t.Fatalf("Loader() error = %v", err)
			}
			payload, ok := got.(Payload)
			if !ok {
				t.Fatalf("Loader() returned %T, want data.Payload", got)
			}
			if payload.Config != tt.cfg {
				t.Errorf("Payload.Config = %p, want %p", payload.Config, tt.cfg)
			}
		})
	}
}
