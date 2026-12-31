package telemetry

import (
	"context"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

// ChannelDown is how one of the services that carry messages is.
type ChannelDown struct {
	Name string
	// Main is that sign-in codes or most messages go by it.
	Main bool
	// Down is that it does not answer or refuses messages; Warns that it is
	// about to, as when its money runs out.
	Down, Warns bool
}

// ChannelCollector reports the services that carry messages
// (docs/runbooks/message-channels.md), read when Prometheus scrapes. As the
// jobs, every pod says the same. Read is channelwatch.States.
type ChannelCollector struct {
	Read func(ctx context.Context) ([]ChannelDown, error)
}

var (
	channelsCollecting sync.Mutex
	channelDown        = prometheus.NewDesc("taskiem_channel_down", "1 when a service that carries messages does not answer, refuses them or is no longer set up, by channel, and whether sign-in codes or most messages go by it (yes, no).",
		[]string{"channel", "main"}, nil)
	channelWarns = prometheus.NewDesc("taskiem_channel_warns", "1 when a service that carries messages works and will not for long: its money runs out, or Meta warns of the number, by channel.",
		[]string{"channel"}, nil)
)

func (c ChannelCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- channelDown
	ch <- channelWarns
}

func (c ChannelCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, done, ok := collecting(&channelsCollecting)
	if !ok {
		return
	}
	defer done()
	list, err := c.Read(ctx)
	if err != nil {
		return
	}
	bit := func(b bool) float64 {
		if b {
			return 1
		}
		return 0
	}
	for _, x := range list {
		main := "no"
		if x.Main {
			main = "yes"
		}
		ch <- prometheus.MustNewConstMetric(channelDown, prometheus.GaugeValue, bit(x.Down), x.Name, main)
		ch <- prometheus.MustNewConstMetric(channelWarns, prometheus.GaugeValue, bit(x.Warns), x.Name)
	}
}
