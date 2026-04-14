package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requestCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"path", "method", "status"},
	)
	requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Histogram of response latency (seconds) of HTTP requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"path", "method"},
	)
)

func init() {
	prometheus.MustRegister(requestCount)
	prometheus.MustRegister(requestDuration)
	rand.Seed(time.Now().UnixNano())
}

func recordMetrics(path string, method string, status int, duration float64) {
	statusStr := fmt.Sprintf("%d", status)
	requestCount.WithLabelValues(path, method, statusStr).Inc()
	requestDuration.WithLabelValues(path, method).Observe(duration)
}

func handler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	
	// Simulate some processing time (random latency)
	lat := rand.Intn(600) // up to 600ms latency
	time.Sleep(time.Duration(lat) * time.Millisecond)

	status := http.StatusOK
	// Simulate occasional errors (5% chance of 500 error)
	if rand.Intn(100) < 5 {
		status = http.StatusInternalServerError
	}

	recordMetrics(r.URL.Path, r.Method, status, time.Since(start).Seconds())

	if status == http.StatusInternalServerError {
		http.Error(w, "Internal Server Error", status)
		return
	}

	w.WriteHeader(status)
	fmt.Fprintf(w, "Hello, World!\n Simulated Latency: %dms\n", lat)
}

func main() {
	http.HandleFunc("/", handler)
	http.Handle("/metrics", promhttp.Handler())

	fmt.Println("Starting sample app server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
