package collectors

import (
	"github.com/prometheus/client_golang/prometheus"
)

// Collector is the interface that all collectors must implement
type Collector interface {
	// Name returns the unique name of the collector
	Name() string

	// Collect implements the prometheus.Collector interface
	Collect(ch chan<- prometheus.Metric)

	// Describe implements the prometheus.Collector interface
	Describe(ch chan<- *prometheus.Desc)
}
