package main

import (
	"math/rand"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requests = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "app_requests_total",
			Help: "Total requests",
		},
	)

	duration = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "app_request_duration_seconds",
			Help:    "Request duration",
			Buckets: []float64{0.1, 0.3, 0.5, 1, 2, 5},
		},
	)
)

func handler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// simulate work
	time.Sleep(time.Duration(rand.Intn(300)) * time.Millisecond)

	requests.Inc()
	duration.Observe(time.Since(start).Seconds())

	w.Write([]byte("OK\n"))
}

func main() {
	rand.Seed(time.Now().UnixNano())

	prometheus.MustRegister(requests)
	prometheus.MustRegister(duration)

	http.HandleFunc("/", handler)
	http.Handle("/metrics", promhttp.Handler())

	http.ListenAndServe(":8080", nil)
}