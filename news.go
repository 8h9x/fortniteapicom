package fortniteapicom

import (
	"context"
	"net/url"
	"time"
)

type NewsMOTD struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	TabTitle        string `json:"tabTitle"`
	Body            string `json:"body"`
	Image           string `json:"image"`
	TileImage       string `json:"tileImage"`
	SortingPriority int    `json:"sortingPriority"`
	Hidden          bool   `json:"hidden"`
	WebsiteURL      string `json:"websiteUrl"`
	VideoString     string `json:"videoString"`
	VideoID         string `json:"videoId"`
}

type NewsMessage struct {
	Title   string `json:"title"`
	Body    string `json:"body"`
	Image   string `json:"image"`
	ADSpace string `json:"adspace"`
}

type News struct {
	Hash     string        `json:"hash"`
	Date     time.Time     `json:"date"`
	Image    string        `json:"image"`
	MOTDS    []NewsMOTD    `json:"motds"`
	Messages []NewsMessage `json:"messages"`
}

type CombinedNews struct {
	BR       News `json:"br"`
	STW      News `json:"stw"`
	Creative News `json:"creative"`
}

// GetCombinedNews returns data of the current battle royale, save the world, and creative news.
func (c *Client) GetCombinedNews(ctx context.Context, opts ...LanguageOption) (CombinedNews, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data CombinedNews
	if err := c.get(ctx, "/v2/news", query, &data); err != nil {
		return CombinedNews{}, err
	}

	return data, nil
}

// GetNewsCombined returns data of the current battle royale, save the world, and creative news.
func (c *Client) GetBRNews(ctx context.Context, opts ...LanguageOption) (News, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data News
	if err := c.get(ctx, "/v2/news/br", query, &data); err != nil {
		return News{}, err
	}

	return data, nil
}

// GetNewsCombined returns data of the current battle royale, save the world, and creative news.
func (c *Client) GetCreativeNews(ctx context.Context, opts ...LanguageOption) (News, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data News
	if err := c.get(ctx, "/v2/news/creative", query, &data); err != nil {
		return News{}, err
	}

	return data, nil
}

// GetNewsCombined returns data of the current battle royale, save the world, and creative news.
func (c *Client) GetSTWNews(ctx context.Context, opts ...LanguageOption) (News, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data News
	if err := c.get(ctx, "/v2/news/stw", query, &data); err != nil {
		return News{}, err
	}

	return data, nil
}
