package fortniteapicom

import (
	"context"
	"net/url"
	"time"
)

type ShopEntryBundle struct {
	Name  string `json:"name"`
	Info  string `json:"info"`
	Image string `json:"image"`
}

type ShopEntryBanner struct {
	Value        string `json:"value"`
	Intensity    string `json:"intensity"`
	BackendValue string `json:"backendValue"`
}

type ShopEntryOfferTag struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type ShopEntryLayoutMetadata struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ShopEntryLayout struct {
	ID                   string                    `json:"id"`
	Name                 string                    `json:"name"`
	Category             string                    `json:"category"`
	Index                int32                     `json:"index"`
	Rank                 int32                     `json:"rank"`
	ShowIneligibleOffers string                    `json:"showIneligibleOffers"`
	Background           string                    `json:"background"`
	UseWidePreview       bool                      `json:"useWidePreview"`
	DisplayType          string                    `json:"displayType"`
	TextureMetadata      []ShopEntryLayoutMetadata `json:"textureMetadata,omitempty"`
	StringMetadata       []ShopEntryLayoutMetadata `json:"stringMetadata,omitempty"`
	TextMetadata         []ShopEntryLayoutMetadata `json:"textMetadata,omitempty"`
}

type ShopEntryColors struct {
	Color1              string `json:"color1,omitempty"`
	Color2              string `json:"color2,omitempty"`
	Color3              string `json:"color3,omitempty"`
	TextBackgroundColor string `json:"textBackgroundColor,omitempty"`
}

type ShopEntryNewDisplayAssetMaterialInstance struct {
	ID          string             `json:"id"`
	PrimaryMode string             `json:"primaryMode"`
	ProductTag  string             `json:"productTag"`
	Images      map[string]string  `json:"Images"`
	Colors      map[string]string  `json:"Colors"`
	Scalings    map[string]float32 `json:"Scalings"`
	Flags       map[string]bool    `json:"Flags"`
}

type ShopEntryNewDisplayAssetRenderImage struct {
	ProductTag string `json:"productTag"`
	FileName   string `json:"fileName"`
	Image      string `json:"image"`
}

type ShopEntryNewDisplayAsset struct {
	ID                string                                     `json:"id"`
	CosmeticID        string                                     `json:"cosmeticId,omitempty"`
	MaterialInstances []ShopEntryNewDisplayAssetMaterialInstance `json:"materialInstances"`
	RenderImages      []ShopEntryNewDisplayAssetRenderImage      `json:"renderImages"`
}

type ShopEntry struct {
	RegularPrice           int32                     `json:"regularPrice"`
	FinalPrice             int32                     `json:"finalPrice"`
	DevName                string                    `json:"devName"`
	OfferID                string                    `json:"offerId"`
	InDate                 time.Time                 `json:"inDate"`
	OutDate                time.Time                 `json:"outDate"`
	Bundle                 *ShopEntryBundle          `json:"bundle"`
	Banner                 *ShopEntryBanner          `json:"banner"`
	OfferTag               *ShopEntryOfferTag        `json:"offerTag"`
	Giftable               bool                      `json:"giftable"`
	Refundable             bool                      `json:"refundable"`
	SortPriority           int32                     `json:"sortPriority"`
	LayoutID               string                    `json:"layoutId"`
	Layout                 *ShopEntryLayout          `json:"layout"`
	Colors                 *ShopEntryColors          `json:"colors"`
	TileBackgroundMaterial string                    `json:"tileBackgroundMaterial"`
	TileSize               string                    `json:"tileSize"`
	DisplayAssetPath       string                    `json:"displayAssetPath"`
	NewDisplayAssetPath    string                    `json:"newDisplayAssetPath"`
	NewDisplayAsset        *ShopEntryNewDisplayAsset `json:"newDisplayAsset"`
	BRItems                []BRCosmetic              `json:"brItems"`
	Tracks                 []TrackCosmetic           `json:"tracks"`
	Instruments            []InstrumentCosmetic      `json:"instruments"`
	Cars                   []CarCosmetic             `json:"cars"`
	LegoKits               []LegoKitCosmetic         `json:"legoKits"`
}

type Shop struct {
	Hash      string      `json:"hash"`
	Date      time.Time   `json:"date"`
	VbuckIcon string      `json:"vbuckIcon"`
	Entries   []ShopEntry `json:"entries"`
}

// GetShop returns data of the current shop.
func (c *Client) GetShop(ctx context.Context, opts ...LanguageOption) (Shop, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data Shop
	if err := c.get(ctx, "/v2/shop", query, &data); err != nil {
		return Shop{}, err
	}

	return data, nil
}
