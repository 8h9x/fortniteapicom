package fortniteapicom

import (
	"context"
	"errors"
	"net/url"
	"time"
)

type CosmeticCollection struct {
	BR          []BRCosmetic         `json:"br"`
	Tracks      []TrackCosmetic      `json:"tracks"`
	Instruments []InstrumentCosmetic `json:"instruments"`
	Cars        []CarCosmetic        `json:"cars"`
	Lego        []LegoCosmetic       `json:"lego"`
	LegoKits    []LegoKitCosmetic    `json:"legoKits"`
	Beans       []BeanCosmetic       `json:"beans"`
}

type AllCosmeticsResponse = CosmeticCollection

// GetAllCosmetics returns data of all cosmetics.
func (c *Client) GetAllCosmetics(ctx context.Context, opts ...LanguageOption) (AllCosmeticsResponse, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data AllCosmeticsResponse
	if err := c.get(ctx, "/v2/cosmetics", query, &data); err != nil {
		return AllCosmeticsResponse{}, err
	}

	return data, nil
}

type NewCosmeticsResponseHashes struct {
	All         string `json:"all"`
	BR          string `json:"br"`
	Tracks      string `json:"tracks"`
	Instruments string `json:"instruments"`
	Cars        string `json:"cars"`
	Lego        string `json:"lego"`
	LegoKits    string `json:"legoKits"`
	Beans       string `json:"beans"`
}

type NewCosmeticsResponseLastAdditions struct {
	All         time.Time `json:"all"`
	BR          time.Time `json:"br"`
	Tracks      time.Time `json:"tracks"`
	Instruments time.Time `json:"instruments"`
	Cars        time.Time `json:"cars"`
	Lego        time.Time `json:"lego"`
	LegoKits    time.Time `json:"legoKits"`
	Beans       time.Time `json:"beans"`
}

type NewCosmeticsResponse struct {
	Date          time.Time                         `json:"date"`
	Build         string                            `json:"build"`
	PreviousBuild string                            `json:"previousBuild"`
	Hashes        NewCosmeticsResponseHashes        `json:"hashes"`
	LastAdditions NewCosmeticsResponseLastAdditions `json:"lastAdditions"`
	Items         CosmeticCollection                `json:"items"`
}

// GetNewCosmetics returns data of the latest added cosmetics.
func (c *Client) GetNewCosmetics(ctx context.Context, opts ...LanguageOption) (NewCosmeticsResponse, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data NewCosmeticsResponse
	if err := c.get(ctx, "/v2/cosmetics/new", query, &data); err != nil {
		return NewCosmeticsResponse{}, err
	}

	return data, nil
}

type BRCosmeticsListResponse []BRCosmetic

// GetBRCosmetics returns a list of all battle royale cosmetics.
func (c *Client) GetBRCosmeticsList(ctx context.Context, opts ...LanguageOption) (BRCosmeticsListResponse, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data BRCosmeticsListResponse
	if err := c.get(ctx, "/v2/cosmetics/br", query, &data); err != nil {
		return BRCosmeticsListResponse{}, err
	}

	return data, nil
}

type TrackCosmeticsListResponse []TrackCosmetic

// GetTrackCosmeticsList returns a list of all track cosmetics.
func (c *Client) GetTrackCosmeticsList(ctx context.Context) (TrackCosmeticsListResponse, error) {
	var data TrackCosmeticsListResponse
	if err := c.get(ctx, "/v2/cosmetics/tracks", nil, &data); err != nil {
		return TrackCosmeticsListResponse{}, err
	}

	return data, nil
}

type InstrumentCosmeticsListResponse []InstrumentCosmetic

// GetInstrumentCosmeticsList returns a list of all instrument cosmetics.
func (c *Client) GetInstrumentCosmeticsList(ctx context.Context, opts ...LanguageOption) (InstrumentCosmeticsListResponse, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data InstrumentCosmeticsListResponse
	if err := c.get(ctx, "/v2/cosmetics/instruments", query, &data); err != nil {
		return InstrumentCosmeticsListResponse{}, err
	}

	return data, nil
}

type CarCosmeticsListResponse []CarCosmetic

