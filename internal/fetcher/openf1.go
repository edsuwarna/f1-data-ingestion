package fetcher

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
	delay      time.Duration
	poolSize   int
}

func New(baseURL string, delay time.Duration, poolSize int) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		delay:    delay,
		poolSize: poolSize,
	}
}

func (c *Client) Fetch(endpoint string, params map[string]string, dest interface{}) error {
	// Rate limiting: jittered delay
	if c.delay > 0 {
		jitter := time.Duration(rand.Int63n(int64(c.delay)))
		time.Sleep(c.delay + jitter)
	}

	req, err := http.NewRequest("GET", c.baseURL+endpoint, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	q := req.URL.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	req.URL.RawQuery = q.Encode()

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter := 5 * time.Second
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if d, err := time.ParseDuration(ra + "s"); err == nil {
				retryAfter = d
			}
		}
		time.Sleep(retryAfter)
		return c.Fetch(endpoint, params, dest) // retry
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}

	if err := json.Unmarshal(body, dest); err != nil {
		return fmt.Errorf("json decode: %w", err)
	}

	return nil
}

// FetchAllYears fetches meetings/sessions across multiple years.
// Kept for future use if we want to backfill historical data.
func (c *Client) FetchAllYears(endpoint string, years []int, dest interface{}) error {
	for _, year := range years {
		err := c.Fetch(endpoint, map[string]string{"year": fmt.Sprintf("%d", year)}, dest)
		if err != nil {
			return err
		}
	}
	return nil
}
