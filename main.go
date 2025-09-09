package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"scanner/loadtest"
)

func main() {
	// Flags generales
	mode := flag.String("mode", "graphql", "Modo: graphql o http")
	url := flag.String("url", "", "URL del endpoint")
	token := flag.String("token", "", "Token de autenticación (opcional)")
	connections := flag.Int("connections", 10, "Número de conexiones concurrentes")
	duration := flag.Int("duration", 10, "Duración de la prueba en segundos")

	// Flags específicos GraphQL
	query := flag.String("query", "", "Query GraphQL a ejecutar")
	vars := flag.String("vars", "{}", "Variables JSON del query")

	// Flags específicos HTTP
	method := flag.String("method", "GET", "Método HTTP (solo si mode=http)")
	body := flag.String("body", "", "Cuerpo de la solicitud HTTP (solo si mode=http)")

	flag.Parse()

	if *url == "" {
		fmt.Println("❌ Debes proporcionar --url")
		flag.Usage()
		os.Exit(1)
	}

	if *mode == "graphql" && *query == "" {
		fmt.Println("❌ Debes proporcionar --query para modo graphql")
		flag.Usage()
		os.Exit(1)
	}

	var variables map[string]interface{}
	if *mode == "graphql" {
		if err := json.Unmarshal([]byte(*vars), &variables); err != nil {
			fmt.Println("❌ Error al parsear variables JSON:", err)
			os.Exit(1)
		}
	}

	// Headers para HTTP (puedes personalizar si quieres)
	headers := map[string]string{"Content-Type": "application/json"}

	if *mode == "graphql" {
		loadtest.RunTest("graphql", *url, "", *query, variables, nil, *connections, *duration, *token)
	} else {
		loadtest.RunTest("http", *url, *method, *body, nil, headers, *connections, *duration, *token)
	}
}
