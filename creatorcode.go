package fortniteapicom

import (
	"context"
	"errors"
	"net/url"
)

type CreatorCodeAccount struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CreatorCode struct {
	Code     string             `json:"code"`
	Account  CreatorCodeAccount `json:"account"`
	Status   string             `json:"status"`
	Verified bool               `json:"verified"`
}

// GetCreatorCode returns data about a creator code by its name.
func (c *Client) GetCreatorCode(ctx context.Context, name string) (CreatorCode, error) {
	if name == "" {
		return CreatorCode{}, errors.New("name is required")
	}

	query := url.Values{
		"name": []string{name},
	}

	var data CreatorCode
	if err := c.get(ctx, "/v2/creatorcode", query, &data); err != nil {
		return CreatorCode{}, err
	}

	return data, nil
}
