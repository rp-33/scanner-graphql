package loadtest

import (
	"fmt"
	"io/ioutil"
	"os"
	"sync"
	"time"

	"scanner/graphql"
	"scanner/httpclient"
	"scanner/reporter"
)

// RunTest ejecuta la prueba según el modo: "graphql" o "http"
func RunTest(mode, url, method, queryOrBody string, variables map[string]interface{}, headers map[string]string, concurrency, duration int, token string) {
	var wg sync.WaitGroup
	requests := make(chan int, concurrency)
	stats := reporter.New()
	stop := time.After(time.Duration(duration) * time.Second)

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

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range requests {
				start := time.Now()
				var respBody []byte
				var status int
				var err error

				if mode == "graphql" {
					resp, e := graphql.SendGraphQLRequest(url, queryOrBody, variables, token)
					err = e
					if resp != nil {
						status = resp.StatusCode
						respBody, _ = ioutil.ReadAll(resp.Body)
						resp.Body.Close()
					}
				} else { // http
					resp, e := httpclient.SendHTTPRequest(method, url, headers, []byte(queryOrBody))
					err = e
					if resp != nil {
						status = resp.StatusCode
						respBody, _ = ioutil.ReadAll(resp.Body)
						resp.Body.Close()
					}
				}

				latency := time.Since(start)
				stats.Record(latency, err == nil && status == 200, status, int64(len(respBody)), int64(len(queryOrBody)))
			}
		}()
	}

	wg.Wait()
	close(quit)

	stats.Stop()
	stats.Summary()

	// Guardar CSV
	csvFile := fmt.Sprintf("reporte_%d.csv", time.Now().Unix())
	if err := stats.SaveCSV(csvFile); err != nil {
		fmt.Println("❌ Error guardando CSV:", err)
	} else {
		fmt.Println("✅ Reporte CSV guardado en:", csvFile)
	}

	// LLM
	deepSeekKey := os.Getenv("DEESEEK_API_KEY")
	if deepSeekKey != "" {
		summary := stats.ToSummary()
		llmOutput, err := SendMetricsToLLM(deepSeekKey, summary)
		if err != nil {
			fmt.Println("❌ Error llamando al LLM:", err)
		} else {
			fmt.Println("\n🧠 Explicación generada por LLM:")
			fmt.Println(llmOutput)
		}
	} else {
		fmt.Println("⚠️  No se encontró DEESEEK_API_KEY, se omite explicación con LLM.")
	}
}
