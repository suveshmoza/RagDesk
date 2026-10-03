package config

import (
	"fmt"
	"os"
	"strings"
)

type Observability struct {
	MetricsAddr string
	ServiceName string
	Endpoint    string
}

func loadObservability() Observability {
	return Observability{
		MetricsAddr: getenv("METRICS_ADDR", ":9091"),
		ServiceName: getenv("OTEL_SERVICE_NAME", "ragdesk"),
		Endpoint:    os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
	}
}

func (o Observability) Validate() error {
	if strings.TrimSpace(o.MetricsAddr) == "" {
		return fmt.Errorf("METRICS_ADDR must not be empty")
	}
	if strings.TrimSpace(o.ServiceName) == "" {
		return fmt.Errorf("OTEL_SERVICE_NAME must not be empty")
	}
	return nil
}
