# PROMPT.md — Registro de uso da IA

## Ferramenta e ambiente

| Item | Valor |
|---|---|
| Ferramenta de IA | Claude Code (claude-sonnet-4-6) |
| Ambiente | Windows 11 Pro, terminal integrado ao Claude Code |
| Versão Go | go1.26.2 windows/amd64 |
| Versão Git | 2.50.1.windows.1 |

---

## Etapa 1 — Compreensão do problema

**Prompt utilizado:**
> Quero implementar em Go um programa de contagem de frequência de palavras em um arquivo texto. O programa deve ter uma versão sequencial e uma versão concorrente. Explique o problema, as principais decisões de implementação e os cuidados necessários para garantir que as duas versões produzam exatamente o mesmo resultado.

**Resumo da resposta da IA:**
A IA explicou que o problema envolve: (1) leitura do arquivo como string, (2) tokenização com `strings.Fields`, (3) normalização rune a rune para suporte a Unicode, (4) armazenamento em `map[string]int`, e (5) uso da versão sequencial como oráculo de correção. Alertou que na versão concorrente o principal risco é escrita simultânea no mesmo mapa sem proteção.

**Decisões tomadas:**
- Ler o arquivo inteiro com `os.ReadFile` (arquivo é pequeno o suficiente).
- Tokenizar com `strings.Fields` (separa por qualquer espaço/quebra de linha).
- Normalizar removendo apenas caracteres que não são `unicode.IsLetter`.
- Usar `len([]rune(word))` para contar caracteres (não bytes).
- A versão sequencial servirá como oráculo: seu mapa é comparado ao da versão concorrente.

---

## Etapa 2 — Investigação das alternativas concorrentes

**Prompt utilizado:**
> Em Go, quais são as principais formas de implementar uma contagem concorrente de frequência de palavras em um arquivo texto? Compare alternativas como goroutines com channels, goroutines com WaitGroup, mapa global com Mutex, sync.Map, mapas locais com redução final e pool de workers. Para cada alternativa, indique vantagens, desvantagens, riscos de condição de corrida e custo de sincronização.

**Alternativas sugeridas pela IA:**

| Alternativa | Vantagem | Desvantagem | Risco de corrida |
|---|---|---|---|
| Mapa global + Mutex | Simples de implementar | Alta contenção em leituras intensas | Nenhum (se Mutex correto) |
| sync.Map | Thread-safe nativo | Overhead maior que mapa comum para escritas | Nenhum |
| Channels de resultados | Sem estado compartilhado | Overhead de comunicação e serialização | Nenhum |
| Mapas locais + redução | Sem contenção durante contagem | Memória extra para N mapas | Nenhum |
| Pool de workers | Controla paralelismo | Mais complexo de implementar | Depende da implementação |

**Análise crítica do estudante:**
- A IA apresentou as alternativas de forma equilibrada, apontando trechos de risco concretos.
- Para este problema a contenção com Mutex é um problema real: cada token exige lock. Em um arquivo com ~28 000 tokens, isso gera dezenas de milhares de operações de lock/unlock — exatamente o tipo de carga para o qual Mutex com mapa global performa pior.
- `sync.Map` é mais adequado para cargas de leitura; aqui a carga é majoritariamente de escrita → descartada.
- Channels introduzem serialização desnecessária quando o objetivo é apenas acumular contagens locais.
- **Mapas locais com redução final** elimina toda a contenção durante a fase de contagem, ao custo de N mapas extras na memória e um merge linear ao final.

---

## Etapa 3 — Escolha da estratégia

**Prompt utilizado:**
> Considerando o problema de contar frequência de palavras em um arquivo texto, qual estratégia concorrente em Go parece mais adequada? Justifique considerando correção, simplicidade, risco de condição de corrida, custo de sincronização e desempenho.

**Resposta da IA:** A IA recomendou mapas locais com redução final para este problema, pelos mesmos motivos identificados na etapa anterior.

**Decisão da estudante:** Estratégia **aceita**. A justificativa técnica é sólida: ausência total de estado compartilhado durante a fase de contagem elimina a necessidade de qualquer primitiva de sincronização nessa fase. O merge final é sequencial e trivialmente correto.

