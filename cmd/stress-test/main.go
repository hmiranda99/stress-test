package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/mateus/go-load-tester/internal/runner"
)

func main() {
	url := flag.String("url", "", "URL do serviço a ser testado (ex: http://google.com)")
	requests := flag.Int("requests", 0, "Número total de requests")
	concurrency := flag.Int("concurrency", 1, "Quantidade de chamadas simultâneas")

	// Aceitar também flags no formato --url=...
	flag.Parse()

	if *url == "" || *requests <= 0 || *concurrency <= 0 {
		fmt.Fprintln(os.Stderr, "Uso: loadtest --url=<URL> --requests=<N> --concurrency=<N>")
		flag.PrintDefaults()
		os.Exit(2)
	}

	if *concurrency > *requests {
		*concurrency = *requests
	}

	cfg := runner.Config{
		URL:         *url,
		Requests:    *requests,
		Concurrency: *concurrency,
	}

	report, err := runner.Run(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	fmt.Println(report.String())
}
