package runner

import (
    "context"
    "errors"
    "fmt"
    "math"
    "net/http"
    "sort"
    "sync"
    "time"
)

type Config struct {
	URL         string
	Requests    int
	Concurrency int
	Timeout     time.Duration // opcional; se 0, usa 30s por request
}

type LatencyStats struct {
	Min time.Duration
	Max time.Duration
	Avg time.Duration
	P50 time.Duration
	P95 time.Duration
	P99 time.Duration
}

type Report struct {
	TotalTime          time.Duration
	TotalRequests      int
	Status200          int
	StatusDistribution map[int]int

	Latency LatencyStats
}

func (r Report) String() string {
	out := ""
	out += "===== Relatório do Teste de Carga =====\n"
	out += fmt.Sprintf("Tempo total: %s\n", r.TotalTime)
	out += fmt.Sprintf("Total de requests: %d\n", r.TotalRequests)
	out += fmt.Sprintf("Requests 200 OK: %d\n", r.Status200)
	out += "Distribuição de status:\n"

	// imprime ordenado por status
	var keys []int
	for k := range r.StatusDistribution {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	for _, code := range keys {
		out += fmt.Sprintf("  %d: %d\n", code, r.StatusDistribution[code])
	}

	out += "\nLatência (por request):\n"
	out += fmt.Sprintf("  min: %s\n", r.Latency.Min)
	out += fmt.Sprintf("  avg: %s\n", r.Latency.Avg)
	out += fmt.Sprintf("  p50: %s\n", r.Latency.P50)
	out += fmt.Sprintf("  p95: %s\n", r.Latency.P95)
	out += fmt.Sprintf("  p99: %s\n", r.Latency.P99)
	out += fmt.Sprintf("  max: %s\n", r.Latency.Max)

	out += "======================================\n"
	return out
}

type result struct {
	status  int
	latency time.Duration
	err     error
}

func Run(cfg Config) (Report, error) {
	if cfg.URL == "" {
		return Report{}, errors.New("URL é obrigatória")
	}
	if cfg.Requests <= 0 {
		return Report{}, errors.New("requests deve ser > 0")
	}
	if cfg.Concurrency <= 0 {
		return Report{}, errors.New("concurrency deve ser > 0")
	}
	if cfg.Concurrency > cfg.Requests {
		cfg.Concurrency = cfg.Requests
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	start := time.Now()

	jobs := make(chan struct{})
	results := make(chan result, cfg.Concurrency)

	var wg sync.WaitGroup
	client := &http.Client{Timeout: timeout}

	worker := func() {
		defer wg.Done()
		for range jobs {
			t0 := time.Now()

			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, cfg.URL, nil)
			if err != nil {
				results <- result{status: 0, latency: time.Since(t0), err: err}
				continue
			}
			resp, err := client.Do(req)
			lat := time.Since(t0)
			if err != nil {
				results <- result{status: 0, latency: lat, err: err}
				continue
			}
			_ = resp.Body.Close()
			results <- result{status: resp.StatusCode, latency: lat, err: nil}
		}
	}

	wg.Add(cfg.Concurrency)
	for i := 0; i < cfg.Concurrency; i++ {
		go worker()
	}

	// alimenta os jobs
	go func() {
		for i := 0; i < cfg.Requests; i++ {
			jobs <- struct{}{}
		}
		close(jobs)
	}()

	// fecha results quando workers terminarem
	go func() {
		wg.Wait()
		close(results)
	}()

	report := Report{
		TotalRequests:      cfg.Requests,
		StatusDistribution: map[int]int{},
	}

	latencies := make([]time.Duration, 0, cfg.Requests)

	for res := range results {
		// Para este desafio, consideramos qualquer request contado como realizado,
		// mesmo que tenha falhado por erro de rede; registramos como status 0.
		code := res.status
		report.StatusDistribution[code]++
		if code == http.StatusOK {
			report.Status200++
		}
		latencies = append(latencies, res.latency)
	}

	report.TotalTime = time.Since(start)
	report.Latency = computeLatency(latencies)

	return report, nil
}

func computeLatency(vals []time.Duration) LatencyStats {
	if len(vals) == 0 {
		return LatencyStats{}
	}

	// cópia para ordenar sem mutar o slice original (por segurança)
	sorted := append([]time.Duration(nil), vals...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	var sum time.Duration
	for _, v := range sorted {
		sum += v
	}

	return LatencyStats{
		Min: sorted[0],
		Max: sorted[len(sorted)-1],
		Avg: sum / time.Duration(len(sorted)),
		P50: percentile(sorted, 50),
		P95: percentile(sorted, 95),
		P99: percentile(sorted, 99),
	}
}

// percentile retorna o percentil usando "nearest-rank" com interpolação simples.
// Como o desafio não exige uma definição estatística específica, usamos um método
// estável e fácil de explicar.
func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}

	// posição entre 0 e n-1
	n := float64(len(sorted))
	pos := (float64(p) / 100.0) * (n - 1.0)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}

	// interpolação linear
	weight := pos - float64(lo)
	loV := float64(sorted[lo])
	hiV := float64(sorted[hi])
	return time.Duration(loV + (hiV-loV)*weight)
}
