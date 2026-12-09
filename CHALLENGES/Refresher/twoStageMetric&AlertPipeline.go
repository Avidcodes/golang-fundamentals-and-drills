package main

import "fmt"

type MetricReading struct {
	Host     string
	CPUUsage float64
}

type Alert struct {
	Host, Severity, Summary string
}

func collectMetrics(in chan<- MetricReading) {
	allMetricReadings := []MetricReading{
		{Host: "web-node-01", CPUUsage: 42.5},
		{Host: "db-replica-01", CPUUsage: 80.0},
		{Host: "worker-node-02", CPUUsage: 87.3},
		{Host: "auth-service-01", CPUUsage: 96.8},
		{Host: "cache-node-01", CPUUsage: 19.2},
		{Host: "api-gateway-01", CPUUsage: 95.1},
	}

	for _, metric := range allMetricReadings {
		in <- metric
	}

	close(in)
}

func evaluateMetrics(in <-chan MetricReading, out chan<- Alert) {
	for metricReading := range in {
		if metricReading.CPUUsage > 80.0 {
			if metricReading.CPUUsage > 95.0 {
				out <- Alert{Host: metricReading.Host, Severity: "CRITICAL", Summary: fmt.Sprintf("HOST: %s\nCPU USAGE: %.2f\nSEVERITY: CRITICAL", metricReading.Host, metricReading.CPUUsage)}
			} else {
				out <- Alert{Host: metricReading.Host, Severity: "HIGH", Summary: fmt.Sprintf("HOST: %s\nCPU USAGE: %.2f\nSEVERITY: HIGH", metricReading.Host, metricReading.CPUUsage)}
			}
		}
	}

	close(out)
}

func main() {
	in := make(chan MetricReading)
	out := make(chan Alert)

	go collectMetrics(in)
	go evaluateMetrics(in, out)

	evaluatedMetrics := out

	totalAlertsTriggered := 0

	for metric := range evaluatedMetrics {
		totalAlertsTriggered++
		fmt.Println(metric)
	}

	fmt.Printf("TOTAL NUMBER OF ALERTS: %d\n", totalAlertsTriggered)
}
