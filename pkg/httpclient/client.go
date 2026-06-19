package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"math"
	"math/rand"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Client is a small wrapper around http.Client with retry/backoff and JSON helpers.
type Client struct {
	client      *http.Client
	maxRetries  int
	minBackoff  time.Duration
	maxBackoff  time.Duration
	maxBodySize int64
}

type Config struct {
	Timeout     time.Duration
	MaxRetries  int
	MinBackoff  time.Duration
	MaxBackoff  time.Duration
	MaxBodySize int64
}

func New(cfg Config) *Client {
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	if cfg.MinBackoff == 0 {
		cfg.MinBackoff = 100 * time.Millisecond
	}
	if cfg.MaxBackoff == 0 {
		cfg.MaxBackoff = 2 * time.Second
	}
	if cfg.MaxBodySize == 0 {
		cfg.MaxBodySize = 10 * 1024 * 1024 // 10MB
	}

	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConnsPerHost:   100,
	}

	return &Client{
		client:      &http.Client{Transport: transport, Timeout: cfg.Timeout},
		maxRetries:  cfg.MaxRetries,
		minBackoff:  cfg.MinBackoff,
		maxBackoff:  cfg.MaxBackoff,
		maxBodySize: cfg.MaxBodySize,
	}
}

// Do sends an HTTP request with retries on transient errors.
func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		// attach context
		r := req.WithContext(ctx)
		resp, err := c.client.Do(r)
		if err == nil {
			// Retry on 5xx and 429 (with respect to Retry-After)
			if resp.StatusCode >= 500 || resp.StatusCode == 429 {
				// read and close body to allow reuse
				io.CopyN(ioutil.Discard, resp.Body, c.maxBodySize)
				resp.Body.Close()
				wait := c.backoffDuration(attempt)
				if ra := resp.Header.Get("Retry-After"); ra != "" {
					if s, err := strconv.Atoi(ra); err == nil {
						wait = time.Duration(s) * time.Second
					}
				}
				lastErr = fmt.Errorf("http status %d", resp.StatusCode)
				time.Sleep(wait)
				continue
			}
			return resp, nil
		}

		// network error, retry
		lastErr = err
		time.Sleep(c.backoffDuration(attempt))
	}
	if lastErr == nil {
		lastErr = errors.New("unknown error")
	}
	return nil, lastErr
}

func (c *Client) backoffDuration(attempt int) time.Duration {
	if attempt <= 0 {
		return c.minBackoff
	}
	// exponential backoff with jitter
	max := float64(c.maxBackoff)
	min := float64(c.minBackoff)
	exp := min * math.Pow(2, float64(attempt))
	if exp > max {
		exp = max
	}
	// jitter
	jitter := rand.Float64() * exp
	d := time.Duration(math.Min(max, exp+jitter))
	return d
}

// DoJSON sends a JSON request and decodes JSON response into out (if non-nil).
func (c *Client) DoJSON(ctx context.Context, method, url string, headers map[string]string, body any, out any) (*http.Response, error) {
	var buf io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		buf = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}

	// limit body size
	rl := io.LimitReader(resp.Body, c.maxBodySize)
	defer resp.Body.Close()
	data, err := ioutil.ReadAll(rl)
	if err != nil {
		return resp, err
	}

	if out != nil {
		if len(strings.TrimSpace(string(data))) == 0 {
			return resp, nil
		}
		if err := json.Unmarshal(data, out); err != nil {
			return resp, fmt.Errorf("failed to parse json response: %w; body:%s", err, string(data))
		}
	}
	return resp, nil
}
