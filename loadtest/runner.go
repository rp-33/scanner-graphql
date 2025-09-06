package loadtest

import (
	"fmt"
	"io/ioutil"
	"os"
	"sync"
	"time"

	"scanner/graphql"
	"scanner/reporter"
)

// RunLoadTest ahora recibe token opcional y genera CSV
func RunLoadTest(url, query string, variables map[string]interface{}, concurrency, duration int, token string) {
	var wg sync.WaitGroup
	requests := make(chan int, concurrency)
	stats := reporter.New()

	stop := time.After(time.Duration(duration) * time.Second)

	// Generar solicitudes hasta que se cumpla la duración
	go func() {
		for {
			select {
			case <-stop:
				close(requests)
				return
			default:
				requests <- 1
			}
		}
	}()

	// progreso en vivo
	ticker := time.NewTicker(1 * time.Second)
	quit := make(chan struct{})
	go func() {
		for {
			select {
			case <-ticker.C:
				stats.PrintProgress()
			case <-quit:
				ticker.Stop()
				return
			}
		}
	}()

	// Ejecutar workers concurrentes
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range requests {
				start := time.Now()
				resp, err := graphql.SendGraphQLRequest(url, query, variables, token)
				latency := time.Since(start)

				if err != nil {
					stats.Record(latency, false, 0, 0, 0)
					continue
				}

				body, _ := ioutil.ReadAll(resp.Body)
				_ = resp.Body.Close()

				stats.Record(latency, resp.StatusCode == 200, resp.StatusCode, int64(len(body)), int64(len(query)))
			}
		}()
	}

	wg.Wait()
	close(quit)

	// Finalizar métricas
	stats.Stop()
	stats.Summary()

	// Guardar CSV
	csvFile := fmt.Sprintf("reporte_%d.csv", time.Now().Unix())
	err := stats.SaveCSV(csvFile)
	if err != nil {
		fmt.Println("❌ Error guardando CSV:", err)
	} else {
		fmt.Println("✅ Reporte CSV guardado en:", csvFile)
	}

	// Crear resumen de métricas
	summary := stats.ToSummary()

	// Tomar API key de DeepSeek desde variable de entorno
	deepSeekKey := os.Getenv("DEESEEK_API_KEY")

	if deepSeekKey == "" {
		fmt.Println("⚠️  No se encontró la variable DEEPSEEK_API_KEY, se omite la explicación con LLM.")
		return
	}

	llmOutput, err := SendMetricsToLLM(deepSeekKey, summary)
	if err != nil {
		fmt.Println("❌ Error llamando al LLM:", err)
	} else {
		fmt.Println("\n🧠 Explicación generada por LLM:")
		fmt.Println(llmOutput)
	}


}
