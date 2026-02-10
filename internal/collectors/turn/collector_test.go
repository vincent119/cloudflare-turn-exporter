package turn

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/vincent119/cloudflare-turn-exporter/internal/infra/cloudflare"
	"github.com/vincent119/zlogger"
)

func TestCollector_Name(t *testing.T) {
	logger, _ := zlogger.NewDevelopment()
	client := cloudflare.NewClient("dummy-token", "dummy-account")
	collector := NewCollector(client, logger, "dummy-account")

	if collector.Name() != "turn" {
		t.Errorf("expected collector name 'turn', got '%s'", collector.Name())
	}
}

func TestCollector_Describe(t *testing.T) {
	logger, _ := zlogger.NewDevelopment()
	client := cloudflare.NewClient("dummy-token", "dummy-account")
	collector := NewCollector(client, logger, "dummy-account")

	ch := make(chan *prometheus.Desc, 3)
	go func() {
		collector.Describe(ch)
		close(ch)
	}()

	count := 0
	for range ch {
		count++
	}

	if count != 3 {
		t.Errorf("expected 3 metric descriptions, got %d", count)
	}
}

// Note: Testing Collect() requires mocking the HTTP client or Cloudflare Client.
// Since we don't have a mock generation tool setup in this environment yet,
// we skip the complex interaction test for now and rely on manual verification
// or future integration tests.