---

## Etapa 4 — Planejamento do programa

**Prompt utilizado:**
> Proponha a estrutura de um programa em Go para resolver esse problema. O programa deve conter uma versão sequencial, uma versão concorrente, medição de tempo para as duas versões, comparação dos resultados e impressão das 20 palavras mais frequentes. Não escreva o código ainda; descreva apenas as principais funções necessárias.

**Estrutura proposta pela IA:**
```
readFile(path string) (string, error)
normalizeWord(word string) string
countWordsSequential(text string) map[string]int
countWordsConcurrent(text string, numWorkers int) map[string]int
sameCounts(a, b map[string]int) bool
topN(counts map[string]int, n int) []wordCount
runBuiltinTest() bool
main()
```

**Ajustes feitos:**
- Adicionada struct `wordCount` para encapsular par (palavra, contagem) na ordenação.
- `runBuiltinTest` separada do `main` para deixar o teste embutido claro e reutilizável.
- `topN` retorna slice (não imprime diretamente) para separar responsabilidades.

---

## Etapa 5 — Implementação da versão sequencial

**Prompt utilizado:**
> Implemente em Go a versão sequencial do conta-palavras. O programa deve receber o caminho do arquivo texto por argumento de linha de comando, contar a frequência das palavras, ignorar palavras com menos de 3 caracteres, converter para minúsculas, remover pontuação simples, medir o tempo de execução da versão sequencial e imprimir as 20 palavras mais frequentes.

**Verificações:**
- [x] Programa compila sem erros.
- [x] Arquivo recebido por argumento `os.Args[1]`.
- [x] Tratamento de erro ao abrir arquivo com mensagem descritiva.
- [x] Normalização com `unicode.IsLetter` e `unicode.ToLower`.
- [x] Tempo sequencial impresso com `time.Since`.
- [x] Top 20 ordenadas por frequência decrescente (alfabético em empate).

**Problemas encontrados:**
- Nenhum problema de compilação.
- Necessário usar `len([]rune(word))` em vez de `len(word)` para palavras acentuadas (ex.: `útil` tem 4 runes mas 6 bytes em UTF-8).

---

## Etapa 6 — Revisão crítica da versão sequencial

**Prompt utilizado:**
> Revise o código sequencial abaixo. Verifique se há problemas de correção, normalização das palavras, tratamento de erros, ordenação das frequências e medição de tempo. Sugira melhorias, mas ainda não implemente a versão concorrente.

**Sugestões da IA:**

| Sugestão | Aceita? | Justificativa |
|---|---|---|
| Usar `bufio.Scanner` linha a linha em vez de `os.ReadFile` | Rejeitada | `os.ReadFile` é mais simples e o arquivo cabe em memória |
| Verificar se o arquivo existe antes de abrir | Rejeitada | `os.ReadFile` já retorna erro descritivo |
| Usar `unicode.IsLetter` para normalização (em vez de `strings.Map`) | Aceita | Mais legível e correto para Unicode |
| Ordenação estável em caso de empate de contagem | Aceita | Adicionada ordenação alfabética como critério secundário |
| Adicionar `sort.Stable` em vez de `sort.Slice` | Rejeitada | Desnecessário; critério secundário (alfa) já garante determinismo |

---

## Etapa 7 — Teste com entrada pequena

**Prompt utilizado (criação do arquivo de teste):**
> Crie um pequeno arquivo de teste para validar a contagem de palavras antes de usar o dataset principal. O arquivo deve conter palavras repetidas, letras maiúsculas e minúsculas, pontuação e palavras com menos de 3 caracteres. Informe também qual deve ser o mapa de frequências esperado após aplicar as regras.

**Arquivo `test_input.txt`:**
```
Casa, casa! A casa é azul.
Árvore; árvore? verde.
Go go Go. IA é útil, mas IA erra.
```

**Resultado esperado (conforme roteiro):**
```
casa: 3, árvore: 2, azul: 1, verde: 1, útil: 1, mas: 1, erra: 1
```
Palavras filtradas (< 3 chars): `a`, `é`, `go`, `ia`.

