package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"redis-proxy/cache"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
)

var (
	Registry = prometheus.NewRegistry()

	PoolHits = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_pool_hits_total",
		Help: "Total number of connection pool hits",
	})
	PoolMisses = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_pool_misses_total",
		Help: "Total number of connection pool misses",
	})
	PoolTimeouts = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_pool_timeouts_total",
		Help: "Total number of connection pool timeouts",
	})
	PoolTotalConns = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_pool_conns_total",
		Help: "Total number of connections in the pool",
	})
	PoolIdleConns = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_pool_idle_conns",
		Help: "Number of idle connections in the pool",
	})
	PoolStaleConns = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_pool_stale_conns",
		Help: "Number of stale connections in the pool",
	})
)

func init() {
	Registry.MustRegister(PoolHits)
	Registry.MustRegister(PoolMisses)
	Registry.MustRegister(PoolTimeouts)
	Registry.MustRegister(PoolTotalConns)
	Registry.MustRegister(PoolIdleConns)
	Registry.MustRegister(PoolStaleConns)
}

func UpdatePoolMetrics() {
	if cache.Global == nil {
		return
	}
	client := cache.Global.GetClient()
	if client == nil {
		clusterClient := cache.Global.GetClusterClient()
		if clusterClient != nil {
			stats := clusterClient.PoolStats()
			PoolHits.Set(float64(stats.Hits))
			PoolMisses.Set(float64(stats.Misses))
			PoolTimeouts.Set(float64(stats.Timeouts))
			PoolTotalConns.Set(float64(stats.TotalConns))
			PoolIdleConns.Set(float64(stats.IdleConns))
			PoolStaleConns.Set(float64(stats.StaleConns))
		}
		return
	}
	stats := client.PoolStats()
	PoolHits.Set(float64(stats.Hits))
	PoolMisses.Set(float64(stats.Misses))
	PoolTimeouts.Set(float64(stats.Timeouts))
	PoolTotalConns.Set(float64(stats.TotalConns))
	PoolIdleConns.Set(float64(stats.IdleConns))
	PoolStaleConns.Set(float64(stats.StaleConns))
}

func StartPoolStatsLogger(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			UpdatePoolMetrics()

			if cache.Global == nil {
				continue
			}
			client := cache.Global.GetClient()
			if client != nil {
				stats := client.PoolStats()
				log.Info().
					Uint32("hits", stats.Hits).
					Uint32("misses", stats.Misses).
					Uint32("timeouts", stats.Timeouts).
					Uint32("total_conns", stats.TotalConns).
					Uint32("idle_conns", stats.IdleConns).
					Uint32("stale_conns", stats.StaleConns).
					Msg("redis connection pool stats")
			}
		}
	}()
}

func StartHTTPServer(port string) {
	mux := http.NewServeMux()

	// Minimal Prometheus Metrics Endpoint using isolated Registry
	mux.Handle("/metrics", promhttp.HandlerFor(Registry, promhttp.HandlerOpts{}))

	// Health Endpoint
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/healthz", healthHandler)

	addr := fmt.Sprintf(":%s", port)
	log.Info().Msgf("Metrics and Health HTTP server listening on %s", addr)

	go func() {
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Error().Err(err).Msg("HTTP metrics server failed")
		}
	}()
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	healthy := false
	var err error

	if cache.Global != nil {
		if client := cache.Global.GetClient(); client != nil {
			_, err = client.Ping(ctx).Result()
			healthy = (err == nil)
		} else if clusterClient := cache.Global.GetClusterClient(); clusterClient != nil {
			_, err = clusterClient.Ping(ctx).Result()
			healthy = (err == nil)
		}
	}

	if healthy {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "ok",
			"backend": "connected",
		})
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		errStr := "not initialized"
		if err != nil {
			errStr = err.Error()
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":        "unhealthy",
			"backend_error": errStr,
		})
	}
}
