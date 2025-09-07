package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTP request metrics
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status_code"},
	)

	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// Transaction metrics
	TransactionsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "transactions_total",
			Help: "Total number of transactions",
		},
		[]string{"type", "status"},
	)

	TransactionAmount = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "transaction_amount",
			Help:    "Transaction amounts",
			Buckets: []float64{100, 500, 1000, 5000, 10000, 50000, 100000, 500000, 1000000},
		},
		[]string{"type"},
	)

	// Balance metrics
	BalanceTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "balance_total",
			Help: "Total balance across all users",
		},
		[]string{},
	)

	BalanceUsers = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "balance_users_count",
			Help: "Number of users with balances",
		},
		[]string{},
	)

	// Worker pool metrics
	WorkerPoolJobsProcessed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "worker_pool_jobs_processed_total",
			Help: "Total number of jobs processed by worker pool",
		},
		[]string{"status"},
	)

	WorkerPoolJobsInQueue = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "worker_pool_jobs_in_queue",
			Help: "Number of jobs currently in queue",
		},
		[]string{},
	)

	WorkerPoolActiveWorkers = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "worker_pool_active_workers",
			Help: "Number of active workers",
		},
		[]string{},
	)

	// Database metrics
	DatabaseConnections = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "database_connections",
			Help: "Number of database connections",
		},
		[]string{"state"},
	)

	DatabaseQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "database_query_duration_seconds",
			Help:    "Duration of database queries in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)
)
