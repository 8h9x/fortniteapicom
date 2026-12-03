package fortniteapicom

import (
	"context"
	"net/url"
)

type BRMapImages struct {
	Blank string `json:"blank"`
	POIS  string `json:"pois"`
}

type BRMapPOILocation struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

type BRMapPOI struct {
	ID       string           `json:"id"`
	Name     string           `json:"name"`
	Location BRMapPOILocation `json:"location"`
}

type BRMap struct {
	Images BRMapImages `json:"images"`
	POIS   []BRMapPOI  `json:"pois"`
}

// GetBRMap returns data & images of the BR map & POIs.
func (c *Client) GetBRMap(ctx context.Context, opts ...LanguageOption) (BRMap, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data BRMap
	if err := c.get(ctx, "/v1/map", query, &data); err != nil {
		return BRMap{}, err
	}

	return data, nil
}
