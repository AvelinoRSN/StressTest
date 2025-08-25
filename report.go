package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Report representa o relatório final dos testes de carga
type Report struct {
	Results             *TestResults
	Duration            time.Duration
	AverageResponseTime time.Duration
	MinResponseTime     time.Duration
	MaxResponseTime     time.Duration
	RequestsPerSecond   float64
}

// GenerateReport gera um relatório completo baseado nos resultados dos testes
func GenerateReport(results *TestResults, duration time.Duration) *Report {
	report := &Report{
		Results:  results,
		Duration: duration,
	}
	
	report.calculateResponseTimeStats()
	
	if duration.Seconds() > 0 {
		report.RequestsPerSecond = float64(results.TotalRequests) / duration.Seconds()
	}
	
	return report
}

// calculateResponseTimeStats calcula estatísticas de tempo de resposta
func (r *Report) calculateResponseTimeStats() {
	if len(r.Results.Results) == 0 {
		return
	}
	
	var totalDuration time.Duration
	var minDuration time.Duration
	var maxDuration time.Duration
	var validRequests int
	
	// Encontrar o primeiro request válido para inicializar min/max
	for _, result := range r.Results.Results {
		if result.Error == nil {
			minDuration = result.Duration
			maxDuration = result.Duration
			break
		}
	}
	
	// Calcular estatísticas
	for _, result := range r.Results.Results {
		if result.Error == nil {
			totalDuration += result.Duration
			validRequests++
			
			if result.Duration < minDuration {
				minDuration = result.Duration
			}
			if result.Duration > maxDuration {
				maxDuration = result.Duration
			}
		}
	}
	
	if validRequests > 0 {
		r.AverageResponseTime = totalDuration / time.Duration(validRequests)
		r.MinResponseTime = minDuration
		r.MaxResponseTime = maxDuration
	}
}

// Print exibe o relatório completo no console
func (r *Report) Print() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println(" RELATÓRIO DE TESTES DE CARGA")
	fmt.Println(strings.Repeat("=", 60))
	
	fmt.Printf("⏱  Tempo Total de Execução: %s\n", r.Duration)
	fmt.Printf(" Requests por Segundo: %.2f\n", r.RequestsPerSecond)
	fmt.Printf(" Total de Requests: %d\n", r.Results.TotalRequests)
	
	successRate := float64(r.Results.SuccessfulRequests) / float64(r.Results.TotalRequests) * 100
	fmt.Printf("✅ Requests com Status 200: %d (%.1f%%)\n", r.Results.SuccessfulRequests, successRate)
	fmt.Printf("❌ Requests com Falha: %d\n", r.Results.FailedRequests)
	
	fmt.Println("\n  ESTATÍSTICAS DE TEMPO DE RESPOSTA:")
	fmt.Printf("   • Tempo Médio: %s\n", r.AverageResponseTime)
	fmt.Printf("   • Tempo Mínimo: %s\n", r.MinResponseTime)
	fmt.Printf("   • Tempo Máximo: %s\n", r.MaxResponseTime)
	
	r.printStatusCodeDistribution()
	
	fmt.Println(strings.Repeat("=", 60))
}

// printStatusCodeDistribution exibe a distribuição de códigos de status HTTP
func (r *Report) printStatusCodeDistribution() {
	if len(r.Results.StatusCodeDistribution) == 0 {
		return
	}
	
	fmt.Println("\n📋 DISTRIBUIÇÃO DE CÓDIGOS DE STATUS:")
	
	type statusCount struct {
		status int
		count  int
	}
	
	var statusCounts []statusCount
	for status, count := range r.Results.StatusCodeDistribution {
		statusCounts = append(statusCounts, statusCount{status, count})
	}
	
	sort.Slice(statusCounts, func(i, j int) bool {
		return statusCounts[i].count > statusCounts[j].count
	})
	
	for _, sc := range statusCounts {
		percentage := float64(sc.count) / float64(r.Results.TotalRequests) * 100
		statusEmoji := r.getStatusEmoji(sc.status)
		fmt.Printf("   %s Status %d: %d requests (%.1f%%)\n", statusEmoji, sc.status, sc.count, percentage)
	}
}

// getStatusEmoji retorna emoji baseado no código de status HTTP
func (r *Report) getStatusEmoji(statusCode int) string {
	switch {
	case statusCode >= 200 && statusCode < 300:
		return "✅"
	case statusCode >= 300 && statusCode < 400:
		return "🔄"
	case statusCode >= 400 && statusCode < 500:
		return "⚠️"
	case statusCode >= 500:
		return "❌"
	default:
		return "❓"
	}
}
