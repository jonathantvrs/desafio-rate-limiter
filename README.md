# Rate Limiter Middleware - Go & Redis

Este projeto implementa um Rate Limiter como middleware HTTP em Go, controlando o fluxo e o tráfego de requisições web. O sistema é capaz de limitar as chamadas com base no IP do solicitante ou em um Token de acesso (fornecido via header API_KEY).

A arquitetura foi desenvolvida utilizando o padrão de design Strategy para a camada de persistência. Embora o Redis seja o banco de dados utilizado, a estrutura permite a substituição do mecanismo de storage facilmente no futuro.

## Funcionalidades e Regras de Negócio

Limitação por IP: Restringe o número máximo de requisições por segundo vindas de um único endereço IP.

Limitação por Token: Restringe as requisições baseadas em um token de acesso único.

Precedência: As configurações do Token se sobrepõem às do IP. Se um IP estiver bloqueado, mas a requisição vier com um Token válido com limite disponível, a requisição é permitida.

Comportamento de Bloqueio: - Retorna o status HTTP 429 Too Many Requests.

Corpo da resposta: "you have reached the maximum number of requests or actions allowed within a certain time frame".

O infrator fica bloqueado por um tempo configurável, rejeitando novas requisições durante esse período.

## Tecnologias Utilizadas

- Linguagem: Go 1.22

- Persistência: Redis

- Infraestrutura: Docker (com imagem scratch super leve) e Docker Compose

## Configurações (.env)

O comportamento do Rate Limiter é totalmente parametrizável via variáveis de ambiente. Na raiz do projeto, você encontrará o arquivo .env:
```
PORT=8080
RATE_LIMIT_IP=10
RATE_LIMIT_TOKEN_DEFAULT=100
CUSTOM_TOKEN_LIMITS=admin-token:500,vip-token:200
BLOCK_TIME_MINUTES=5
REDIS_HOST=redis:6379
REDIS_PASSWORD=
REDIS_DB=0
```

Importante: CUSTOM_TOKEN_LIMITS permite definir limites específicos para tokens nomeados, ignorando o limite padrão de tokens.

## Como Executar (Docker)

Todo o ambiente (Aplicação Go + Banco Redis) está orquestrado via Docker Compose.

Clone o repositório.

Na raiz do projeto, execute o comando:

```sh 
docker-compose up --build -d
```

A API estará disponível em http://localhost:8080.

## Como Testar a Aplicação

Você pode utilizar o curl ou ferramentas como Postman/Insomnia para testar os limites.

1. Testando limite por IP (Padrão: 10 req/s)

```sh 
curl -i http://localhost:8080/
```

Se você executar este comando mais de 10 vezes no mesmo segundo, receberá o status 429 e o IP será bloqueado pelo tempo configurado em BLOCK_TIME_MINUTES.

2. Testando limite por Token (Precedência sobre o IP)

```sh 
curl -i -H "API_KEY: admin-token" http://localhost:8080/
```

Neste caso, o limite aplicado será de 500 req/s. Mesmo que o seu IP tenha sido bloqueado no teste anterior, a presença do token válido garante que o limite do token seja respeitado, permitindo a requisição.

## Executando os Testes Automatizados

Foram criados testes unitários e de integração utilizando um Mock Storage em memória (comprovando o desacoplamento e o funcionamento do padrão Strategy). Os testes garantem que a lógica de bloqueio e a precedência do Token sobre o IP estão funcionando corretamente.

Para rodar os testes localmente:

```sh 
go test ./internal/... -v
```