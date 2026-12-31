package telemetry

import (
	"context"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

// MoneyCollector reports the money alarms nobody has dealt with
// (docs/runbooks/money-alarms.md), read when Prometheus scrapes. They are the database's, not the pod's: every pod
// says the same. Read is moneywatch.Read, which this package cannot import.
type MoneyCollector struct {
	Read func(ctx context.Context) (map[string]int, error)
}

var moneyCollecting sync.Mutex

var moneyAlarms = prometheus.NewDesc("taskiem_money_alarms_open", "Money alarms nobody has dealt with, by kind.", []string{"kind"}, nil)

func (c MoneyCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- moneyAlarms
}

func (c MoneyCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, done, ok := collecting(&moneyCollecting)
	if !ok {
		return
	}
	defer done()
	alarms, err := c.Read(ctx)
	if err != nil {
		return
	}
	for kind, n := range alarms {
		ch <- prometheus.MustNewConstMetric(moneyAlarms, prometheus.GaugeValue, float64(n), kind)
	}
}
