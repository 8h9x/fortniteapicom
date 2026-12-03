package fortniteapicom

import (
	"context"
	"net/url"
	"time"
)

type AESKeyFormat string

const (
	AESKeyFormatHex    AESKeyFormat = "hex" // default
	AESKeyFormatBase64 AESKeyFormat = "base64"
)

type AESKeyCollectionDynamicKey struct {
	PakFilename string `json:"pakFilename"`
	PakGUID     string `json:"pakGuid"`
	Key         string `json:"key"`
}

type AESKeyCollection struct {
	Build       string                       `json:"build"`
	MainKey     string                       `json:"mainKey"`
	DynamicKeys []AESKeyCollectionDynamicKey `json:"dynamicKeys"`
	Updated     time.Time                    `json:"updated"`
}

// GetAESKeys returns the current aes main and dynamic keys.
func (c *Client) GetAESKeys(ctx context.Context, opts ...AESOption) (AESKeyCollection, error) {
	cfg := aesConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	if cfg.keyFormat != "" {
		query.Set("keyFormat", cfg.keyFormat)
	}

	var data AESKeyCollection
	if err := c.get(ctx, "/v2/aes", query, &data); err != nil {
		return AESKeyCollection{}, err
	}

	return data, nil
}