**Resultado produzido pelo programa:**
```
OK — resultado igual ao esperado
```

**Correções necessárias:** nenhuma — primeiro teste passou.

---

## Etapa 8 — Implementação da versão concorrente

**Prompt utilizado:**
> A partir da versão sequencial, implemente uma versão concorrente em Go para a contagem de frequência de palavras. Use a estratégia de mapas locais com redução final. A versão concorrente deve produzir o mesmo mapa de frequências da versão sequencial, medir o tempo de execução concorrente e permitir configurar o número de workers.

**Estratégia implementada:** mapas locais com redução final via `sync.WaitGroup`.

**Trechos sugeridos pela IA e aceitos:**
- Cálculo do `chunkSize` com arredondamento para cima: `(len(words) + numWorkers - 1) / numWorkers`.
- Passagem do índice e do chunk como parâmetros da função anônima (evita captura incorreta de variável de loop).

**Alterações feitas pela estudante:**
- Guard `if start >= len(words) { continue }` para evitar goroutines com chunk vazio quando `numWorkers > len(words)`.
- Guard `if len(words) == 0 { return make(map[string]int) }` para texto vazio.
- `localCounts[i]` inicializado antes do `continue` para garantir que o merge não acesse nil.

**Problemas encontrados:** nenhum de compilação ou execução.

---

## Etapa 9 — Comparação dos resultados

**Prompt utilizado:**
> Adicione ao programa uma função para comparar o mapa de frequências produzido pela versão sequencial com o mapa produzido pela versão concorrente. A comparação deve garantir que os dois mapas tenham exatamente as mesmas palavras com as mesmas frequências.

**Função implementada:** `sameCounts(a, b map[string]int) bool`

**Resultado em todas as execuções:**
```
Resultados iguais: sim
```

Os mapas completos (não apenas o Top 20) foram comparados e são idênticos.

---

## Etapa 10 — Análise de condições de corrida

**Prompt utilizado:**
> Analise a versão concorrente do programa abaixo. Existe alguma condição de corrida? Alguma estrutura de dados é escrita simultaneamente por mais de uma goroutine? Há risco de deadlock? A sincronização usada é necessária? Existe contenção desnecessária?

**Análise da IA:**
- Cada goroutine acessa `localCounts[idx]` — índice distinto para cada goroutine. Nenhuma escrita simultânea no mesmo mapa. Correto.
- O merge ocorre após `wg.Wait()`, portanto a leitura dos mapas locais é segura (happens-before garantido).
- Não há canal sem receptor nem Mutex sem Unlock — deadlock impossível.
- Nenhuma sincronização desnecessária: `WaitGroup` é o mínimo necessário.

**Avaliação crítica:**
- A análise foi específica e apontou trechos concretos do código.
- A IA não confundiu concorrência com paralelismo.
- A IA não sugeriu Mutex desnecessário (o que seria um erro comum).
- Verificação com o race detector: `go run -race . AChristmasCarol_CharlesDickens_English.txt` → **nenhuma corrida detectada**.

---

## Etapa 11 — Testes com diferentes configurações de workers

| Workers | Tempo sequencial | Tempo concorrente |
|---|---|---|
| 1 | 7,3 ms | 8,5 ms |
| 2 | 7,7 ms | 6,5 ms |
| 4 | 7,2 ms | 6,7 ms |
| 8 | 7,2 ms | 6,4 ms |

---

## Etapa 12 — Análise de desempenho

**Prompt utilizado:**
> Analise os tempos de execução obtidos. Explique por que a versão concorrente foi mais rápida, mais lenta ou equivalente à versão sequencial. Considere tamanho do arquivo, custo de criação de goroutines, custo de sincronização, divisão do trabalho, número de núcleos e overhead da combinação dos resultados.
>
> Tempos: sequencial ~7,5 ms; concorrente 1 worker ~8,5 ms; 2 workers ~6,5 ms; 4 workers ~6,7 ms; 8 workers ~6,4 ms.

