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
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

var (
	Registry = prometheus.NewRegistry()

	// Operational Pool Metrics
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

	// Stream Pool Metrics
	StreamPoolHits = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_stream_pool_hits_total",
		Help: "Total number of stream connection pool hits",
	})
	StreamPoolMisses = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_stream_pool_misses_total",
		Help: "Total number of stream connection pool misses",
	})
	StreamPoolTimeouts = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_stream_pool_timeouts_total",
		Help: "Total number of stream connection pool timeouts",
	})
	StreamPoolTotalConns = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_stream_pool_conns_total",
		Help: "Total number of connections in the stream pool",
	})
	StreamPoolIdleConns = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_stream_pool_idle_conns",
		Help: "Number of idle connections in the stream pool",
	})
	StreamPoolStaleConns = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_proxy_stream_pool_stale_conns",
		Help: "Number of stale connections in the stream pool",
	})
)

func init() {
	Registry.MustRegister(PoolHits)
	Registry.MustRegister(PoolMisses)
	Registry.MustRegister(PoolTimeouts)
	Registry.MustRegister(PoolTotalConns)
	Registry.MustRegister(PoolIdleConns)
	Registry.MustRegister(PoolStaleConns)

	Registry.MustRegister(StreamPoolHits)
	Registry.MustRegister(StreamPoolMisses)
	Registry.MustRegister(StreamPoolTimeouts)
	Registry.MustRegister(StreamPoolTotalConns)
	Registry.MustRegister(StreamPoolIdleConns)
	Registry.MustRegister(StreamPoolStaleConns)
}

func UpdatePoolMetrics() {
	if cache.Global == nil {
		return
	}

	// Update Operational Pool
	if client := cache.Global.GetClient(); client != nil {
		stats := client.PoolStats()
		PoolHits.Set(float64(stats.Hits))
		PoolMisses.Set(float64(stats.Misses))
		PoolTimeouts.Set(float64(stats.Timeouts))
		PoolTotalConns.Set(float64(stats.TotalConns))
		PoolIdleConns.Set(float64(stats.IdleConns))
		PoolStaleConns.Set(float64(stats.StaleConns))
	} else if clusterClient := cache.Global.GetClusterClient(); clusterClient != nil {
		stats := clusterClient.PoolStats()
		PoolHits.Set(float64(stats.Hits))
		PoolMisses.Set(float64(stats.Misses))
		PoolTimeouts.Set(float64(stats.Timeouts))
		PoolTotalConns.Set(float64(stats.TotalConns))
		PoolIdleConns.Set(float64(stats.IdleConns))
		PoolStaleConns.Set(float64(stats.StaleConns))
	}

	// Update Stream Pool
	if streamClient := cache.Global.GetStreamClient(); streamClient != nil {
		stats := streamClient.PoolStats()
		StreamPoolHits.Set(float64(stats.Hits))
		StreamPoolMisses.Set(float64(stats.Misses))
		StreamPoolTimeouts.Set(float64(stats.Timeouts))
		StreamPoolTotalConns.Set(float64(stats.TotalConns))
		StreamPoolIdleConns.Set(float64(stats.IdleConns))
		StreamPoolStaleConns.Set(float64(stats.StaleConns))
	} else if streamClusterClient := cache.Global.GetStreamClusterClient(); streamClusterClient != nil {
		stats := streamClusterClient.PoolStats()
		StreamPoolHits.Set(float64(stats.Hits))
		StreamPoolMisses.Set(float64(stats.Misses))
		StreamPoolTimeouts.Set(float64(stats.Timeouts))
		StreamPoolTotalConns.Set(float64(stats.TotalConns))
		StreamPoolIdleConns.Set(float64(stats.IdleConns))
		StreamPoolStaleConns.Set(float64(stats.StaleConns))
	}
}

