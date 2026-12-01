package httpclient

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

const defaultMaxBody = 16 << 20

// Client is a shared JSON HTTP helper for provider adapters.
type Client struct {
	Base    string
	Headers http.Header // Authorization etc.; never logged
	HTTP    *http.Client
	Name    string // "openai" | "ollama", used in error messages
	MaxBody int64
}

// NewHTTP builds a shared *http.Client with sensible dial/timeout defaults.
func NewHTTP(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		},
	}
}

// PostJSON sends in as JSON and decodes a 2xx response into out.
func (c *Client) PostJSON(ctx context.Context, path string, in, out any) error {
	body, err := c.post(ctx, path, in)
	if err != nil {
		return err
	}
	defer body.Close()

	raw, err := io.ReadAll(io.LimitReader(body, c.maxBody()))
	if err != nil {
		return providers.Unavailable(err)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return providers.Unavailable(fmt.Errorf("%s: decode response", c.name()))
	}
	return nil
}

// PostStream sends in as JSON and returns the open body after a 2xx status check.
// The caller must Close the body.
func (c *Client) PostStream(ctx context.Context, path string, in any) (io.ReadCloser, error) {
	return c.post(ctx, path, in)
}

func (c *Client) post(ctx context.Context, path string, in any) (io.ReadCloser, error) {
	if c == nil || c.HTTP == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "http client is required")
	}
	payload, err := json.Marshal(in)
	if err != nil {
		return nil, providers.InvalidRequest(err)
	}
	url := strings.TrimRight(c.Base, "/") + "/" + strings.TrimLeft(path, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, providers.InvalidRequest(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, vs := range c.Headers {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, mapTransport(err)
	}
	if err := providers.FromHTTPResponse(res); err != nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
		_ = res.Body.Close()
		return nil, err
	}
	return res.Body, nil
}

func (c *Client) maxBody() int64 {
	if c.MaxBody > 0 {
		return c.MaxBody
	}
	return defaultMaxBody
}

func (c *Client) name() string {
	if c.Name != "" {
		return c.Name
	}
	return "provider"
}

func mapTransport(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return providers.Canceled(err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return providers.Timeout(err)
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return providers.Timeout(err)
	}
	return providers.Unavailable(err)
}
