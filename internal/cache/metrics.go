package cache

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/a1i6ek/authentication/internal/brand"
)

// Collector reports both databases' connection pools, read as Prometheus
// scrapes, so nothing counts between scrapes.
func (r *Redis) Collector() prometheus.Collector {
	return poolCollector{redis: r}
}

type poolCollector struct{ redis *Redis }

var (
	poolConnections = prometheus.NewDesc(brand.Slug+"_redis_pool_connections",
		"Connections in the pool, by database and state: idle or in use.", []string{"database", "state"}, nil)
	poolHits = prometheus.NewDesc(brand.Slug+"_redis_pool_hits_total",
		"Times a free connection was found in the pool, by database.", []string{"database"}, nil)
	poolMisses = prometheus.NewDesc(brand.Slug+"_redis_pool_misses_total",
		"Times a new connection had to be made, by database.", []string{"database"}, nil)
	poolTimeouts = prometheus.NewDesc(brand.Slug+"_redis_pool_timeouts_total",
		"Times waiting for a connection timed out, by database.", []string{"database"}, nil)
)

func (poolCollector) Describe(descs chan<- *prometheus.Desc) {
	for _, desc := range []*prometheus.Desc{poolConnections, poolHits, poolMisses, poolTimeouts} {
		descs <- desc
	}
}

func (p poolCollector) Collect(metrics chan<- prometheus.Metric) {
	for _, c := range p.redis.Databases() {
		stats := c.client.PoolStats()
		metrics <- prometheus.MustNewConstMetric(poolConnections, prometheus.GaugeValue, float64(stats.IdleConns), c.name, "idle")
		metrics <- prometheus.MustNewConstMetric(poolConnections, prometheus.GaugeValue, float64(stats.TotalConns-stats.IdleConns), c.name, "in_use")
		metrics <- prometheus.MustNewConstMetric(poolHits, prometheus.CounterValue, float64(stats.Hits), c.name)
		metrics <- prometheus.MustNewConstMetric(poolMisses, prometheus.CounterValue, float64(stats.Misses), c.name)
		metrics <- prometheus.MustNewConstMetric(poolTimeouts, prometheus.CounterValue, float64(stats.Timeouts), c.name)
	}
}
