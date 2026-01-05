# Rate Limiter API em Go (l04)

Este projeto é um serviço web simples construído em Go que implementa um middleware de *rate limiting* (limitador de taxa de requisições). Ele demonstra o uso de duas estratégias de cache diferentes para o controle: **Redis** e um **cache em memória**.

O serviço expõe dois endpoints, `/time/redis` e `/time/inmemory`, cada um utilizando uma das estratégias de cache para limitar as requisições.

## Funcionalidades

- **Rate Limiting**: Limita o número de requisições por cliente.
- **Identificação de Cliente**: Identifica o cliente através do header `API_KEY` ou, como fallback, pelo endereço de IP.
- **Backends de Cache**: Suporte para Redis e cache em memória.
- **Configuração Flexível**: O limite de requisições e a janela de tempo são configuráveis via variáveis de ambiente.
- **Containerizado**: Pronto para ser executado com Docker e Docker Compose, facilitando o setup do ambiente de desenvolvimento.

## Pré-requisitos

- Docker
- Docker Compose

## Como Executar com Docker

Siga os passos abaixo para construir e executar a aplicação em um ambiente containerizado.

### 1. Clone o Repositório

```bash
git clone https://github.com/psaraiva/l04
cd l04
```

### 2. Arquivo .env

Crie o arquivo `.env` na raiz do projeto a partir de `.env.example`.

```bash
cp -v .env.example .env
```

### 3. Inicie os Serviços

Use o Docker Compose para construir a imagem da aplicação e iniciar os contêineres da aplicação e do Redis.

```bash
docker-compose up -d --build
```

Após a execução, a API estará disponível em `http://localhost:8080`.

Acompanhe o log da aplicação em:

```bash
docker logs -f l04_app
```

## Exemplos de uso (`curl`)

Após iniciar a aplicação, você pode interagir com os endpoints usando `curl`. Os exemplos abaixo utilizam a flag `-v` (verbose) para exibir detalhes da requisição e da resposta.

**Endpoint com Redis:**
```bash
curl -v -H "API_KEY: 1234-464-789" http://localhost:8080/time/redis
curl -v http://localhost:8080/time/redis
```

**Endpoint com Cache em Memória:**
```bash
curl -v -H "API_KEY: 1234-464-789" http://localhost:8080/time/inmemory
curl -v http://localhost:8080/time/inmemory
```

### Excedendo o Limite de Requisições

Ao exceder o limite configurado em `BLOCK_REQUEST_LIMIT` dentro da janela de tempo de `BLOCK_TIME`, o serviço responderá com o status `429 Too Many Requests`. Por exemplo, se o limite for `30`, a 31ª requisição retornará o erro abaixo:

```bash
< HTTP/1.1 429 Too Many Requests
< Content-Type: application/json; charset=utf-8
...

{"error":"you have reached the maximum number of requests or actions allowed within a certain time frame"}
```

Ao exceder o limite definido em `BLOCK_REQUEST_LIMIT` dentro da janela de tempo de `BLOCK_TIME`, você receberá uma resposta `HTTP 429 Too Many Requests`.

## Variáveis de Ambiente

| Variável              | Descrição                                                                                             | Padrão (se não definida) | Exemplo no `.env` |
|-----------------------|-------------------------------------------------------------------------------------------------------|--------------------------|-------------------|
| `REDIS_ADDR`          | Endereço do servidor Redis. É sobrescrito pelo `docker-compose.yml` para `redis:6379` no ambiente Docker. | `localhost:6379`         | `-`      |
| `BLOCK_REQUEST_LIMIT` | Número máximo de requisições permitidas por cliente dentro da janela de tempo.                        | `10`                     | `5`               |
| `BLOCK_TIME`          | Duração da janela de tempo para o rate limiting (ex: `1s`, `1m`, `1h`).                                 | `90s`                    | `1m`              |
