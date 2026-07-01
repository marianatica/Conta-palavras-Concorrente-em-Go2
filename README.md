# Conta-palavras Concorrente em Go

Implementação de um contador de frequência de palavras em Go com versão sequencial e versão concorrente, desenvolvida com apoio da ferramenta de IA **Claude Code**.

---

## Problema

O programa lê um arquivo `.txt`, conta a frequência de cada palavra e imprime as 20 mais frequentes. Duas versões são implementadas: **sequencial** (referência de correção) e **concorrente** (exploração de paralelismo com goroutines).

---

## Compilação e execução

**Pré-requisito:** Go 1.21 ou superior.

```bash
# Clonar o repositório
git clone https://github.com/marianatica/Conta-palavras-Concorrente-em-Go2.git
cd Conta-palavras-Concorrente-em-Go2

# Baixar o dataset (se não estiver incluído)
curl -L -o AChristmasCarol_CharlesDickens_English.txt \
  https://raw.githubusercontent.com/FilipeLopesPires/LargeText-WordCount/main/datasets/AChristmasCarol_CharlesDickens/AChristmasCarol_CharlesDickens_English.txt

# Executar (4 workers padrão)
go run . AChristmasCarol_CharlesDickens_English.txt

# Executar com número específico de workers
go run . AChristmasCarol_CharlesDickens_English.txt 1
go run . AChristmasCarol_CharlesDickens_English.txt 2
go run . AChristmasCarol_CharlesDickens_English.txt 4
go run . AChristmasCarol_CharlesDickens_English.txt 8
```

O programa sempre executa primeiro um **teste automático** com entrada pequena e resultado esperado conhecido antes de processar o dataset principal.

---

## Estratégia concorrente escolhida: Mapas locais com redução final

### Como funciona

1. Os tokens do texto são obtidos com `strings.Fields`.
2. Os tokens são divididos em N fatias (_chunks_) de tamanho aproximadamente igual.
3. N goroutines são lançadas; cada uma processa seu chunk e acumula contagens em seu **próprio mapa local** (sem compartilhamento).
4. Um `sync.WaitGroup` garante que o mapa principal só seja construído após todas as goroutines finalizarem.
5. A **redução** (merge dos mapas locais) acontece sequencialmente no goroutine principal.

### Por que esta estratégia

| Critério | Avaliação |
|---|---|
| Ausência de condição de corrida | Cada goroutine escreve apenas em seu mapa privado |
| Necessidade de Mutex | Nenhuma — não há estrutura compartilhada durante a contagem |
| Contenção | Zero durante a fase de contagem |
| Overhead | Criação de N goroutines + merge final (linear no número de palavras únicas) |
| Simplicidade | Alta — código direto e fácil de auditar |

### Alternativas consideradas

| Alternativa | Motivo de descarte |
|---|---|
| Mapa global com `sync.Mutex` | Alta contenção — cada palavra exige lock/unlock |
| `sync.Map` | Overhead maior que mapa local para carga de escritas intensas |
| Goroutines com channels | Custo de comunicação supera ganho para arquivos pequenos |
| Pool de workers com canal de tarefas | Útil para I/O intensivo; excessivo para contagem em memória |

---

## Normalização das palavras

Função `normalizeWord`:
- Itera rune a rune (suporte completo a Unicode/acentuação)
- Mantém apenas `unicode.IsLetter` — remove pontuação automaticamente
- Converte para minúsculas com `unicode.ToLower`
- Palavras com menos de 3 runes são descartadas

---

## Comparação entre resultados

A função `sameCounts` compara os **mapas completos** de frequência:
1. Verifica se os dois mapas têm o mesmo número de palavras únicas.
2. Para cada palavra do mapa sequencial, verifica se o concorrente tem a mesma contagem.

O programa imprime `Resultados iguais: sim` somente quando os mapas são idênticos.

---

## O que foi medido

Apenas a **fase de contagem** (`countWordsSequential` e `countWordsConcurrent`). A leitura do arquivo (`readFile`) não é incluída na medição, para isolar o comportamento do algoritmo de contagem em si.

---

## Tempos de execução — AChristmasCarol (163 KB)

| Configuração | Tempo sequencial | Tempo concorrente |
|---|---|---|
| 1 worker | ~7,3 ms | ~8,5 ms |
| 2 workers | ~7,7 ms | ~6,5 ms |
| 4 workers | ~7,2 ms | ~6,7 ms |
| 8 workers | ~7,2 ms | ~6,4 ms |

---

## Análise de desempenho

A versão concorrente é marginalmente mais rápida a partir de 2 workers (ganho de ~15 %), mas o speedup é modesto. As causas são:

- **Dataset pequeno (163 KB):** o tempo de contagem já é baixo (~7 ms), deixando pouco espaço para ganho absoluto.
- **Overhead de criação de goroutines:** lançar N goroutines tem custo fixo que, para arquivos pequenos, representa fração relevante do tempo total.
- **Overhead de merge:** a redução final percorre todos os mapas locais sequencialmente.
- **Gargalo de memória:** mapas de hash competem por cache L2/L3 quando muitas goroutines são ativas simultaneamente.

Para arquivos maiores (dezenas de MB), a versão concorrente tenderia a apresentar speedup mais expressivo, pois o custo fixo de criação de goroutines e merge se torna desprezível em relação ao trabalho útil.

---

## Condições de corrida

**Não há condição de corrida** nesta implementação:

- Cada goroutine acessa exclusivamente `localCounts[idx]`, seu próprio mapa.
- Nenhum mapa é escrito por mais de uma goroutine.
- O mapa `result` é construído somente após `wg.Wait()`, quando todas as goroutines já terminaram.
- Verificação com `go run -race . AChristmasCarol_CharlesDickens_English.txt` não reporta nenhuma corrida.

---

## Principais dificuldades

- **Normalização com Unicode:** usar `len(word)` conta bytes, não caracteres. É necessário `len([]rune(word))` para obter o número real de caracteres, especialmente com palavras acentuadas como `útil` (4 runes, mas 6 bytes em UTF-8).
- **Escolha da estratégia concorrente:** é tentador usar um mapa global protegido por Mutex, mas a alta contenção nesse padrão anula o ganho de paralelismo para cargas de escrita intensas.
- **Verificar correção antes de medir desempenho:** testar com entrada pequena de resultado conhecido é essencial antes de confiar nos tempos.

---

## Dataset

`AChristmasCarol_CharlesDickens_English.txt` — disponível no repositório.  
Fonte original: [FilipeLopesPires/LargeText-WordCount](https://github.com/FilipeLopesPires/LargeText-WordCount)
