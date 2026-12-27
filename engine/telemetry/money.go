package telemetry

import (
	"context"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

// MoneyCollector reports the money alarms nobody has dealt with and the
// money jobs that stopped (docs/runbooks/money-alarms.md), read when
// Prometheus scrapes. They are the database's, not the pod's: every pod
// says the same. Read is moneywatch.Read, which this package cannot import.
type MoneyCollector struct {
	Read func(ctx context.Context) (alarms map[string]int, stopped map[string]bool, err error)
}

var moneyCollecting sync.Mutex

var (
	moneyAlarms  = prometheus.NewDesc("taskiem_money_alarms_open", "Money alarms nobody has dealt with, by kind.", []string{"kind"}, nil)
	moneyStopped = prometheus.NewDesc("taskiem_money_job_stopped", "1 when a background job that moves or counts money has not finished a round for too long, by job.", []string{"money_job"}, nil)
)

func (c MoneyCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- moneyAlarms
	ch <- moneyStopped
}

func (c MoneyCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, done, ok := collecting(&moneyCollecting)
	if !ok {
		return
	}
	defer done()
	alarms, stopped, err := c.Read(ctx)
	if err != nil {
		return
	}
	for kind, n := range alarms {
		ch <- prometheus.MustNewConstMetric(moneyAlarms, prometheus.GaugeValue, float64(n), kind)
	}
	for job, s := range stopped {
		v := 0.0
		if s {
			v = 1
		}
		ch <- prometheus.MustNewConstMetric(moneyStopped, prometheus.GaugeValue, v, job)
	}
}
