package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"scanner/loadtest"
)

func main() {
	url := flag.String("url", "", "URL del endpoint GraphQL")
	query := flag.String("query", "", "Query GraphQL a ejecutar")
	vars := flag.String("vars", "{}", "Variables JSON del query")
	token := flag.String("token", "", "Token de autenticación (opcional)")
	connections := flag.Int("connections", 10, "Número de conexiones concurrentes")
	duration := flag.Int("duration", 10, "Duración de la prueba en segundos")

	flag.Parse()

	if *url == "" || *query == "" {
		fmt.Println("❌ Debes proporcionar --url y --query")
		flag.Usage()
		os.Exit(1)
	}

	var variables map[string]interface{}
	if err := json.Unmarshal([]byte(*vars), &variables); err != nil {
		fmt.Println("❌ Error al parsear variables JSON:", err)
		os.Exit(1)
	}

	loadtest.RunLoadTest(*url, *query, variables, *connections, *duration, *token)
}
