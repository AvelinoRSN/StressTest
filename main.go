package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func main() {
	url := flag.String("url", "", "URL do serviço a ser testado")
	requests := flag.Int("requests", 0, "Número total de requests")
	concurrency := flag.Int("concurrency", 0, "Número de chamadas simultâneas")
	
	flag.Parse()
	
	// Validar parâmetros obrigatórios
	if *url == "" {
		log.Fatal("Erro: URL é obrigatória. Use --url=<url>")
	}
	
	if *requests <= 0 {
		log.Fatal("Erro: Número de requests deve ser maior que 0. Use --requests=<número>")
	}
	
	if *concurrency <= 0 {
		log.Fatal("Erro: Nível de concorrência deve ser maior que 0. Use --concurrency=<número>")
	}
	
	if *concurrency > *requests {
		log.Fatal("Erro: Nível de concorrência não pode ser maior que o número total de requests")
	}
	
	fmt.Printf(" Iniciando teste de carga...\n")
	fmt.Printf(" URL: %s\n", *url)
	fmt.Printf(" Total de requests: %d\n", *requests)
	fmt.Printf(" Concorrência: %d\n", *concurrency)
	fmt.Println(strings.Repeat("=", 50))
	
	// Criar instância do testador de carga
	stressTester := NewStressTester(*url, *requests, *concurrency)
	
	// Executar os testes
	startTime := time.Now()
	results := stressTester.Run()
	duration := time.Since(startTime)
	
	// Gerar e exibir relatório
	report := GenerateReport(results, duration)
	report.Print()
	
	os.Exit(0)
}
