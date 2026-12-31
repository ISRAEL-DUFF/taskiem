package telemetry_test

import (
	"context"
	"errors"
	"maps"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/israel-duff/taskiem/engine/telemetry"
)

// One read that fails does not take the others from the scrape.
func TestStuckCollector(t *testing.T) {
	c := telemetry.StuckCollector{
		Work: func(context.Context) ([]telemetry.StuckWork, error) {
			return []telemetry.StuckWork{{Kind: "orders", Alarm: "page", N: 3}}, nil
		},
		Services: func(context.Context) (map[string]bool, error) { return nil, errors.New("down") },
		Keys: func(context.Context) ([]telemetry.KeyTrouble, error) {
			return []telemetry.KeyTrouble{{Name: "data_tables", Warns: true}}, nil
		},
	}
	reg := prometheus.NewRegistry()
	reg.MustRegister(c)
	fams, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]float64{}
	for _, f := range fams {
		for _, m := range f.GetMetric() {
			key := f.GetName()
			for _, l := range m.GetLabel() {
				key += " " + l.GetValue()
			}
			got[key] = m.GetGauge().GetValue()
		}
	}
	want := map[string]float64{"taskiem_stuck_work page orders": 3, "taskiem_server_key_trouble data_tables yes": 0, "taskiem_server_key_trouble data_tables no": 1}
	if !maps.Equal(got, want) {
		t.Errorf("%v", got)
	}
}
