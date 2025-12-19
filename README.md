# CLI de Teste de Carga (Go)

Ferramenta CLI em Go para realizar testes de carga em um serviço web.  
Você informa a URL, o total de requests e o nível de concorrência.

## Requisitos do desafio atendidos

- Flags CLI:
  - `--url` URL do serviço
  - `--requests` total de requests
  - `--concurrency` chamadas simultâneas
- Distribuição dos requests respeitando a concorrência
- Garantia do total de requests
- Relatório ao final contendo:
  - Tempo total de execução
  - Total de requests
  - Quantidade de `HTTP 200`
  - Distribuição de outros códigos (404, 500, etc.)
  - Latência (min/avg/p50/p95/p99/max)
- Execução via Docker:
  - `docker run <imagem> --url=... --requests=... --concurrency=...`

---

## Como rodar local

```bash
go test ./...
go run ./cmd/stress-test --url=http://localhost:8080/health --requests=100 --concurrency=10
```

---

## Relatório (exemplo)

```
===== Relatório do Teste de Carga =====
Tempo total: 1.234s
Total de requests: 100
Requests 200 OK: 98
Distribuição de status:
  200: 98
  404: 2

Latência (por request):
  min: 10ms
  avg: 12ms
  p50: 11ms
  p95: 20ms
  p99: 30ms
  max: 35ms
======================================
```

---

## Como rodar com Docker

Build:

```bash
docker build -t stress-test .
```

Run (exemplo do enunciado):

```bash
docker run --rm stress-test --url=http://google.com --requests=1000 --concurrency=10
```

