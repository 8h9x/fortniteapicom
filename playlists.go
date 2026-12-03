package fortniteapicom

import (
	"context"
	"errors"
	"net/url"
	"time"
)

type PlaylistImages struct {
	Showcase    string `json:"showcase"`
	MissionIcon string `json:"missionIcon"`
}

type Playlist struct {
	ID                       string         `json:"id"`
	Name                     string         `json:"name"`
	SubName                  string         `json:"subName"`
	Description              string         `json:"description"`
	GameType                 string         `json:"gameType"`
	RatingType               string         `json:"ratingType"`
	MinPlayers               int            `json:"minPlayers"`
	MaxPlayers               int            `json:"maxPlayers"`
	MaxTeams                 int            `json:"maxTeams"`
	MaxTeamSize              int            `json:"maxTeamSize"`
	MaxSquads                int            `json:"maxSquads"`
	MaxSquadSize             int            `json:"maxSquadSize"`
	IsDefault                bool           `json:"isDefault"`
	IsTournament             bool           `json:"isTournament"`
	IsLimitedTimeMode        bool           `json:"isLimitedTimeMode"`
	IsLargeTeamGame          bool           `json:"isLargeTeamGame"`
	AccumulateToProfileStats bool           `json:"accumulateToProfileStats"`
	Images                   PlaylistImages `json:"images"`
	GameplayTags             []string       `json:"gameplayTags"`
	Path                     string         `json:"path"`
	Added                    time.Time      `json:"added"`
}

// GetPlaylists returns a list of all playlists.
func (c *Client) GetPlaylists(ctx context.Context, opts ...LanguageOption) ([]Playlist, error) {
	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data []Playlist
	if err := c.get(ctx, "/v1/playlists", query, &data); err != nil {
		return []Playlist{}, err
	}

	return data, nil
}

// GetNewsCombined returns data of the current battle royale, save the world, and creative news.
func (c *Client) GetPlaylistByID(ctx context.Context, playlistID string, opts ...LanguageOption) (Playlist, error) {
	if playlistID == "" {
		return Playlist{}, errors.New("playlistID is required")
	}

	cfg := languageOptions{
		language: c.config.defaultLanguage,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("language", cfg.language)

	var data Playlist
	if err := c.get(ctx, "/v1/playlists/"+url.PathEscape(playlistID), query, &data); err != nil {
		return Playlist{}, err
	}

	return data, nil
}
