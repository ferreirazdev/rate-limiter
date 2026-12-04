# Notas de estudo — rate limiter em Go

Registro do que já foi feito e do que falta, para continuar o estudo passo a passo.
Formato combinado: o código é explicado no chat, e eu digito e entendo cada parte.

## Progresso

| # | Passo | Status |
|---|---|---|
| 1 | Entender os algoritmos (fixed window, sliding window, token bucket, leaky bucket) | ✅ |
| 2 | Setup do módulo (`package ratelimit`, `go.mod` → `github.com/ferreirazdev/ratelimit`, `cmd/demo`) | ✅ |
| 3 | Desenhar a API pública (`New`, `Allow`, `AllowN`, `Wait`) | ✅ |
| 4 | Núcleo do token bucket com refill preguiçoso + `sync.Mutex` | ✅ (com bug, ver abaixo) |
| 5 | `Wait(ctx)` bloqueante | ✅ |
| 6 | Tornar testável: relógio falso (fake clock) | ⏳ próximo |
| 7 | Testes: table-driven, `go test -race`, benchmarks | ⬜ |
| 8 | Limite por chave (IP/usuário/API key) + limpeza de chaves ociosas | ⬜ |
| 9 | Middleware HTTP (`429`, `Retry-After`, `X-RateLimit-*`) | ⬜ |
| 10 | Interface `Limiter` comum, para trocar de algoritmo sem mudar o código de quem usa | ⬜ |
| 11 | Implementar os principais algoritmos (ver tabela abaixo) | ⬜ |
| 12 | Backend distribuído opcional (Redis) | ⬜ |
| 13 | Publicar: LICENSE, exemplos no pkg.go.dev, tag `v0.1.0` | ⬜ |

## Algoritmos que vamos implementar

Cada algoritmo terá a sua implementação da interface `Limiter`, os seus testes e um benchmark.
No final, comparamos todos: precisão, memória, comportamento com bursts e quando usar cada um.

| Algoritmo | Ideia central | O que vamos aprender | Status |
|---|---|---|---|
| Token bucket | Balde com até `burst` tokens, reabastecido a `rate`/s | Refill preguiçoso, frações de token | ✅ |
| Leaky bucket | Fila que escoa a uma vazão fixa | Saída suave, fila com tamanho limitado | ⬜ |
| Fixed window counter | Contador por janela fixa (ex.: por minuto) | Simplicidade e o problema do burst na borda da janela | ⬜ |
| Sliding window log | Guarda o timestamp de cada requisição | Precisão exata e o custo de memória | ⬜ |
| Sliding window counter | Média ponderada da janela atual com a anterior | Aproximação boa com memória O(1) | ⬜ |
| GCRA | Guarda só o "próximo horário permitido" (TAT) | Token bucket com um único valor; usado em Redis (redis-cell) | ⬜ |

## Pendências encontradas na revisão do código

Corrigir antes (ou durante) o passo 6. Tente achar e corrigir sozinho primeiro.

1. **Bug no `refill` (`limiter.go`)**: a condição de retorno antecipado está invertida.
   - Sintoma: depois que o burst acaba, os tokens **nunca** voltam. `Allow` passa a negar para sempre,
     e `Wait` fica em loop até o contexto expirar.
   - Dica: em qual caso o `refill` deve sair sem fazer nada? Quando o tempo decorrido é zero ou negativo.
   - Lição: é exatamente esse tipo de bug que os testes do passo 7 pegam automaticamente.
2. **`New` usa `time.Now()` direto em `lastRefill`** em vez do campo `now`.
   - No passo 6 o relógio falso será trocado depois do `New`, então o `lastRefill` inicial precisa
     vir do mesmo relógio que os testes controlam. Vamos ajustar isso ao criar o fake clock.
3. **Nome do repositório no GitHub**: o remote é `ferreirazdev/rate-limiter`, mas o módulo é
   `github.com/ferreirazdev/ratelimit`. Para `go get` funcionar, renomeie o repositório no GitHub para
   `ratelimit` (ou ajuste o `go.mod` para bater com o nome do repo).
4. **Comentários de documentação (godoc)**: `Limiter`, `New`, `Allow`, `AllowN` e `Wait` ainda não têm
   comentários `// Nome ...`. Isso conta para o passo 13 (pkg.go.dev).

## Próximo passo em detalhe: passo 6 (fake clock)

O que vamos fazer:
- Criar, só nos testes, um relógio falso cujo tempo só avança quando o teste manda
  (ex.: `clock.Advance(1500 * time.Millisecond)`).
- Injetar esse relógio no campo `now` do `Limiter` (o teste está no mesmo pacote, então tem acesso
  a campos privados).
- Resultado: testar "1,5 segundo depois" instantaneamente e de forma determinística, sem `time.Sleep`.

Depois disso, no passo 7, os primeiros testes vão reproduzir o exercício do passo 1:
- `rate=2, burst=5`, 6 requisições em t=0 → 5 passam.
- Em t=1,5s, 4 requisições → 3 passam.

## Conceitos já vistos (revisão rápida)

- **Refill preguiçoso**: os tokens são calculados a cada chamada (`min(burst, tokens + elapsed*rate)`),
  sem goroutine nem ticker.
- **`float64` para tokens**: guarda frações de token. Arredondar perderia tempo acumulado.
- **Mutex**: deixa *ler → checar → subtrair* atômico. Sem ele, duas goroutines gastam o mesmo token.
  O mutex do Go não é reentrante: `refill` não trava sozinho porque quem chama já tem o lock.
- **Nunca dormir segurando o lock**: `Wait` destrava antes de esperar o timer.
- **Loop no `Wait`**: outra goroutine pode ter pego o token enquanto dormíamos, então checamos de novo.
- **`context`**: toda função bloqueante deve respeitar cancelamento e timeout.
