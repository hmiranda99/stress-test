package runner

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRunReportCounts(t *testing.T) {
	var i int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i++
		// alterna status: 200, 500, 404...
		switch i % 3 {
		case 1:
			w.WriteHeader(http.StatusOK)
		case 2:
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	rep, err := Run(Config{
		URL:         srv.URL,
		Requests:    30,
		Concurrency: 5,
		Timeout:     5 * time.Second,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rep.TotalRequests != 30 {
		t.Fatalf("expected 30, got %d", rep.TotalRequests)
	}
	if rep.Status200 != 10 {
		t.Fatalf("expected 10 status200, got %d", rep.Status200)
	}
	if rep.StatusDistribution[http.StatusInternalServerError] != 10 {
		t.Fatalf("expected 10 status 500, got %d", rep.StatusDistribution[http.StatusInternalServerError])
	}
	if rep.StatusDistribution[http.StatusNotFound] != 10 {
		t.Fatalf("expected 10 status 404, got %d", rep.StatusDistribution[http.StatusNotFound])
	}
	if rep.TotalTime <= 0 {
		t.Fatalf("expected total time > 0")
	}
	if rep.Latency.P50 <= 0 || rep.Latency.P95 <= 0 || rep.Latency.P99 <= 0 {
		t.Fatalf("expected latency percentiles > 0")
	}
}
