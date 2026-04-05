# go-rate-limiter
Desafio Técnico 1 do curso Pós Go Expert - Full Cycle

----

## rate limiter em go

Rate limiter desenvolvido em Go que controla o trafego de requisicoes para um servico web com base no endereco IP ou em um token de acesso (API_KEY). O projeto utiliza Redis como backend de armazenamento.

## funcionalidades

- **Limitacao por IP**: cada endereco IP possui um limite configuravel de requisicoes por segundo.
- **Limitacao por Token**: quando o header `API_KEY` esta presente, o limite e aplicado ao token (com precedencia sobre o IP).
- **Configuracao por token**: tokens individuais podem ter limites personalizados via variavel de ambiente.
- **Bloqueio temporario**: ao exceder o limite, o cliente e bloqueado por um periodo configuravel.
- **Estrategia de armazenamento plugavel**: a interface `StorageStrategy` permite trocar o backend (Redis, em memoria, etc.) sem alterar a logica de negocio.

## configuracao

Todas as configuracoes sao definidas via variaveis de ambiente no `docker-compose.yaml`. Para alterar os valores, edite a secao `environment` do servico `app`.

| Variavel | Descricao | Padrao |
|---|---|---|
| `REDIS_ADDR` | Endereco do Redis | `localhost:6379` |
| `REDIS_PASSWORD` | Senha do Redis | (vazio) |
| `REDIS_DB` | Banco de dados do Redis | `0` |
| `MAX_REQUESTS_PER_SECOND_IP` | Limite de requisicoes por segundo por IP | `10` |
| `MAX_REQUESTS_PER_SECOND_TOKEN` | Limite padrao de requisicoes por segundo por token | `10` |
| `BLOCK_DURATION_SECONDS` | Duracao do bloqueio em segundos apos exceder o limite | `300` |
| `TOKEN_CONFIGS` | Limites personalizados por token (formato: `token1=100,token2=200`) | (vazio) |

## como executar

### com docker compose (recomendado)

```bash
docker-compose up --build
```

Isso sobe o Redis e a aplicacao. O servico ficara disponivel em `http://localhost:8080`.

### localmente (sem Docker)

Certifique-se de ter um Redis rodando em `localhost:6379` e execute:

```bash
export REDIS_ADDR=localhost:6379
export MAX_REQUESTS_PER_SECOND_IP=10
export BLOCK_DURATION_SECONDS=300

go run ./cmd/server
```

## testando

### requisicao simples

```bash
curl -v http://localhost:8080/
```

### com token de acesso

```bash
curl -v -H "API_KEY: abc123" http://localhost:8080/
```

### simulando limite excedido (IP)

```bash
for i in $(seq 1 15); do
  curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/
done
```

### simulando limite excedido (token)

```bash
for i in $(seq 1 101); do
  curl -s -o /dev/null -w "%{http_code}\n" -H "API_KEY: abc123" http://localhost:8080/
done
```

Apos exceder o limite configurado, as requisicoes retornarao status `429`.

## testes automatizados

### via docker compose (recomendado)

Executa todos os testes (unitarios + integracao com Redis):

```bash
docker-compose run --rm test
```

### localmente (apenas testes unitarios, sem redis)

```bash
go test ./... -count=1
```

### localmente (com redis rodando)

```bash
go test -tags=integration ./... -v -count=1
```

## arquitetura

| | |
|--|--|
| cmd/server/main.go           | Ponto de entrada, composicao de dependencias |
| internal/config/config.go    | Carregamento de configuracao                 |
| internal/limiter/limiter.go  | Logica de negocio do rate limiter            |
| internal/limiter/strategy.go | Interface e implementacao Redis              |
| internal/middleware/         | Middleware HTTP                              |
| internal/handler/            | Handlers HTTP                                | 
