package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// readFile lê o conteúdo de um arquivo e retorna como string.
func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// normalizeWord converte para minúsculas e remove toda pontuação,
// mantendo apenas letras unicode (suporta acentuação).
func normalizeWord(word string) string {
	var b strings.Builder
	for _, r := range word {
		if unicode.IsLetter(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// countWordsSequential realiza a contagem de frequência de palavras
// sem uso de concorrência. Serve como referência de correção.
func countWordsSequential(text string) map[string]int {
	counts := make(map[string]int)
	for _, raw := range strings.Fields(text) {
		word := normalizeWord(raw)
		if len([]rune(word)) >= 3 {
			counts[word]++
		}
	}
	return counts
}

// countWordsConcurrent realiza a contagem usando a estratégia de
// mapas locais com redução final:
//   - divide os tokens entre numWorkers goroutines
//   - cada goroutine acumula em seu próprio mapa (sem compartilhamento)
//   - após todas finalizarem, o mapa principal é construído por redução sequencial
//
// Não há escrita simultânea em nenhuma estrutura compartilhada,
// portanto não há condição de corrida.
func countWordsConcurrent(text string, numWorkers int) map[string]int {
	words := strings.Fields(text)
	if len(words) == 0 {
		return make(map[string]int)
	}

	chunkSize := (len(words) + numWorkers - 1) / numWorkers
	localCounts := make([]map[string]int, numWorkers)
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		localCounts[i] = make(map[string]int)
		start := i * chunkSize
		if start >= len(words) {
			continue
		}
		end := start + chunkSize
		if end > len(words) {
			end = len(words)
		}
		wg.Add(1)
		go func(idx int, chunk []string) {
			defer wg.Done()
			for _, raw := range chunk {
				word := normalizeWord(raw)
				if len([]rune(word)) >= 3 {
					localCounts[idx][word]++
				}
			}
		}(i, words[start:end])
	}

	wg.Wait()

	result := make(map[string]int)
	for _, m := range localCounts {
		for word, count := range m {
			result[word] += count
		}
	}
	return result
}

// sameCounts verifica se dois mapas de frequência são idênticos.
func sameCounts(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for word, count := range a {
		if b[word] != count {
			return false
		}
	}
	return true
}

type wordCount struct {
	word  string
	count int
}

// topN retorna as n palavras mais frequentes em ordem decrescente.
// Em caso de empate de contagem, ordena alfabeticamente.
func topN(counts map[string]int, n int) []wordCount {
	pairs := make([]wordCount, 0, len(counts))
	for word, count := range counts {
		pairs = append(pairs, wordCount{word, count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].word < pairs[j].word
	})
	if n > len(pairs) {
		n = len(pairs)
	}
	return pairs[:n]
}

// runBuiltinTest valida a versão sequencial com entrada pequena e
// resultado esperado conhecido (conforme especificado no roteiro).
func runBuiltinTest() bool {
	fmt.Println("=== Teste com entrada pequena ===")

	testText := "Casa, casa! A casa é azul.\nÁrvore; árvore? verde.\nGo go Go. IA é útil, mas IA erra."

	expected := map[string]int{
		"casa":   3,
		"árvore": 2,
		"azul":   1,
		"verde":  1,
		"útil":   1,
		"mas":    1,
		"erra":   1,
	}

	got := countWordsSequential(testText)

	if sameCounts(got, expected) {
		fmt.Println("OK — resultado igual ao esperado")
		fmt.Println()
		return true
	}

	fmt.Println("FALHOU")
	fmt.Printf("Esperado: %v\n", expected)
	fmt.Printf("Obtido:   %v\n", got)
	fmt.Println()
	return false
}

func main() {
	if !runBuiltinTest() {
		os.Exit(1)
	}

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Uso: go run . <arquivo.txt> [numWorkers]")
		os.Exit(1)
	}

	filePath := os.Args[1]
	numWorkers := 4
	if len(os.Args) >= 3 {
		if _, err := fmt.Sscanf(os.Args[2], "%d", &numWorkers); err != nil || numWorkers < 1 {
			fmt.Fprintln(os.Stderr, "numWorkers deve ser um inteiro >= 1")
			os.Exit(1)
		}
	}

	text, err := readFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler arquivo: %v\n", err)
		os.Exit(1)
	}

	// Versão sequencial — apenas a fase de contagem é medida
	startSeq := time.Now()
	seqCounts := countWordsSequential(text)
	durSeq := time.Since(startSeq)

	// Versão concorrente — apenas a fase de contagem é medida
	startCon := time.Now()
	conCounts := countWordsConcurrent(text, numWorkers)
	durCon := time.Since(startCon)

	equal := sameCounts(seqCounts, conCounts)
	equalStr := "sim"
	if !equal {
		equalStr = "não"
	}

	fmt.Printf("Arquivo:            %s\n", filePath)
	fmt.Printf("Workers:            %d\n", numWorkers)
	fmt.Printf("Tempo sequencial:   %v\n", durSeq)
	fmt.Printf("Tempo concorrente:  %v\n", durCon)
	fmt.Printf("Resultados iguais:  %s\n", equalStr)
	fmt.Println("\nTop 20 palavras:")
	for i, wc := range topN(seqCounts, 20) {
		fmt.Printf("  %2d. %-20s %d\n", i+1, wc.word, wc.count)
	}
}
