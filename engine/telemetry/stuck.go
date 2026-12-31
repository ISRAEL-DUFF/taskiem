package telemetry

import (
	"context"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

// StuckWork is how much of one kind of work waits too long.
type StuckWork struct {
	Kind  string
	Alarm string // page, ticket or none
	N     int64
}

// KeyTrouble is how one of the server's own keys is.
type KeyTrouble struct {
	Name       string
	Bad, Warns bool
}

// StuckCollector reports work that waits too long, the connected services
// that do not answer, and the server's own keys (docs/runbooks/stuck-work.md),
// read when Prometheus scrapes. As the jobs, every pod says the same. The
// reads are engine/stuckwatch's.
type StuckCollector struct {
	Work     func(ctx context.Context) ([]StuckWork, error)
	Services func(ctx context.Context) (map[string]bool, error)
	Keys     func(ctx context.Context) ([]KeyTrouble, error)
}

var (
	stuckCollecting sync.Mutex
	stuckWork       = prometheus.NewDesc("taskiem_stuck_work", "Work that has waited too long, such as orders not taken in, by kind, and how loud its alarm is (page, ticket, none).",
		[]string{"kind", "alarm"}, nil)
	serviceFailing = prometheus.NewDesc("taskiem_service_failing", "1 when a connected service has not answered for most calls of more than one business in the last hour, by connector.",
		[]string{"connector"}, nil)
	keyTrouble = prometheus.NewDesc("taskiem_server_key_trouble", "1 when one of the server's own keys or models does not work or ends within a week (urgent yes), or ends within a month (urgent no), by key.",
		[]string{"key", "urgent"}, nil)
)

func (c StuckCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- stuckWork
	ch <- serviceFailing
	ch <- keyTrouble
}

func (c StuckCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, done, ok := collecting(&stuckCollecting)
	if !ok {
		return
	}
	defer done()
	bit := func(b bool) float64 {
		if b {
			return 1
		}
		return 0
	}
	if work, err := c.Work(ctx); err == nil {
		for _, w := range work {
			ch <- prometheus.MustNewConstMetric(stuckWork, prometheus.GaugeValue, float64(w.N), w.Kind, w.Alarm)
		}
	}
	if services, err := c.Services(ctx); err == nil {
		for name, failing := range services {
			ch <- prometheus.MustNewConstMetric(serviceFailing, prometheus.GaugeValue, bit(failing), name)
		}
	}
	if keys, err := c.Keys(ctx); err == nil {
		for _, k := range keys {
			ch <- prometheus.MustNewConstMetric(keyTrouble, prometheus.GaugeValue, bit(k.Bad), k.Name, "yes")
			ch <- prometheus.MustNewConstMetric(keyTrouble, prometheus.GaugeValue, bit(k.Warns), k.Name, "no")
		}
	}
}