// GetCarCosmeticsList returns a list of all car cosmetics.
func (c *Client) GetCarCosmeticsList(ctx context.Context, opts ...LanguageOption) (CarCosmeticsListResponse, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data CarCosmeticsListResponse
	if err := c.get(ctx, "/v2/cosmetics/cars", query, &data); err != nil {
		return CarCosmeticsListResponse{}, err
	}

	return data, nil
}

type LegoCosmeticsListResponse []LegoCosmetic

// GetLegoCosmeticsList returns a list of all lego cosmetics.
func (c *Client) GetLegoCosmeticsList(ctx context.Context) (LegoCosmeticsListResponse, error) {
	var data LegoCosmeticsListResponse
	if err := c.get(ctx, "/v2/cosmetics/lego", nil, &data); err != nil {
		return LegoCosmeticsListResponse{}, err
	}

	return data, nil
}

type LegoKitCosmeticsListResponse []LegoKitCosmetic

// GetLegoKitCosmeticsList returns a list of all lego kit cosmetics.
func (c *Client) GetLegoKitCosmeticsList(ctx context.Context, opts ...LanguageOption) (LegoKitCosmeticsListResponse, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data LegoKitCosmeticsListResponse
	if err := c.get(ctx, "/v2/cosmetics/lego/kits", query, &data); err != nil {
		return LegoKitCosmeticsListResponse{}, err
	}

	return data, nil
}

type BeanCosmeticsListResponse []BeanCosmetic

// GetLegoKitCosmeticsList returns a list of all (fall guys) bean cosmetics.
func (c *Client) GetBeanCosmeticsList(ctx context.Context, opts ...LanguageOption) (BeanCosmeticsListResponse, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data BeanCosmeticsListResponse
	if err := c.get(ctx, "/v2/cosmetics/beans", query, &data); err != nil {
		return BeanCosmeticsListResponse{}, err
	}

	return data, nil
}

// GetBRCosmeticByID returns data of the requested battle royale cosmetic by id.
func (c *Client) GetBRCosmeticByID(ctx context.Context, id string, opts ...LanguageOption) (BRCosmetic, error) {
	if id == "" {
		return BRCosmetic{}, errors.New("id is required")
	}

	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data BRCosmetic
	if err := c.get(ctx, "/v2/cosmetics/br/"+url.PathEscape(id), query, &data); err != nil {
		return BRCosmetic{}, err
	}

	return data, nil
}

// SearchBRCosmetic returns data of the first battle royale cosmetic which matches the search options.
func (c *Client) SearchBRCosmetic(ctx context.Context, opts *CosmeticSearchOptions) (BRCosmetic, error) {
	if opts == nil {
		return BRCosmetic{}, errors.New("search options are required")
	}

	query, err := opts.Query()
	if err != nil {
		return BRCosmetic{}, err
	}

	if !query.Has("language") {
		query.Set("language", string(c.config.defaultLanguage))
	}

	var data BRCosmetic
	if err := c.get(ctx, "/v2/cosmetics/br/search", query, &data); err != nil {
		return BRCosmetic{}, err
	}

	return data, nil
}

// SearchBRCosmetics returns a list of all battle royale cosmetics which match the search options.
func (c *Client) SearchBRCosmetics(ctx context.Context, opts *CosmeticSearchOptions) ([]BRCosmetic, error) {
	if opts == nil {
		return []BRCosmetic{}, errors.New("search options are required")
	}

	query, err := opts.Query()
	if err != nil {
		return []BRCosmetic{}, err
	}

	if !query.Has("language") {
		query.Set("language", string(c.config.defaultLanguage))
	}

	var data []BRCosmetic
	if err := c.get(ctx, "/v2/cosmetics/br/search/all", query, &data); err != nil {
		return []BRCosmetic{}, err
	}

	return data, nil
}

// GetBRCosmeticByID returns a list of the requested battle royale cosmetic ids.
func (c *Client) GetBRCosmeticsByIDs(ctx context.Context, ids []string, opts ...LanguageOption) ([]BRCosmetic, error) {
	if len(ids) <= 0 {
		return []BRCosmetic{}, errors.New("len(ids) must be greater than 0")
	}

	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	for _, id := range ids {
		query.Add("id", id)
	}

	var data []BRCosmetic
	if err := c.get(ctx, "/v2/cosmetics/br/search/ids", query, &data); err != nil {
		return []BRCosmetic{}, err
	}

	return data, nil
}
