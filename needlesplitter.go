package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

type Result struct {
	Chunk string
	Score int
}


func Razbivka(text string, chunkSize int) []string {
	var chunks []string
	runes := []rune(text) 
	
	for i := 0; i < len(runes); i += chunkSize {
		end := i + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, string(runes[i:end]))
	}
	return chunks
}


func Similarity(query, chunk string) int {
	count := 0
	qWords := strings.Fields(strings.ToLower(query))
	cWords := strings.Fields(strings.ToLower(chunk))

	for _, qWord := range qWords {
		for _, cWord := range cWords {
			if qWord == cWord {
				count++
				break
			}
		}
	}
	return count
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Здравствуйте, введите название файла: ")
	fileName, _ := reader.ReadString('\n')
	fileName = strings.TrimSpace(fileName)

	
	content, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Printf("К сожалению, файл '%s' не был найден!\n", fileName)
		return
	}
	fmt.Println("Файл успешно открыт")

	text := string(content)
	chunkSize := 100
	chunks := Razbivka(text, chunkSize)

	fmt.Print("Введите поисковый запрос: ")
	query, _ := reader.ReadString('\n')
	query = strings.TrimSpace(query)

	
	resultsChan := make(chan Result, len(chunks))
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)
		
		go func(c string) {
			defer wg.Done()
			score := Similarity(query, c)
			resultsChan <- Result{Chunk: c, Score: score}
		}(chunk)
	}

	
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var bestChunk string
	bestScore := -1

	for res := range resultsChan {
		if res.Score > bestScore {
			bestScore = res.Score
			bestChunk = res.Chunk
		}
	}

	if bestScore > 0 {
		fmt.Printf("\nСовпало слов: %d\n", bestScore)
		fmt.Printf("Содержимое найденного чанка:\n%s\n", bestChunk)
	} else {
		fmt.Println("\nПо вашему запросу ничего не найдено.")
	}
}