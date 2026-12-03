package fortniteapicom

import (
	"net/http"
)

type ClientOption func(config *clientConfig)

// WithHTTPClient sets an http.Client to use instead of http.DefaultClient.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(cfg *clientConfig) {
		if httpClient != nil {
			cfg.httpClient = httpClient
		}
	}
}

// WithAPIKey sets the Authorization header for requests that require an api key.
func WithAPIKey(apiKey string) ClientOption {
	return func(cfg *clientConfig) {
		cfg.apiKey = apiKey
	}
}

// WithDefaultLanguage sets the default language for localized endpoints.
func WithDefaultLanguage(lang string) ClientOption {
	return func(cfg *clientConfig) {
		cfg.defaultLanguage = lang
	}
}
