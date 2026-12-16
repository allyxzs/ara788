# ARA 788 · GraphQL Studio

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**Cada campo é um nó na teia: a aranha valida a query contra o schema, pesa o custo de cada fio e fareja o N+1 escondido nas listas.**

Ferramenta local e privada (Go, só stdlib, zero dependências) para validar queries GraphQL contra o schema SDL, estimar custo/complexidade e profundidade, e apontar riscos de performance — campo desconhecido, argumento inválido, escalar com subseleção, objeto sem subseleção, lista sem limite e N+1. Nada sai da sua máquina: o servidor escuta só em `127.0.0.1:7880`, sem rede externa, sem CDN, sem telemetria.

## O que faz

- **Parser de schema SDL** — `type`, campos, argumentos e tipos (`[Pedido!]!`).
- **Parser de query** — aliases, variáveis, argumentos, diretivas e fragmentos inline.
- **Validação** — campo/argumento desconhecido (com a lista do que existe), escalar com filhos, objeto sem subseleção.
- **Custo** — cada campo custa o multiplicador do caminho; lista multiplica os filhos por 10. Limite de referência: 100.
- **Profundidade** — alerta acima de 6 níveis.
- **N+1** — lista de objetos pedindo sub-objeto (`pedidos { cliente { ... } }`) vira alerta com sugestão de DataLoader; lista paginável sem `first:` também.

## Exemplo conferido (demo)

`./bin/ara788 demo` — loja com pedidos/clientes/itens:

```text
válida: true · custo: 274 (limite 100) · profundidade: 3 · campos: 13
veredito: válida, mas com 3 alerta(s) de performance
[alerta] n-mais-1 pedidos.cliente — pedidos é lista e cliente é objeto: sem DataLoader vira 1 + N consultas
[alerta] n-mais-1 pedidos.itens — pedidos é lista e itens é objeto: sem DataLoader vira 1 + N consultas
[alerta] custo-alto  — custo 274 acima do limite 100 — pagine listas ou corte campos
```

![print da interface](assets/print.png)

![gráfico](assets/grafico.svg)

## Como rodar

Pré-requisitos: Go 1.22+ — nenhuma dependência é baixada.

```sh
./bin/ara788 demo                          # análise determinística de exemplo
./bin/ara788 analisar exemplo/analise.json # {"schema":"...","query":"..."}
./bin/ara788 analisar --json exemplo/analise.json
./bin/ara788 grafico                       # regenera assets/grafico.svg
./bin/ara788 serve                         # teia interativa em http://127.0.0.1:7880/
./bin/ara788 --version
```

`analisar` sai com código 2 se a query for inválida (útil em CI local); sem arquivo, lê o JSON do stdin. Com `make`: `make test`, `make demo`, `make check`, `make serve`.

## API local

| Rota | O que faz |
| --- | --- |
| `GET /` | teia com a aranha GraphQL no centro e nós-campo nos fios |
| `GET /api/health` | `{"ok":true,"agente":"ara788","porta":7880}` |
| `GET /api/demo` | schema + query + relatório da demonstração |
| `POST /api/analisar` | `{"schema":"...","query":"..."}` → relatório (schema opcional: usa o da demo) |

## Testes

```sh
go test ./...     # ou make check (vet + testes + gráfico byte a byte + demo)
```

9 testes: demo válida com N+1 e custo, campo desconhecido, escalar com filhos, objeto sem subseleção, argumento desconhecido, lista sem limite, alias/variáveis, query leve sem achados, sintaxe quebrada, gráfico determinístico e as rotas HTTP.

## Privacidade

100% local e offline: sem contas, sem rede externa, sem telemetria. Schema e queries nunca saem da máquina.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