**Resumo da resposta da IA:**
- Com 1 worker, o overhead de criar goroutine + WaitGroup supera qualquer ganho → versão concorrente é mais lenta.
- Com 2+ workers, há ganho real de ~15 % porque a contagem de tokens é dividida entre núcleos.
- O ganho não cresce linearmente com workers porque: (a) o dataset é pequeno, (b) o merge final é sequencial (Lei de Amdahl), (c) há competição por cache.

**Avaliação crítica da estudante:**
- A análise foi coerente com os dados observados.
- A IA mencionou corretamente a Lei de Amdahl como limitador teórico.
- A IA não superestimou o ganho: reconheceu que para arquivos maiores o speedup seria mais expressivo.
- Um ponto que a IA não destacou: a variação nos tempos sequenciais (~7–10 ms) indica que a medição está sujeita a ruído do sistema operacional. Para análise mais rigorosa seria necessário rodar múltiplas iterações e calcular média/desvio.

---

## Etapa 13 — Registro no README.md

**Prompt utilizado:**
> Com base na implementação abaixo e nos tempos obtidos, ajude a escrever um README.md curto explicando a estratégia concorrente usada, as alternativas consideradas, como os resultados foram comparados, como o tempo foi medido, se houve ganho de desempenho e quais cuidados foram tomados para evitar condições de corrida.

O README foi gerado com base na resposta da IA e revisado criticamente pela estudante. As seguintes alterações foram feitas em relação ao rascunho gerado:
- Adicionada tabela de alternativas com coluna "Motivo de descarte" (a IA havia omitido justificativas claras).
- Reescrito o parágrafo de análise de desempenho para mencionar a Lei de Amdahl explicitamente.
- Adicionada nota sobre `len([]rune(word))` vs `len(word)` na seção de dificuldades.

---

## Respostas às perguntas finais

**Qual ferramenta de IA foi utilizada?**  
Claude Code (claude-sonnet-4-6), integrado ao terminal no Windows 11.

**Qual estratégia concorrente foi escolhida?**  
Mapas locais com redução final via `sync.WaitGroup`.

**Quais alternativas foram consideradas?**  
Mapa global com Mutex, sync.Map, channels, pool de workers.

**Por que a estratégia escolhida pareceu mais adequada?**  
Ausência total de estado compartilhado durante a contagem elimina contenção e risco de corrida, mantendo o código simples.

**O resultado concorrente foi exatamente igual ao sequencial?**  
Sim, em todas as configurações testadas (1, 2, 4 e 8 workers).

**A versão concorrente melhorou o desempenho?**  
Marginalmente (~15 %) com 2+ workers. O dataset pequeno limita o ganho absoluto.

**Onde poderia ocorrer condição de corrida?**  
Em uma implementação ingênua com mapa global sem proteção. Na implementação atual, não há risco: cada goroutine escreve em seu próprio mapa privado.

**A sincronização usada era necessária?**  
Sim. O `sync.WaitGroup` é o mínimo necessário para garantir que o merge só ocorra após todas as goroutines finalizarem.

**Houve contenção?**  
Não durante a contagem. O merge é sequencial, portanto sem contenção.

**A IA sugeriu alguma solução problemática?**  
A IA sugeriu usar `bufio.Scanner` linha a linha (desnecessário para este caso) e `sort.Stable` (redundante dado o critério de desempate). Ambas rejeitadas.

**O que precisou ser corrigido na solução sugerida pela IA?**  
Nenhuma correção crítica. Ajustes menores: guard para chunks vazios e inicialização correta de `localCounts[i]` antes do `continue`.

**Qual é a diferença entre simplesmente usar recursos concorrentes e construir uma boa solução concorrente?**  
Usar goroutines sem cuidado (ex.: mapa global sem Mutex) produz resultados incorretos por condição de corrida. Uma boa solução concorrente elimina o estado compartilhado onde possível, usa a primitiva de sincronização mínima necessária, verifica a correção contra um oráculo sequencial e mede o desempenho para confirmar que há ganho real — não assumindo que mais goroutines significa mais velocidade.
