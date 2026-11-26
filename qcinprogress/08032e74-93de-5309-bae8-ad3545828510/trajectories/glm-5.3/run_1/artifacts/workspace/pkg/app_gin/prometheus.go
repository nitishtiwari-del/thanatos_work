package app_gin

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/ginhttp"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

const prometheusSubsystem = "http"

// sizeBuckets is the buckets for the request/response size metrics: a spectrum
// from 1KB through 10MB.
var sizeBuckets = []float64{
	1024, 2 * 1024, 5 * 1024, 10 * 1024,
	100 * 1024, 500 * 1024, 1024 * 1024, 2.5 * 1024 * 1024, 5 * 1024 * 1024, 10 * 1024 * 1024,
}

// requestMetrics are the collectors of the request metrics. They are registered
// with the default Prometheus registry when the engine is created.
type requestMetrics struct {
	requestCount    *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
	responseSize    *prometheus.HistogramVec
	requestSize     *prometheus.HistogramVec
}

// newRequestMetrics creates the request metric collectors and registers them
// with the default registry.
func newRequestMetrics() *requestMetrics {
	labelNames := []string{"code", "method", "host", "url"}

	metrics := &requestMetrics{
		requestCount: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Subsystem: prometheusSubsystem,
				Name:      "requests_total",
				Help:      "How many HTTP requests processed, partitioned by status code and HTTP method.",
			},
			labelNames,
		),
		requestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Subsystem: prometheusSubsystem,
				Name:      "request_duration_seconds",
				Help:      "The HTTP request latencies in seconds.",
				// The prometheus defaults, which are for ~10s request length max:
				// []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}
				Buckets: prometheus.DefBuckets,
			},
			labelNames,
		),
		responseSize: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Subsystem: prometheusSubsystem,
				Name:      "response_size_bytes",
				Help:      "The HTTP response sizes in bytes.",
				Buckets:   sizeBuckets,
			},
			labelNames,
		),
		requestSize: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Subsystem: prometheusSubsystem,
				Name:      "request_size_bytes",
				Help:      "The HTTP request sizes in bytes.",
				Buckets:   sizeBuckets,
			},
			labelNames,
		),
	}

	metrics.requestCount = mustRegisterCounterVec(prometheus.Register, metrics.requestCount)
	metrics.requestDuration = mustRegisterHistogramVec(prometheus.Register, metrics.requestDuration)
	metrics.responseSize = mustRegisterHistogramVec(prometheus.Register, metrics.responseSize)
	metrics.requestSize = mustRegisterHistogramVec(prometheus.Register, metrics.requestSize)

	return metrics
}

// mustRegisterCounterVec registers the counter with the registerer. The
// collector already registered under the same name is reused, so a second
// engine of the same process shares the metrics of the first one instead of
// failing to start.
func mustRegisterCounterVec(register func(prometheus.Collector) error, collector *prometheus.CounterVec) *prometheus.CounterVec {
	if err := register(collector); err != nil {
		var alreadyRegistered prometheus.AlreadyRegisteredError
		if errors.As(err, &alreadyRegistered) {
			return alreadyRegistered.ExistingCollector.(*prometheus.CounterVec)
		}
		panic(err)
	}
	return collector
}

// mustRegisterHistogramVec registers the histogram with the registerer,
// reusing the collector already registered under the same name.
func mustRegisterHistogramVec(register func(prometheus.Collector) error, collector *prometheus.HistogramVec) *prometheus.HistogramVec {
	if err := register(collector); err != nil {
		var alreadyRegistered prometheus.AlreadyRegisteredError
		if errors.As(err, &alreadyRegistered) {
			return alreadyRegistered.ExistingCollector.(*prometheus.HistogramVec)
		}
		panic(err)
	}
	return collector
}

// prometheusMiddleware returns the middleware collecting the request metrics.
func (e *Engine) prometheusMiddleware() gin.HandlerFunc {
	metrics := newRequestMetrics()

	return func(c *gin.Context) {
		reqSz := computeApproximateRequestSize(c.Request)

		start := time.Now()
		c.Next()
		elapsed := float64(time.Since(start)) / float64(time.Second)

		// The route path of the request, e.g. /api/v1/user/:id/detail. It is
		// empty when the router did not find a matching route, in which case
		// the actual request path is used to keep some distinction in the
		// metrics.
		url := ginhttp.RoutePath(c)
		if url == "" {
			url = c.Request.URL.Path
		}

		status := c.Writer.Status()
		if err := pendingErrorFrom(c); err != nil {
			var httpError *ginhttp.HTTPError
			if errors.As(err, &httpError) {
				status = httpError.Code
			}
			if status == 0 || status == http.StatusOK {
				status = http.StatusInternalServerError
			}
		}

		values := []string{strconv.Itoa(status), c.Request.Method, c.Request.Host, url}

		metrics.requestDuration.WithLabelValues(values...).Observe(elapsed)
		metrics.requestCount.WithLabelValues(values...).Inc()
		metrics.requestSize.WithLabelValues(values...).Observe(float64(reqSz))
		metrics.responseSize.WithLabelValues(values...).Observe(float64(c.Writer.Size()))
	}
}

// computeApproximateRequestSize returns the approximate size of the request.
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
