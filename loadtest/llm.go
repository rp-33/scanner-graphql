package loadtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

// DeepSeekMessage representa un mensaje en la conversación
type DeepSeekMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// DeepSeekRequest representa la solicitud al endpoint de DeepSeek
type DeepSeekRequest struct {
	Model    string           `json:"model"`
	Messages []DeepSeekMessage `json:"messages"`
	Stream   bool             `json:"stream"`
}

// DeepSeekResponse representa la respuesta
type DeepSeekResponse struct {
	Choices []struct {
		Message DeepSeekMessage `json:"message"`
	} `json:"choices"`
}

// SendMetricsToLLM envía las métricas al LLM DeepSeek y devuelve la explicación
func SendMetricsToLLM(apiKey string, summary interface{}) (string, error) {
	dataJSON, _ := json.Marshal(summary)
	userContent := fmt.Sprintf(
		"Analiza estas métricas de prueba de carga HTTP/GraphQL y explica en lenguaje sencillo los resultados:\n%s",
		string(dataJSON),
	)

	reqBody := DeepSeekRequest{
		Model: "deepseek-chat",
		Messages: []DeepSeekMessage{
			{Role: "system", Content: "You are a helpful assistant."},
			{Role: "user", Content: userContent},
		},
		Stream: false,
	}

	bodyBytes, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", "https://api.deepseek.com/chat/completions", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var dsResp DeepSeekResponse
	if err := json.Unmarshal(respBytes, &dsResp); err != nil {
		return "", err
	}

	if len(dsResp.Choices) > 0 {
		return dsResp.Choices[0].Message.Content, nil
	}
	return "", fmt.Errorf("respuesta vacía del LLM")
}
