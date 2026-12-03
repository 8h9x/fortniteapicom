package fortniteapicom

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

const (
	apiScheme = "https"
	apiHost   = "fortnite-api.com"
	baseURL   = apiScheme + "://" + apiHost
)

type clientConfig struct {
	httpClient *http.Client

	apiKey          string
	defaultLanguage string
}

type Client struct {
	config clientConfig
}

func NewClient(opts ...ClientOption) *Client {
	cfg := clientConfig{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		defaultLanguage: "en",
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	return &Client{
		config: cfg,
	}
}

func (c *Client) get[T any](ctx context.Context, path string, query url.Values, out *T) error {
	u := baseURL + path

	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}

	if c.config.apiKey != "" {
		req.Header.Set("Authorization", c.config.apiKey)
	}

	resp, err := c.config.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return decodeResponse(req, resp, out)
}
