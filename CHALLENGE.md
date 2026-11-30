# Desafio Técnico — Motor de Diagnóstico de Conexão em Go e Next.js

Implemente um sistema completo de medição e diagnóstico de conexão em **Go (`go1.26.1`, `linux/amd64`)**, com **CLI**, **API HTTP** e interface web em **Next.js (Latest)**, empacotado com **Docker**, realizando testes reais contra **endpoints públicos na internet** e sem uso de *agents* de IA na escrita do código.

---

## 1. Objetivo

A aplicação deve executar medições reais de rede contra alvos públicos na internet, coletar métricas técnicas de latência, estabilidade e vazão (*throughput*) e traduzi-las em um **diagnóstico claro, honesto e amigável para o usuário final** — sem exigir conhecimento técnico prévio para interpretar os resultados.

A avaliação considera precisão na coleta e no cálculo das métricas, clareza e transparência do diagnóstico, separação de responsabilidades, concorrência segura, resiliência diante de falhas/limites de endpoints públicos, qualidade da experiência web e reprodutibilidade com Docker.

---

## 2. Escopo e Modelo de Sessão

- **Medição contra endpoints públicos:** Os testes devem sair da rede local e atingir servidores públicos na internet (configuráveis via variáveis de ambiente ou parâmetros), permitindo avaliar a conexão real até destinos externos.
- **Acesso público e sem autenticação:** Não há cadastro, login, tokens ou *multi-tenancy*. O usuário acessa a aplicação web ou executa a CLI e dispara o teste diretamente.
- **Armazenamento volátil em memória (sem banco de dados):** Não há persistência em PostgreSQL ou outro banco externo. Os resultados ficam armazenados apenas em memória durante a sessão ativa; ao fechar a aba ou o navegador, os dados são descartados.
- **Transparência sobre plano contratado e limites do teste:**
  - O sistema não consegue detectar automaticamente qual plano de internet (ex.: 500 Mbps) o usuário contratou com sua operadora.
  - O diagnóstico deve informar de forma clara qual velocidade está efetivamente chegando (em `Mbps` e equivalência aproximada em `MB/s`), quanto de dados (`MB`) o teste consumiu e permitir opcionalmente que o usuário informe um valor de referência contratado para comparação visual — sem apresentar suposições como fatos.
  - Deve deixar explícito que os resultados refletem a rota até os endpoints públicos testados no momento da execução (podendo variar conforme distância geográfica, provedor, Wi-Fi vs. cabo e uso simultâneo da rede local).

---

## 3. Stack e Especificações Técnicas

### Tecnologias obrigatórias

| Camada / Responsabilidade | Tecnologia / Diretriz |
| --- | --- |
| Linguagem e alvo | Go `go1.26.1` (`linux/amd64`), declarado em `go.mod` e no `Dockerfile` |
| Dependências Go | Go Modules (`go.mod` e `go.sum` versionados), priorizando a *standard library* e pacotes leves/estáveis |
| Frontend web | Next.js (Latest) com TypeScript |
| Contêineres e ambiente local | Docker e Docker Compose (`docker compose up --build`) |
| Verificação e qualidade | `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt` e lint/build do Next.js |

A organização de diretórios e pacotes em Go e no frontend fica a seu critério e deve ser documentada em `ARCHITECTURE.md`.

---

## 4. Arquitetura por Etapas e Responsabilidades

### 4.1. Núcleo em Go (Motor de Medição e Camada de Diagnóstico)

O núcleo de domínio, medição e diagnóstico deve permanecer desacoplado de CLI, handlers HTTP e detalhes de apresentação. Todas as operações de rede devem receber `context.Context` e respeitar cancelamento e *timeouts*.

#### Coleta de métricas de rede

1. **Latência ociosa (*Idle Latency / RTT*):**
   - Medir o tempo de ida e volta contra endpoints públicos antes de saturar a banda.
   - Calcular mínimo, média, máximo e percentil relevante (ex.: `p95`).
2. **Latência carregada (*Loaded Latency / Bufferbloat*):**
   - Medir o RTT enquanto o link está sob carga ativa de download e/ou upload, comparando com a latência ociosa para detectar acúmulo de fila (*bufferbloat*).
3. **Jitter:**
   - Calcular a variação da latência entre amostras consecutivas.
4. **Throughput de download e upload:**
   - Realizar transferências concorrentes utilizando *goroutines* com controle explícito de concorrência, duração/tamanho máximo e consumo total de bytes.
   - Expor velocidades em `Mbps` (megabits por segundo) e a conversão explícita em `MB/s` (megabytes por segundo), além do total de `MB` transferidos durante o teste.
5. **Confiabilidade / Falhas de sondagem:**
   - Registrar tentativas com erro, *timeout* ou resposta HTTP inesperada (`429`, `502`, `503`, etc.) durante o teste, sem abortar silenciosamente o diagnóstico.

#### Camada de diagnóstico amigável

