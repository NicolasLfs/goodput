# Checklist de Desenvolvimento — Diagnóstico de Conexão (Go + Next.js)

Use este roteiro como guia passo a passo de implementação e estudo. A ideia é concluir um bloco por vez, testar localmente e validar antes de avançar para o próximo.

---

## Etapa 0 — Setup Inicial do Repositório
- [X] Criar estrutura inicial do projeto e inicializar o módulo Go (`go mod init ...` com Go `1.26.1`)
- [X] Adicionar `CHALLENGE.md`, `CHECKLIST.md` e `.gitignore`
- [X] Criar `.env.example` com configurações iniciais (URLs de endpoints públicos de teste, timeouts, porta da API)
- [X] Validar que `go version`, `go vet ./...` e `gofmt` estão funcionando no ambiente local

---

## Etapa 1 — Fundamentos HTTP e Medição de Latência (RTT)
- [ ] Criar cliente HTTP customizado (`http.Client` e `http.Transport`) sem depender do `http.DefaultClient`
- [ ] Implementar requisição controlada com `context.Context` e `context.WithTimeout`
- [ ] Tratar erros explícitos de rede (timeout, DNS, falha de conexão) e status HTTP inesperados (`429`, `502`, `503`)
- [ ] Implementar sondagem unitária de latência (RTT) medindo o tempo real de resposta até um endpoint público
- [ ] Executar múltiplas amostras sequenciais de latência ociosa (*idle latency*) respeitando cancelamento de contexto
- [ ] Calcular estatísticas básicas das amostras: mínimo, média, máximo e percentil (`p95`)
- [ ] Calcular o **Jitter** (variação entre medições consecutivas de latência)
- [ ] Escrever testes unitários para os cálculos de latência e jitter (incluindo bordas como lista vazia ou 1 amostra)

---

## Etapa 2 — Medição de Throughput (Download, Upload e Bufferbloat)
- [ ] Implementar medição de **Download** contra endpoint público com leitura controlada de stream (`io.Copy` / `io.Discard`) sem estourar memória
- [ ] Suportar múltiplas *goroutines* concorrentes no download com contagem segura de bytes transferidos (`sync/atomic` ou mutex)
- [ ] Implementar conversão explícita de unidades (`bytes` -> `MB`, `bits/s` -> `Mbps` e `MB/s`)
- [ ] Implementar medição de **Upload** enviando payload controlado em fluxo com limite de tempo e contagem de bytes enviados
- [ ] Implementar medição de **Latência Carregada (*Loaded Latency*)** rodando sondagens de RTT em paralelo enquanto download/upload saturam a conexão
- [ ] Calcular o impacto de **Bufferbloat** comparando latência ociosa vs. latência carregada
- [ ] Escrever testes unitários para conversão de unidades e testes de integração locais usando `net/http/httptest`

---

## Etapa 3 — Camada de Diagnóstico Amigável
- [ ] Definir estruturas de domínio para resultado técnico bruto e resultado de diagnóstico amigável
- [ ] Criar regras de classificação geral da conexão (*Excelente*, *Bom*, *Atenção / Oscilante*, *Ruim*)
- [ ] Criar avaliação específica por cenário de uso:
  - [ ] Jogos online / competitivos (ping, jitter, falhas e bufferbloat)
  - [ ] Chamadas de vídeo e trabalho remoto
  - [ ] Streaming e downloads pesados
- [ ] Gerar mensagens explicativas em linguagem simples (traduzindo Mbps em MB/s, explicando picos sob carga e limitações de rota/Wi-Fi)
- [ ] Implementar comparação opcional quando o usuário informar velocidade contratada de referência (sem presumir plano automaticamente)
- [ ] Cobrir todos os cenários de diagnóstico com testes unitários

---

## Etapa 4 — CLI em Go (Modo Local e Modo Cliente HTTP)
- [ ] Criar entrypoint da CLI com parsing de flags/argumentos (`flag` ou biblioteca escolhida)
- [ ] Implementar execução **standalone** (chamando diretamente o motor em Go)
- [ ] Implementar modo **cliente HTTP** (disparando/consultando teste via API)
- [ ] Implementar formatação legível para humanos no terminal (resumo amigável + métricas técnicas + MB consumidos)
- [ ] Implementar flag `--json` para saída estruturada
- [ ] Interceptar `SIGINT` (`Ctrl+C`) e `SIGTERM` para cancelar o `context.Context` e encerrar conexões de forma limpa

---

## Etapa 5 — API HTTP e Gerenciamento em Memória
- [ ] Estruturar servidor HTTP em Go com graceful shutdown
- [ ] Implementar armazenamento volátil em memória com sincronização segura (`sync.RWMutex`) e limpeza/TTL
- [ ] Proteger contra execuções simultâneas conflitantes na mesma instância (semáforo/lock de execução)
- [ ] Implementar endpoint `GET /health`
- [ ] Implementar endpoint `POST /api/v1/tests` para executar e retornar métricas + diagnóstico
- [ ] Implementar endpoint `GET /api/v1/tests/{id}` para consulta na sessão ativa em memória
- [ ] *(Opcional)* Implementar streaming de progresso em tempo real via SSE (`GET /api/v1/tests/{id}/events`)
- [ ] Escrever testes de integração HTTP cobrindo sucesso, timeout, erro do alvo externo e concorrência
- [ ] Validar tudo com `go test -race ./...`

---

## Etapa 6 — Frontend em Next.js (Latest)
- [ ] Inicializar projeto Next.js (Latest) com TypeScript e configurar variáveis de ambiente da API
- [ ] Criar tela inicial pública (sem login) com botão **Iniciar teste** e campo opcional de velocidade contratada de referência
- [ ] Exibir indicador visual de andamento por etapa durante o teste
- [ ] Construir visualização do **Diagnóstico Amigável** em destaque (velocidade em Mbps e MB/s, consumo em MB, aviso sobre não detecção automática de plano, alerta de bufferbloat e cards por cenário de uso)
- [ ] Construir seção expansível de **Detalhes Técnicos** (idle vs. loaded latency, jitter, falhas, endpoint testado, timestamp)
- [ ] Implementar histórico volátil da sessão atual no navegador (perdido ao fechar a guia/navegador)
- [ ] Validar build e lint do Next.js sem erros

---

## Etapa 7 — Docker e Documentação Final
- [ ] Criar `Dockerfile` do backend Go com *multi-stage build* (`golang:1.26.1` -> `alpine`/`distroless`)
- [ ] Criar `Dockerfile` do frontend Next.js para produção
- [ ] Configurar `docker-compose.yml` integrando backend e frontend (`docker compose up --build`)
- [ ] Escrever `README.md` com instruções de execução nativa, via Docker, exemplos de CLI/API e comandos de teste
- [ ] Escrever `ARCHITECTURE.md` explicando organização de pastas, decisões técnicas, diagnóstico, limites e impacto de rede no Docker
- [ ] Rodar checklist final de qualidade:
  - [ ] `gofmt -l .`
  - [ ] `go vet ./...`
  - [ ] `go test ./...`
  - [ ] `go test -race ./...`
  - [ ] `docker compose up --build`