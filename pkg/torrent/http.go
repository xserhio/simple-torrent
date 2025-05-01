package torrent

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type HttpMethod string

func (c *Client) makeHttpReq(urlStr string, query map[string]string, method HttpMethod) ([]byte, error) {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("error parsing URL: %w", err)
	}

	parsedURL.RawQuery = ""
	queryParams := parsedURL.Query()

	for k, v := range query {
		queryParams.Add(k, v)
	}

	parsedURL.RawQuery = queryParams.Encode()

	var lastErr error
	client := &http.Client{}

	for attempt := 1; attempt <= httpMaxRetries; attempt++ {
		req, err := http.NewRequest(string(method), parsedURL.String(), nil)
		if err != nil {
			return nil, fmt.Errorf("error creating HTTP request: %w", err)
		}

		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("error sending HTTP request: %w", err)
			time.Sleep(time.Second * time.Duration(attempt))
			continue
		}

		body, err := io.ReadAll(resp.Body)

		resp.Body.Close()

		if err != nil {
			return nil, fmt.Errorf("error reading response body: %w", err)
		}

		if resp.StatusCode >= 500 && resp.StatusCode < 600 {
			lastErr = fmt.Errorf("server error: %s", resp.Status)
			time.Sleep(time.Second * time.Duration(attempt))
			continue
		}

		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("error response from server: %s", resp.Status)
		}

		return body, nil
	}

	return nil, fmt.Errorf("failed after %d attempts: %w", httpMaxRetries, lastErr)
}