func StartPoolStatsLogger(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			UpdatePoolMetrics()

			if cache.Global == nil {
				continue
			}
			if client := cache.Global.GetClient(); client != nil {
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
			if streamClient := cache.Global.GetStreamClient(); streamClient != nil {
				stats := streamClient.PoolStats()
				log.Info().
					Uint32("stream_hits", stats.Hits).
					Uint32("stream_misses", stats.Misses).
					Uint32("stream_timeouts", stats.Timeouts).
					Uint32("stream_total_conns", stats.TotalConns).
					Uint32("stream_idle_conns", stats.IdleConns).
					Uint32("stream_stale_conns", stats.StaleConns).
					Msg("redis stream pool stats")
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

func StartWatchdog(interval time.Duration, maxFailures int, poolSize int) {
	log.Info().
		Dur("interval", interval).
		Int("max_consecutive_failures", maxFailures).
		Int("monitored_pool_size", poolSize).
		Msg("Starting auto-recovery connection pool watchdog")

	ticker := time.NewTicker(interval)
	go func() {
		consecutiveFailures := 0
		var lastTimeouts uint32 = 0

		for range ticker.C {
			if cache.Global == nil {
				continue
			}

			var stats *redis.PoolStats
			var pingErr error

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			if client := cache.Global.GetClient(); client != nil {
				stats = client.PoolStats()
				_, pingErr = client.Ping(ctx).Result()
			} else if clusterClient := cache.Global.GetClusterClient(); clusterClient != nil {
				stats = clusterClient.PoolStats()
				_, pingErr = clusterClient.Ping(ctx).Result()
			}
			cancel()

			if stats == nil {
				continue
			}

			// Condition: Idle connections are 0, total connections reached configured PoolSize,
			// and either Ping failed/timed out or new pool timeouts are accumulating.
			isStarved := (stats.IdleConns == 0 && stats.TotalConns >= uint32(poolSize))
			hasTimeouts := (stats.Timeouts > lastTimeouts || pingErr != nil)

			if isStarved && hasTimeouts {
				consecutiveFailures++
				log.Warn().
					Int("failure_count", consecutiveFailures).
					Int("max_allowed", maxFailures).
					Uint32("total_conns", stats.TotalConns).
					Uint32("idle_conns", stats.IdleConns).
					Uint32("pool_timeouts", stats.Timeouts).
					Err(pingErr).
					Msg("Auto-recovery watchdog: connection pool starvation/deadlock detected")

				if consecutiveFailures >= maxFailures {
					log.Fatal().
						Int("consecutive_failures", consecutiveFailures).
						Uint32("total_conns", stats.TotalConns).
						Uint32("idle_conns", stats.IdleConns).
						Uint32("pool_timeouts", stats.Timeouts).
						Msg("FATAL: connection pool deadlock threshold reached. Exiting for container restart.")
				}
			} else {
				if consecutiveFailures > 0 {
					log.Info().
						Int("previous_failures", consecutiveFailures).
						Uint32("idle_conns", stats.IdleConns).
						Msg("Auto-recovery watchdog: connection pool recovered")
				}
				consecutiveFailures = 0
			}

			lastTimeouts = stats.Timeouts
		}
	}()
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	healthy := false
	var err error
	var poolStats *redis.PoolStats

	if cache.Global != nil {
		if client := cache.Global.GetClient(); client != nil {
			poolStats = client.PoolStats()
			_, err = client.Ping(ctx).Result()
			healthy = (err == nil)
		} else if clusterClient := cache.Global.GetClusterClient(); clusterClient != nil {
			poolStats = clusterClient.PoolStats()
			_, err = clusterClient.Ping(ctx).Result()
			healthy = (err == nil)
		}
	}

	if poolStats != nil && poolStats.IdleConns == 0 && err != nil {
		healthy = false
	}

	if healthy {
		w.WriteHeader(http.StatusOK)
		resp := map[string]interface{}{
			"status":  "ok",
			"backend": "connected",
		}
		if poolStats != nil {
			resp["idle_conns"] = poolStats.IdleConns
			resp["total_conns"] = poolStats.TotalConns
		}
		json.NewEncoder(w).Encode(resp)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		errStr := "not initialized"
		if err != nil {
			errStr = err.Error()
		}
		resp := map[string]interface{}{
			"status":        "unhealthy",
			"backend_error": errStr,
		}
		if poolStats != nil {
			resp["idle_conns"] = poolStats.IdleConns
			resp["total_conns"] = poolStats.TotalConns
			resp["timeouts"] = poolStats.Timeouts
		}
		json.NewEncoder(w).Encode(resp)
	}
}
