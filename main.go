package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/spf13/cobra"
)

type StressTest struct {
	URL         string
	TotalRequests int
	Concurrency   int
	Client        *http.Client
	Results       *TestResults
}

type TestResults struct {
	TotalTime        time.Duration
	TotalRequests    int
	SuccessfulRequests int
	StatusCodes      map[int]int
	mu               sync.RWMutex
}

func NewStressTest(url string, totalRequests, concurrency int) *StressTest {
	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	return &StressTest{
		URL:            url,
		TotalRequests:  totalRequests,
		Concurrency:    concurrency,
		Client:         client,
		Results:        &TestResults{StatusCodes: make(map[int]int)},
	}
}

func (st *StressTest) Run() error {
	startTime := time.Now()
	
	// Criar workers para processar requests
	requestChan := make(chan int, st.TotalRequests)
	resultChan := make(chan *RequestResult, st.TotalRequests)
	
	// Inicializar workers
	var wg sync.WaitGroup
	for i := 0; i < st.Concurrency; i++ {
		wg.Add(1)
		go st.worker(&wg, requestChan, resultChan)
	}
	
	// Enviar requests para os workers
	go func() {
		for i := 0; i < st.TotalRequests; i++ {
			requestChan <- i
		}
		close(requestChan)
	}()
	
	// Coletar resultados
	go func() {
		wg.Wait()
		close(resultChan)
	}()
	
	// Processar resultados
	for result := range resultChan {
		st.Results.mu.Lock()
		st.Results.TotalRequests++
		if result.StatusCode == 200 {
			st.Results.SuccessfulRequests++
		}
		st.Results.StatusCodes[result.StatusCode]++
		st.Results.mu.Unlock()
	}
	
	st.Results.TotalTime = time.Since(startTime)
	return nil
}

type RequestResult struct {
	StatusCode int
	Error      error
}

func (st *StressTest) worker(wg *sync.WaitGroup, requestChan <-chan int, resultChan chan<- *RequestResult) {
	defer wg.Done()
	
	for range requestChan {
		result := st.makeRequest()
		resultChan <- result
	}
}

func (st *StressTest) makeRequest() *RequestResult {
	req, err := http.NewRequest("GET", st.URL, nil)
	if err != nil {
		return &RequestResult{StatusCode: 0, Error: err}
	}
	
	req.Header.Set("User-Agent", "StressTest/1.0")
	
	resp, err := st.Client.Do(req)
	if err != nil {
		return &RequestResult{StatusCode: 0, Error: err}
	}
	defer resp.Body.Close()
	
	// Consumir o body para liberar a conexão
	io.Copy(io.Discard, resp.Body)
	
	return &RequestResult{StatusCode: resp.StatusCode, Error: nil}
}

func (st *StressTest) PrintReport() {
	fmt.Println("\n=== RELATÓRIO DE TESTE DE CARGA ===")
	fmt.Printf("URL: %s\n", st.URL)
	fmt.Printf("Total de Requests: %d\n", st.Results.TotalRequests)
	fmt.Printf("Concorrência: %d\n", st.Concurrency)
	fmt.Printf("Tempo Total: %v\n", st.Results.TotalTime)
	fmt.Printf("Requests com Sucesso (200): %d\n", st.Results.SuccessfulRequests)
	fmt.Printf("Taxa de Sucesso: %.2f%%\n", float64(st.Results.SuccessfulRequests)/float64(st.Results.TotalRequests)*100)
	fmt.Printf("Requests por Segundo: %.2f\n", float64(st.Results.TotalRequests)/st.Results.TotalTime.Seconds())
	
	fmt.Println("\nDistribuição de Códigos de Status:")
	for statusCode, count := range st.Results.StatusCodes {
		fmt.Printf("  %d: %d requests (%.2f%%)\n", statusCode, count, float64(count)/float64(st.Results.TotalRequests)*100)
	}
	fmt.Println("=====================================")
}

func main() {
	var url string
	var requests int
	var concurrency int

	rootCmd := &cobra.Command{
		Use:   "stress-test",
		Short: "Sistema de teste de carga para serviços web",
		Long: `Sistema CLI para realizar testes de carga em serviços web.
		
Exemplo de uso:
  stress-test --url=http://google.com --requests=1000 --concurrency=10`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if url == "" {
				return fmt.Errorf("URL é obrigatória")
			}
			
			if requests <= 0 {
				return fmt.Errorf("número de requests deve ser maior que 0")
			}
			
			if concurrency <= 0 {
				return fmt.Errorf("concorrência deve ser maior que 0")
			}
			
			if concurrency > requests {
				concurrency = requests
			}
			
			fmt.Printf("Iniciando teste de carga...\n")
			fmt.Printf("URL: %s\n", url)
			fmt.Printf("Total de Requests: %d\n", requests)
			fmt.Printf("Concorrência: %d\n", concurrency)
			fmt.Println("Executando...")
			
			stressTest := NewStressTest(url, requests, concurrency)
			
			if err := stressTest.Run(); err != nil {
				return fmt.Errorf("erro durante o teste: %v", err)
			}
			
			stressTest.PrintReport()
			return nil
		},
	}

	rootCmd.Flags().StringVar(&url, "url", "", "URL do serviço a ser testado (obrigatório)")
	rootCmd.Flags().IntVar(&requests, "requests", 0, "Número total de requests (obrigatório)")
	rootCmd.Flags().IntVar(&concurrency, "concurrency", 0, "Número de chamadas simultâneas (obrigatório)")
	
	rootCmd.MarkFlagRequired("url")
	rootCmd.MarkFlagRequired("requests")
	rootCmd.MarkFlagRequired("concurrency")

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Erro: %v\n", err)
		os.Exit(1)
	}
} 