- Traduzir métricas técnicas brutas em classificações simples e compreensíveis (ex.: *Excelente*, *Bom*, *Atenção / Oscilante*, *Ruim*).
- Avaliar cenários práticos de uso do dia a dia:
  - **Jogos online / competitivos:** foco em latência ociosa, *jitter*, perda/falhas e impacto de *bufferbloat*.
  - **Chamadas de vídeo e trabalho remoto:** foco em estabilidade de upload, *jitter* e ausência de picos sob carga.
  - **Streaming e downloads pesados:** foco em velocidade real entregue (`Mbps` e `MB/s`) e comportamento sob saturação.
- Gerar explicações acionáveis em linguagem natural (por exemplo: explicar por que um ping ocioso de `16 ms` que sobe para `127 ms` sob carga causa travamentos em jogos quando alguém faz download na mesma rede, ou explicar quanto `140 Mbps` representam na prática em `MB/s`).
- Se o usuário fornecer uma velocidade de referência contratada (ex.: `500 Mbps`), calcular e explicar a diferença percentual entregue sem afirmar causa única (alertando para limitações de Wi-Fi, placa de rede, horário de pico ou rota até o servidor público).

#### Bibliotecas recomendadas no Núcleo Go

- `net/http` e `net` (cliente HTTP customizado com `http.Transport`, *timeouts* granulares, controle de *keep-alive* e *connection pooling*)
- `context` e `time` (controle de prazos, janelas de medição e cancelamento)
- `sync` e `sync/atomic` (sincronização segura de amostras, contadores de bytes e estado em memória)
- `math` e `slices` (cálculos estatísticos de média, *jitter* e percentis)
- `errors` e `fmt` (erros tipados e classificáveis via `errors.Is` / `errors.As`)

---

### 4.2. CLI em Go

A CLI deve servir tanto como ferramenta direta de terminal quanto como cliente opcional da API HTTP.

- **Dois modos de operação:**
  - **Modo local / *standalone*:** executa o motor de medição diretamente na máquina e imprime o diagnóstico.
  - **Modo cliente HTTP:** dispara um teste na API HTTP do serviço e exibe o resultado retornado.
- **Formatos de saída:**
  - Saída amigável para leitura humana no terminal (resumo claro, classificação por cenário, métricas principais e consumo de dados).
  - Saída estruturada em JSON (`--json` ou equivalente) para inspeção ou integração com outros scripts.
- **Tratamento de sinais:**
  - Interceptar `SIGINT` (`Ctrl+C`) e `SIGTERM` para cancelar o `context.Context` em andamento e encerrar conexões abertas de forma limpa.
- **Bibliotecas recomendadas:**
  - `flag` da *standard library* (ou `github.com/spf13/cobra`, caso prefira subcomandos mais elaborados — justificar a escolha em `ARCHITECTURE.md`).

---

### 4.3. Camada HTTP / API em Go

A API HTTP expõe o motor de medição e diagnóstico para o frontend em Next.js e para clientes externos (incluindo a própria CLI).

- **Endpoints esperados:**
  - `POST /api/v1/tests` (ou equivalente documentado): inicia/executa uma medição (aceitando parâmetros opcionais, como alvo ou velocidade contratada de referência para comparação) e retorna métricas brutas + diagnóstico amigável.
  - `GET /api/v1/tests/{id}`: consulta o resultado de uma execução armazenada em memória na sessão atual do servidor (retornando `404` se não existir ou tiver expirado).
  - `GET /health`: *health check* da aplicação.
  - *(Opcional recomendado)* `GET /api/v1/tests/{id}/events` via **SSE (Server-Sent Events)** ou **WebSocket** para transmitir o progresso em tempo real (latência ociosa -> download -> upload -> diagnóstico) para a interface web.
- **Gerenciamento em memória e concorrência:**
  - Armazenar resultados temporários da sessão em memória com estrutura protegida contra corrida de dados (`sync.RWMutex`) e política simples de limpeza/expiração (TTL em memória) para evitar crescimento ilimitado de RAM.
  - Evitar que múltiplas requisições simultâneas saturem a mesma saída de rede de forma descontrolada (ex.: fila simples, semáforo ou retorno explícito de ocupado/conflito quando já houver teste ativo).
- **Resiliência contra endpoints públicos:**
  - Tratar adequadamente `429 Too Many Requests`, `5xx`, *timeouts* e falhas de DNS/conexão dos servidores públicos, retornando respostas HTTP bem definidas e mensagens compreensíveis.
- **Bibliotecas recomendadas:**
  - `net/http` (aproveitando o roteamento nativo do Go moderno com métodos e *path parameters*) ou `github.com/go-chi/chi/v5`.
  - `encoding/json` para serialização e contratos explícitos de request/response.
  - `log/slog` para logs estruturados em JSON.

---

### 4.4. Empacotamento com Docker

- **Backend Go (`Dockerfile`):**
  - Utilizar *multi-stage build* compilando com `golang:1.26.1` (`GOOS=linux GOARCH=amd64`) e copiando apenas o binário final para uma imagem enxuta (`alpine` ou `distroless`).
