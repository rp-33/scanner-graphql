package reporter

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"
)

// RequestRecord guarda información de cada request individual
type RequestRecord struct {
	Timestamp time.Time
	Latency   time.Duration
	Success   bool
	Status    int
	BytesIn   int64
	BytesOut  int64
}

// Stats almacena las métricas de las peticiones
type Stats struct {
	mu        sync.Mutex
	start     time.Time
	end       time.Time
	latencies []time.Duration
	success   int
	failures  int
	statusMap map[int]int
	bytesIn   int64
	bytesOut  int64
	records   []RequestRecord
}

// MetricsSummary representa el resumen de métricas que se enviará al LLM
type MetricsSummary struct {
	TotalRequests int     `json:"total_requests"`
	Success       int     `json:"success"`
	Failures      int     `json:"failures"`
	RPS           float64 `json:"rps"`
	P50           int64   `json:"p50_ms"`
	P90           int64   `json:"p90_ms"`
	P95           int64   `json:"p95_ms"`
	P99           int64   `json:"p99_ms"`
}


// New crea una nueva instancia de Stats
func New() *Stats {
	return &Stats{
		start:     time.Now(),
		statusMap: make(map[int]int),
	}
}

// Record registra una petición
func (s *Stats) Record(latency time.Duration, success bool, status int, bytesIn, bytesOut int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.latencies = append(s.latencies, latency)
	if success {
		s.success++
	} else {
		s.failures++
	}
	if status > 0 {
		s.statusMap[status]++
	}
	s.bytesIn += bytesIn
	s.bytesOut += bytesOut

	// Guardar request individual
	s.records = append(s.records, RequestRecord{
		Timestamp: time.Now(),
		Latency:   latency,
		Success:   success,
		Status:    status,
		BytesIn:   bytesIn,
		BytesOut:  bytesOut,
	})
}

// Stop marca el fin de la prueba
func (s *Stats) Stop() {
	s.end = time.Now()
}

// PrintProgress muestra el progreso parcial en tiempo real
func (s *Stats) PrintProgress() {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := s.success + s.failures
	fmt.Printf("📡 Progreso: %d reqs (✅ %d | ❌ %d)\n", total, s.success, s.failures)
}

// Summary imprime el reporte final completo
func (s *Stats) Summary() {
	s.mu.Lock()
	defer s.mu.Unlock()

	total := s.success + s.failures
	duration := s.end.Sub(s.start).Seconds()
	rps := float64(total) / duration

	// ordenar latencias
	sort.Slice(s.latencies, func(i, j int) bool { return s.latencies[i] < s.latencies[j] })

	getPercentile := func(p float64) time.Duration {
		if len(s.latencies) == 0 {
			return 0
		}
		index := int(math.Ceil((p/100)*float64(len(s.latencies)))) - 1
		if index < 0 {
			index = 0
		}
		if index >= len(s.latencies) {
			index = len(s.latencies) - 1
		}
		return s.latencies[index]
	}

	fmt.Println("\n📊 Reporte final:")
	fmt.Printf("   Tiempo total: %.2fs\n", duration)
	fmt.Printf("   Requests: %d (✅ %d | ❌ %d)\n", total, s.success, s.failures)
	fmt.Printf("   RPS promedio: %.2f\n", rps)
	fmt.Printf("   Bytes enviados: %.2f KB | Bytes recibidos: %.2f KB\n",
		float64(s.bytesOut)/1024, float64(s.bytesIn)/1024)

	if len(s.latencies) > 0 {
		fmt.Printf("   Latencia promedio: %v\n", average(s.latencies))
		fmt.Printf(
			"   P50: %v | P90: %v | P95: %v | P99: %v | max: %v | min: %v\n",
			getPercentile(50),
			getPercentile(90),
			getPercentile(95),
			getPercentile(99),
			s.latencies[len(s.latencies)-1],
			s.latencies[0],
		)
	}

	if len(s.statusMap) > 0 {
		fmt.Println("   Códigos HTTP:")
		for code, count := range s.statusMap {
			fmt.Printf("     %d -> %d veces\n", code, count)
		}
	}
}

// SaveCSV guarda todas las requests en un archivo CSV
func (s *Stats) SaveCSV(filename string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Cabecera
	writer.Write([]string{"Timestamp", "Latency_ms", "Success", "StatusCode", "BytesIn", "BytesOut"})

	// Datos
	for _, r := range s.records {
		writer.Write([]string{
			r.Timestamp.Format(time.RFC3339),
			strconv.FormatFloat(r.Latency.Seconds()*1000, 'f', 2, 64), // ms
			strconv.FormatBool(r.Success),
			strconv.Itoa(r.Status),
			strconv.FormatInt(r.BytesIn, 10),
			strconv.FormatInt(r.BytesOut, 10),
		})
	}

	return nil
}

// average calcula la latencia promedio
func average(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	var sum time.Duration
	for _, d := range durations {
		sum += d
	}
	return sum / time.Duration(len(durations))
}

// ToSummary genera un resumen de métricas desde Stats
func (s *Stats) ToSummary() MetricsSummary {
	s.mu.Lock()
	defer s.mu.Unlock()

	total := s.success + s.failures
	duration := s.end.Sub(s.start).Seconds()
	rps := float64(total) / duration

	percentile := func(p float64) int64 {
		if len(s.latencies) == 0 {
			return 0
		}
		index := int(math.Ceil((p/100)*float64(len(s.latencies)))) - 1
		if index < 0 {
			index = 0
		}
		if index >= len(s.latencies) {
			index = len(s.latencies) - 1
		}
		return int64(s.latencies[index].Milliseconds())
	}

	return MetricsSummary{
		TotalRequests: total,
		Success:       s.success,
		Failures:      s.failures,
		RPS:           rps,
		P50:           percentile(50),
		P90:           percentile(90),
		P95:           percentile(95),
		P99:           percentile(99),
	}
}