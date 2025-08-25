package main

import (
	"net/http"
	"sync"
	"time"
)

// RequestResult representa o resultado de um request HTTP individual
type RequestResult struct {
	StatusCode int
	Duration   time.Duration
	Error      error
	Timestamp  time.Time
}

// TestResults contém todos os resultados dos testes de carga
type TestResults struct {
	Results                []RequestResult
	TotalRequests          int
	SuccessfulRequests     int
	FailedRequests         int
	StatusCodeDistribution map[int]int
	mutex                  sync.RWMutex
}

// StressTester é a estrutura principal do testador de carga
type StressTester struct {
	URL           string
	TotalRequests int
	Concurrency   int
	Client        *http.Client
}

// NewStressTester cria uma nova instância do StressTester
func NewStressTester(url string, totalRequests, concurrency int) *StressTester {
	return &StressTester{
		URL:           url,
		TotalRequests: totalRequests,
		Concurrency:   concurrency,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Run executa todos os testes de carga
func (st *StressTester) Run() *TestResults {
	results := &TestResults{
		Results:                make([]RequestResult, 0, st.TotalRequests),
		StatusCodeDistribution: make(map[int]int),
	}

	requestChan := make(chan int, st.TotalRequests)
	resultChan := make(chan RequestResult, st.TotalRequests)
	
	var wg sync.WaitGroup
	
	// Iniciar goroutines de trabalho
	for i := 0; i < st.Concurrency; i++ {
		wg.Add(1)
		go st.worker(requestChan, resultChan, &wg)
	}
	
	// Enviar todos os requests para o canal
	go func() {
		for i := 0; i < st.TotalRequests; i++ {
			requestChan <- i
		}
		close(requestChan)
	}()
	
	// Goroutine para fechar o canal de resultados
	go func() {
		wg.Wait()
		close(resultChan)
	}()
	
	// Coletar resultados
	for result := range resultChan {
		results.addResult(result)
	}
	
	return results
}

// worker executa requests HTTP em uma goroutine
func (st *StressTester) worker(requestChan <-chan int, resultChan chan<- RequestResult, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for range requestChan {
		result := st.makeRequest()
		resultChan <- result
	}
}

// makeRequest executa um request HTTP individual
func (st *StressTester) makeRequest() RequestResult {
	startTime := time.Now()
	
	resp, err := st.Client.Get(st.URL)
	
	duration := time.Since(startTime)
	timestamp := startTime
	
	if err != nil {
		return RequestResult{
			StatusCode: 0,
			Duration:   duration,
			Error:      err,
			Timestamp:  timestamp,
		}
	}
	
	defer resp.Body.Close()
	
	return RequestResult{
		StatusCode: resp.StatusCode,
		Duration:   duration,
		Error:      nil,
		Timestamp:  timestamp,
	}
}

// addResult adiciona um resultado aos resultados totais de forma thread-safe
func (st *TestResults) addResult(result RequestResult) {
	st.mutex.Lock()
	defer st.mutex.Unlock()
	
	st.Results = append(st.Results, result)
	st.TotalRequests++
	
	if result.Error != nil {
		st.FailedRequests++
	} else {
		st.StatusCodeDistribution[result.StatusCode]++
		
		if result.StatusCode == 200 {
			st.SuccessfulRequests++
		}
	}
}

// GetStats obtém estatísticas dos resultados de forma thread-safe
func (st *TestResults) GetStats() (int, int, int, map[int]int) {
	st.mutex.RLock()
	defer st.mutex.RUnlock()
	
	statusCopy := make(map[int]int)
	for k, v := range st.StatusCodeDistribution {
		statusCopy[k] = v
	}
	
	return st.TotalRequests, st.SuccessfulRequests, st.FailedRequests, statusCopy
}
