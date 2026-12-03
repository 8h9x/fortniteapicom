package fortniteapicom

import (
	"context"
	"image/color"
	"net/url"

	"github.com/8h9x/elara/internal/fortniteapicom/colors"
)

type BannerImages struct {
	SmallIcon string `json:"smallIcon"`
	Icon      string `json:"icon"`
}

type Banner struct {
	ID              string                 `json:"id"`
	DevName         string                 `json:"devName"`
	Name            string                 `json:"name"`
	Description     string                 `json:"description"`
	Category        string                 `json:"category"`
	FullUsageRights bool                   `json:"fullUsageRights"`
	Rarity          CosmeticRarity         `json:"rarity"`
	Series          CosmeticSeries         `json:"series"`
	Set             BRCosmeticSet          `json:"set"`
	Introduction    BRCosmeticIntroduction `json:"introduction"`
	Images          BannerImages           `json:"images"`
	GameplayTags    []string               `json:"gameplayTags"`
	Path            string                 `json:"path"`
}

// GetBanners returns a list of all banners.
func (c *Client) GetBanners(ctx context.Context, opts ...LanguageOption) ([]Banner, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data []Banner
	if err := c.get(ctx, "/v1/banners", query, &data); err != nil {
		return []Banner{}, err
	}

	return data, nil
}

type BannerColor struct {
	ID               string `json:"id"`
	Color            string `json:"color"`
	Category         string `json:"category"`
	SubCategoryGroup int    `json:"subCategoryGroup"`
}

func (b BannerColor) NRGBA() color.NRGBA {
	return colors.BannerColors[b.Color]
}

func (b BannerColor) RGBA() (r, g, bl, a uint32) {
	return b.NRGBA().RGBA()
}

// GetBannerColors returns a list of all banner colors.
func (c *Client) GetBannerColors(ctx context.Context) ([]BannerColor, error) {
	var data []BannerColor
	if err := c.get(ctx, "/v1/banners/colors", nil, &data); err != nil {
		return []BannerColor{}, err
	}

	return data, nil
}
