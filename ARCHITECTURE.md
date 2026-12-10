URL para teste de conexão:

| Função | Endpoint | Método |
|--------|----------|--------|
| Download | `https://speed.cloudflare.com/__down?bytes=N` | GET |
| Upload | `https://speed.cloudflare.com/__up` | POST |
| Geo/IP info | `https://speed.cloudflare.com/meta` | GET |


Exemplo com curl:

# Download de 25 MB
curl -o /dev/null -w "%{speed_download}" "https://speed.cloudflare.com/__down?bytes=25000000"

# Upload de 10 MB
dd if=/dev/zero bs=1M count=10 | curl -X POST --data-binary @- -o /dev/null -w "%{speed_upload}" "https://speed.cloudflare.com/__up"   


## Unidades de Medida de Rede e Conversão

### Padrões e Convenções
- **Relação base:** `1 Byte = 8 bits`, com distinção explícita entre `b` minúsculo (bits) e `B` maiúsculo (bytes) em toda a API HTTP, CLI e interface web em Next.js.
- **Base decimal:** utilizamos base decimal (`1.000.000`) para taxas de rede e volume consumido pelo teste:
  - Taxa em megabits por segundo: `Mbps = (bytes * 8) / segundos / 1_000_000`
  - Equivalência em megabytes por segundo: `MB/s = Mbps / 8` (ou `(bytes / segundos) / 1_000_000`)
  - Volume total transferido no teste: `totalMB = bytes / 1_000_000`
- **Taxa vs. volume:** `Mbps` e `MB/s` representam vazão/velocidade ao longo do tempo, enquanto `MB` representa o volume total de dados transferidos durante a execução.

### Transparência na Comparação com Plano Contratado
- O sistema **não** detecta automaticamente qual plano o usuário contratou com a operadora.
- Quando o usuário informa um valor de referência opcional (ex.: `600 Mbps`), a comparação percentual é exibida de forma informativa, sem afirmar causa única — considerando fatores como Wi-Fi, uso local simultâneo, horário de pico ou rota até os endpoints públicos testados.

### Implementação e Testes em Go (`internal/metrics`)
- A função pura `CalculateThroughput(bytes uint64, d time.Duration) Throughput` centraliza os cálculos de `Mbps`, `MBPerSec` e `TotalConsMB`, tratando casos de borda (`d <= 0` ou `bytes == 0`) sem divisão por zero.
- Os cálculos são validados com *table-driven tests* em `internal/metrics/throughput_test.go` usando `go test -v ./...` e `go test -race ./...`.
