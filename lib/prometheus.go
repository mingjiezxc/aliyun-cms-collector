package lib

import (
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	PrometheusRegistry        = prometheus.NewRegistry()
	PrometheusRegistryMap     = make(map[string]map[string]map[string]*prometheus.GaugeVec)
	PrometheusRegistryMapTime = make(map[string]map[string]map[string]time.Time)
	PrometheusRegistryChan    = make(chan PrometheusRegistryItem, 300000)

	PrometheusRegistryNamespaceChan = make(map[string]chan PrometheusRegistryItem)
)

// PrometheusRegistryItem represents a single data point to be registered with Prometheus.
type PrometheusRegistryItem struct {
	Namespace  string
	Name       string
	Tags       map[string]string
	Finds      map[string]float64
	Time       time.Time
	IgnoreTags []string
}

// PrometheusRegistryData continuously listens for incoming metrics and routes them to namespace-specific channels.
func PrometheusRegistryData() {
	for {
		select {
		case v := <-PrometheusRegistryChan:
			if _, ok := PrometheusRegistryNamespaceChan[v.Namespace]; !ok {
				PrometheusRegistryNamespaceChan[v.Namespace] = make(chan PrometheusRegistryItem, 100000)
				// Check and initialize PrometheusRegistryMap if needed
				if _, ok := PrometheusRegistryMap[v.Namespace]; !ok {
					PrometheusRegistryMap[v.Namespace] = make(map[string]map[string]*prometheus.GaugeVec)
					PrometheusRegistryMapTime[v.Namespace] = make(map[string]map[string]time.Time)
				}

				go PrometheusRegistryNamespaceJob(v.Namespace)
			}

			PrometheusRegistryNamespaceChan[v.Namespace] <- v
		}
	}
}

// PrometheusRegistryNamespaceJob processes metrics for a specific namespace.
func PrometheusRegistryNamespaceJob(namespace string) {
	for {
		select {
		case v := <-PrometheusRegistryNamespaceChan[namespace]:
			PrometheusAddPoint(v)
		}
	}
}

// PrometheusRun starts the HTTP server to expose metrics.
func PrometheusRun() {
	http.Handle(
		"/metrics", promhttp.HandlerFor(
			PrometheusRegistry,
			promhttp.HandlerOpts{
				EnableOpenMetrics: true,
			}),
	)
	// To test: curl -H 'Accept: application/openmetrics-text' localhost:8532/metrics
	log.Fatalln(http.ListenAndServe(":8532", nil))
}

// PrometheusAddPoint adds a data point to the Prometheus registry, updating the corresponding GaugeVec.
func PrometheusAddPoint(p PrometheusRegistryItem) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("PrometheusAddPoint panic:%v, data:%#v", r, p)
		}
	}()

	name := strings.ReplaceAll(p.Name, ".", "_")

	// Check and initialize maps for the metric name if needed
	if _, ok := PrometheusRegistryMap[p.Namespace][name]; !ok {
		PrometheusRegistryMap[p.Namespace][name] = make(map[string]*prometheus.GaugeVec)
		PrometheusRegistryMapTime[p.Namespace][name] = make(map[string]time.Time)
	}

	// Extract and sort label keys and values
	keys := make([]string, 0, len(p.Tags))
	values := make([]string, 0, len(p.Tags))
	for k := range p.Tags {
		var ignore bool
		for _, i := range p.IgnoreTags {
			if k == i {
				ignore = true
				break
			}
		}
		if ignore {
			continue
		}

		keys = append(keys, k)
	}

	sort.Strings(keys)
	for _, v := range keys {
		values = append(values, p.Tags[v])
	}

	// Register the metric if it hasn't been registered yet
	for find := range p.Finds {
		if _, ok := PrometheusRegistryMap[p.Namespace][name][find]; !ok {
			collector := prometheus.NewGaugeVec(prometheus.GaugeOpts{
				Namespace: p.Namespace,
				Subsystem: name,
				Name:      find,
				Help:      fmt.Sprintf("%s %s %s api", p.Namespace, name, find),
			}, keys)

			PrometheusRegistryMap[p.Namespace][name][find] = collector
			if err := PrometheusRegistry.Register(collector); err != nil {
				log.Printf("PrometheusRegistry.Register err: %s", err)
			}
		}
	}

	// Update the metric values
	for find, value := range p.Finds {
		// Only update if the new data point is more recent
		if PrometheusRegistryMapTime[p.Namespace][name][find].After(p.Time) {
			continue
		}
		PrometheusRegistryMap[p.Namespace][name][find].WithLabelValues(values...).Set(value)
	}

	// Update the last recorded time
	for find := range p.Finds {
		PrometheusRegistryMapTime[p.Namespace][name][find] = p.Time
	}
}
