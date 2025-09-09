package httpclient

import (
	"bytes"
	"net/http"
)

// SendHTTPRequest envía una solicitud HTTP genérica
func SendHTTPRequest(method, url string, headers map[string]string, body []byte) (*http.Response, error) {
	client := &http.Client{}

	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	// agregar headers
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return client.Do(req)
}
