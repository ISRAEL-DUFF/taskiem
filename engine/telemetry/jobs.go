package telemetry

import (
	"context"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

// JobStopped is whether a background job has stopped.
type JobStopped struct {
	Name           string
	Money, Stopped bool
}

// JobCollector reports the background jobs that stopped
// (docs/runbooks/background-jobs.md), read when Prometheus scrapes. They are
// the database's, not the pod's: every pod says the same. Read is
// jobwatch.States, which this package cannot import.
type JobCollector struct {
	Read func(ctx context.Context) ([]JobStopped, error)
}

var jobsCollecting sync.Mutex

var jobStopped = prometheus.NewDesc("taskiem_job_stopped", "1 when a background job has not finished a round for too long, by job, and whether it moves or counts money (yes, no).",
	[]string{"background_job", "money"}, nil)

func (c JobCollector) Describe(ch chan<- *prometheus.Desc) { ch <- jobStopped }

func (c JobCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, done, ok := collecting(&jobsCollecting)
	if !ok {
		return
	}
	defer done()
	list, err := c.Read(ctx)
	if err != nil {
		return
	}
	for _, j := range list {
		v, money := 0.0, "no"
		if j.Stopped {
			v = 1
		}
		if j.Money {
			money = "yes"
		}
		ch <- prometheus.MustNewConstMetric(jobStopped, prometheus.GaugeValue, v, j.Name, money)
	}
}
