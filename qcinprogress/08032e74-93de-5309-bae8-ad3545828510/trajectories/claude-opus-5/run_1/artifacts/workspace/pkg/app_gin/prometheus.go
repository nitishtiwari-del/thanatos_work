package app_gin

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/httperror"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

const (
	_           = iota // ignore first value by assigning to blank identifier
	bKB float64 = 1 << (10 * iota)
	bMB
)

// sizeBuckets are the buckets for the request/response size. Here we define a
// spectrum from 1KB through 1MB up to 10MB.
var sizeBuckets = []float64{1.0 * bKB, 2.0 * bKB, 5.0 * bKB, 10.0 * bKB, 100 * bKB, 500 * bKB, 1.0 * bMB, 2.5 * bMB, 5.0 * bMB, 10.0 * bMB}

// metricsLabels are the labels reported for every request metric.
var metricsLabels = []string{"code", "method", "host", "url"}

// metricsMiddleware collects the default request metrics of the given subsystem
// and registers them with the default prometheus registerer.
func metricsMiddleware(subsystem string) gin.HandlerFunc {
	registerer := prometheus.DefaultRegisterer

	requestCount := registerCollector(registerer, prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: subsystem,
			Name:      "requests_total",
			Help:      "How many HTTP requests processed, partitioned by status code and HTTP method.",
		},
		metricsLabels,
	))

	requestDuration := registerCollector(registerer, prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Subsystem: subsystem,
			Name:      "request_duration_seconds",
			Help:      "The HTTP request latencies in seconds.",
			Buckets:   prometheus.DefBuckets,
		},
		metricsLabels,
	))

	responseSize := registerCollector(registerer, prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Subsystem: subsystem,
			Name:      "response_size_bytes",
			Help:      "The HTTP response sizes in bytes.",
			Buckets:   sizeBuckets,
		},
		metricsLabels,
	))

	requestSize := registerCollector(registerer, prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Subsystem: subsystem,
			Name:      "request_size_bytes",
			Help:      "The HTTP request sizes in bytes.",
			Buckets:   sizeBuckets,
		},
		metricsLabels,
	))

	return func(c *gin.Context) {
		requestSizeBytes := computeApproximateRequestSize(c.Request)

		start := time.Now()
		c.Next()
		elapsed := float64(time.Since(start)) / float64(time.Second)

		url := c.FullPath() // contains the route path ala `/users/:id`
		if url == "" {
			// the path is empty when the router did not find any matching route, in
			// this case we use the actual path of the request to have some distinction
			url = c.Request.URL.Path
		}

		values := []string{
			strconv.Itoa(responseStatus(c)),
			c.Request.Method,
			c.Request.Host,
			url,
		}

		responseSizeBytes := c.Writer.Size()
		if responseSizeBytes < 0 {
			responseSizeBytes = 0
		}

		requestDuration.WithLabelValues(values...).Observe(elapsed)
		requestCount.WithLabelValues(values...).Inc()
		requestSize.WithLabelValues(values...).Observe(float64(requestSizeBytes))
		responseSize.WithLabelValues(values...).Observe(float64(responseSizeBytes))
	}
}

// registerCollector registers a collector with the registerer and returns the
// collector that is in use afterwards, which is the already registered one when
// the same metric was registered by an engine created before.
func registerCollector[T prometheus.Collector](registerer prometheus.Registerer, collector T) T {
	err := registerer.Register(collector)
	if err == nil {
		return collector
	}

	var alreadyRegistered prometheus.AlreadyRegisteredError
	if errors.As(err, &alreadyRegistered) {
		if existing, ok := alreadyRegistered.ExistingCollector.(T); ok {
			return existing
		}
	}

	panic(err)
}

// responseStatus returns the status code the request is answered with, including
// the code of an error that is rendered once the chain unwinds.
func responseStatus(c *gin.Context) int {
	status := c.Writer.Status()

	if len(c.Errors) == 0 {
		return status
	}

	var httpError *httperror.HTTPError
	if errors.As(c.Errors[0].Err, &httpError) {
		status = httpError.Code
	}

	if status == 0 || status == http.StatusOK {
		status = http.StatusInternalServerError
	}

	return status
}

func computeApproximateRequestSize(r *http.Request) int {
	s := 0
	if r.URL != nil {
		s = len(r.URL.Path)
	}

	s += len(r.Method)
	s += len(r.Proto)

	for name, values := range r.Header {
		s += len(name)

		for _, value := range values {
			s += len(value)
		}
	}

	s += len(r.Host)

	// N.B. r.Form and r.MultipartForm are assumed to be included in r.URL.

	if r.ContentLength != -1 {
		s += int(r.ContentLength)
	}

	return s
}