- **Frontend Next.js (`Dockerfile`):**
  - Utilizar *multi-stage build* para build de produção otimizado do Next.js (Latest).
- **Orquestração (`docker-compose.yml`):**
  - Subir backend Go e frontend Next.js de forma integrada com um único comando (`docker compose up --build`), com variáveis de ambiente configuráveis e *health check*.
- **Nota técnica obrigatória em `ARCHITECTURE.md`:**
  - Explicar como a camada de rede do Docker (bridge/NAT) pode influenciar latência e *throughput* em comparação à execução nativa direta no host.

---

### 4.5. Visualização em Next.js (Latest)

A interface web deve priorizar clareza imediata para qualquer usuário, mantendo acesso fácil aos detalhes técnicos.

- **Fluxo público sem login:**
  - Tela inicial direta com botão principal **Iniciar teste**, opção discreta para informar a velocidade contratada de referência (opcional) e indicador claro do progresso durante a execução.
- **Diagnóstico amigável em destaque:**
  - Cartão principal com o veredito geral da conexão e o que está efetivamente chegando (`Mbps`, `MB/s` e total de `MB` usados no teste).
  - Comparação transparente caso o usuário tenha informado a velocidade contratada, acompanhada de aviso claro de que o sistema não detecta o plano automaticamente.
  - Cards de adequação por cenário (*Jogos online*, *Chamadas de vídeo*, *Streaming e downloads*) com explicações curtas e práticas.
  - Alerta visível de *bufferbloat* ou instabilidade caso a latência sob carga suba significativamente em relação à latência ociosa.
- **Camada técnica e histórico volátil da sessão:**
  - Seção expansível ou secundária com métricas técnicas completas (ping mínimo/médio/p95, latência carregada, *jitter*, falhas/perda, endpoint público testado, duração e timestamp).
  - Lista/comparativo dos testes realizados **na sessão atual do navegador** (em estado/memória da sessão), deixando claro que os dados são descartados ao fechar a aba ou o navegador.
- **Bibliotecas recomendadas no Frontend:**
  - Next.js (Latest) com App Router e TypeScript estrito.
  - Estilização com Tailwind CSS (ou CSS Modules) e componentes leves sem dependências pesadas desnecessárias.

---

## 5. Garantias e Regras Obrigatórias

1. **Desenvolvimento manual:** Todo o código deve ser escrito por você, sem geração automática por *agents* de IA.
2. **Segurança de concorrência:** Nenhuma condição de corrida (*data race*) na coleta de métricas, controle de testes em andamento ou armazenamento volátil em memória; `go test -race ./...` deve passar integralmente.
3. **Unidades explícitas:** Nunca misturar bits (`Mbps`) e bytes (`MB/s` / `MB`) sem conversão explícita (`1 Byte = 8 bits`) e identificação clara na API, CLI e UI.
4. **Honestidade técnica no diagnóstico:** Não afirmar diagnóstico conclusivo sobre o plano do usuário sem referência informada, nem esconder limitações de distância/rota dos servidores públicos.
5. **Cancelamento e timeouts:** Toda chamada externa deve respeitar prazos definidos; falhas em endpoints públicos não podem derrubar o servidor.

---

## 6. Verificação Obrigatória

### Testes unitários em Go

- Cálculo de latência (mínimo, média, máximo, percentil) e *jitter*.
- Detecção e classificação de *bufferbloat* (comparação entre latência ociosa e carregada).
- Conversão de unidades (`bytes` -> `MB`, `bits/s` -> `Mbps`, `MB/s`).
- Regras da camada de diagnóstico amigável (cenários de jogos, vídeo, downloads e comparação com velocidade de referência opcional).
- Armazenamento volátil em memória (concorrência, leitura/escrita e limpeza/expiração).

### Testes de integração / HTTP em Go

- Subir os handlers/servidor HTTP com servidores de teste (`net/http/httptest`) simulando respostas rápidas, lentas, instáveis, erros `429`/`503` e *timeouts*.
- Validar fluxo completo da API, contratos JSON, *health check* e proteção contra testes simultâneos conflitantes.

### Comandos de validação

```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
docker compose up --build
```

---

## 7. Entrega

Entregue o repositório completo e organizado contendo:

- Código-fonte do núcleo, CLI e API em Go (`go1.26.1`, `linux/amd64`).
- Aplicação frontend em Next.js (Latest).
- `Dockerfile` do backend, `Dockerfile` do frontend, `docker-compose.yml` e `.env.example`.
- **`README.md`:** Pré-requisitos, variáveis de ambiente, instruções para rodar nativamente (CLI, API e Next.js) e via Docker Compose, exemplos de uso e comandos de teste.
- **`ARCHITECTURE.md`:** Organização de pastas escolhida, funcionamento detalhado do motor de medição contra endpoints públicos, fórmulas e critérios do diagnóstico amigável, decisões de concorrência/memória volátil, limitações conhecidas e impacto de rede ao executar em Docker.