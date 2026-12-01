[![progress-banner](https://backend.codecrafters.io/progress/redis/bf50f163-e546-4acd-922c-d35f7ec58c6a)](https://app.codecrafters.io/users/fabiomaciel?r=2qF)

# Zulu

Zulu é um clone do [Redis](https://redis.io) escrito em Go, open source e feito com
propósito de aprendizado. O objetivo do projeto é duplo: estudar como implementar um
clone do Redis — o protocolo RESP, o modelo de concorrência, a expiração de chaves e,
aos poucos, estruturas de dados mais complexas — e, ao mesmo tempo, estudar a
linguagem de programação Go na prática.

O projeto nasceu a partir do desafio
["Build Your Own Redis" do CodeCrafters](https://codecrafters.io/challenges/redis),
que é usado como guia de evolução e como suíte de testes de conformidade.

## Funcionalidades

Implementadas até agora:

- Servidor TCP na porta `6379`, aceitando múltiplos clientes concorrentes (uma goroutine por conexão)
- Protocolo RESP para leitura de comandos e escrita de respostas
- Comandos:
  - `PING` → `+PONG`
  - `ECHO <message>`
  - `SET <key> <value> [PX <ms> | EX <s>]`
  - `GET <key>` (retorna `nil` quando a chave não existe ou expirou)
  - `QUIT`

## Estrutura

```
app/main.go   Implementação do servidor: listener, parser RESP e comandos
```

## Como rodar

Requisitos: Go 1.27+

```sh
./your_program.sh
```

O servidor sobe em `0.0.0.0:6379`. Em outro terminal:

```sh
redis-cli PING
redis-cli SET chave "olá" PX 5000
redis-cli GET chave
```

Também é possível buildar direto com Go:

```sh
go build -o /tmp/zulu app/*.go
/tmp/zulu
```

## Testes / submissão

O Zulu continua vinculado ao CodeCrafters como suíte de testes de conformidade:

```sh
codecrafters submit
```

## Roadmap

- [ ] Múltiplas chaves por requisição (pipelining)
- [ ] Mais comandos (`DEL`, `EXISTS`, `INCR`, `KEYS`)
- [ ] Estruturas de dados (`RPUSH`/`LRANGE`, hashes, sets)
- [ ] Replicação (master/replica)

## Licença

MIT
