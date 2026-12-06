// Package metrics is what the server counts for Prometheus, served apart
// from the API on AUTH_METRICS_ADDR. Labels hold only bounded values — a
// route's pattern, a method, an action's name — never an address, an id or
// anything a caller typed.
package metrics

import (
	"net/http"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/a1i6ek/authentication/internal/brand"
)

// Registry holds every metric here, with the Go runtime's and the process's.
var Registry = newRegistry()

var (
	HTTPRequests = counter("http_requests_total",
		"Requests answered, by router, method, route pattern and status.",
		"router", "method", "route", "status")
	HTTPDuration = histogram("http_request_duration_seconds",
		"How long requests took to answer, by router, method and route pattern.",
		"router", "method", "route")

	Events = counter("events_total",
		"Entries written to the activity log, by action: sign-ins and their failures, tokens refused, every administrator's change.",
		"action")
	Tokens = counter("tokens_total",
		"Token requests, by grant type and outcome: issued, or the OAuth error.",
		"grant_type", "outcome")
	RateLimited = counter("rate_limited_total",
		"Requests refused for coming too often, by limit.",
		"limit")

	CacheReads = counter("cache_reads_total",
		"Reads of the Redis cache, by group and result: hit or miss.",
		"group", "result")
	Mail = counter("mail_total",
		"Mail handed to the SMTP server, by outcome: sent or failed.",
		"outcome")
	PhoneReports = counter("phone_reports_total",
		"Reports on codes sent, by channel and status: sent, delivered, read, failed or other.",
		"channel", "status")
	LogoutDeliveries = counter("logout_deliveries_total",
		"Back-channel logout notices posted, by outcome: delivered, retrying or abandoned.",
		"outcome")

	build = gauge("build_info", "Always 1, labelled with the running version.", "version")
)

func newRegistry() *prometheus.Registry {
	registry := prometheus.NewRegistry()
	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	return registry
}

func counter(name, help string, labels ...string) *prometheus.CounterVec {
	vec := prometheus.NewCounterVec(prometheus.CounterOpts{Namespace: brand.Slug, Name: name, Help: help}, labels)
	Registry.MustRegister(vec)
	return vec
}

func gauge(name, help string, labels ...string) *prometheus.GaugeVec {
	vec := prometheus.NewGaugeVec(prometheus.GaugeOpts{Namespace: brand.Slug, Name: name, Help: help}, labels)
	Registry.MustRegister(vec)
	return vec
}

func histogram(name, help string, labels ...string) *prometheus.HistogramVec {
	vec := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: brand.Slug, Name: name, Help: help, Buckets: prometheus.DefBuckets,
	}, labels)
	Registry.MustRegister(vec)
	return vec
}

// SetVersion labels build_info with the running version, once at start.
func SetVersion(version string) {
	build.Reset()
	build.WithLabelValues(version).Set(1)
}

var watching sync.Mutex

// Watch adds collectors of the app's own, such as its connection pools',
// in place of any that describe the same metrics: the newest app started
// in this process is the one measured.
func Watch(collectors ...prometheus.Collector) error {
	watching.Lock()
	defer watching.Unlock()
	for _, collector := range collectors {
		Registry.Unregister(collector)
		if err := Registry.Register(collector); err != nil {
			return err
		}
	}
	return nil
}

// Handler serves every metric in Prometheus's text format.
func Handler() http.Handler {
	return promhttp.HandlerFor(Registry, promhttp.HandlerOpts{Registry: Registry})
}
