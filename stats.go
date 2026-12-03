package fortniteapicom

import (
	"context"
	"errors"
	"net/url"
	"time"
)

type BRStatsAccountType string

const (
	BRStatsAccountTypeEpic BRStatsAccountType = "epic" // default
	BRStatsAccountTypePSN  BRStatsAccountType = "psn"
	BRStatsAccountTypeXBL  BRStatsAccountType = "xbl"
)

type BRStatsTimeWindow string

const (
	BRStatsTimeWindowLifetime BRStatsTimeWindow = "lifetime" // default
	BRStatsTimeWindowSeason   BRStatsTimeWindow = "season"
)

type BRStatsImagePlatform string

const (
	BRStatsImagePlatformNone          BRStatsImagePlatform = "none" // default
	BRStatsImagePlatformAll           BRStatsImagePlatform = "all"
	BRStatsImagePlatformKeyboardMouse BRStatsImagePlatform = "keyboardMouse"
	BRStatsImagePlatformGamepad       BRStatsImagePlatform = "gamepad"
	BRStatsImagePlatformTouch         BRStatsImagePlatform = "touch"
)

type BRStatsAccount struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type BRStatsBattlePass struct {
	Level    int32 `json:"level"`
	Progress int32 `json:"progress"`
}

type BRStatsBaseStats struct {
	Score           int64     `json:"score"`
	ScorePerMin     float64   `json:"scorePerMin"`
	ScorePerMatch   float64   `json:"scorePerMatch"`
	Wins            int64     `json:"wins"`
	Kills           int64     `json:"kills"`
	KillsPerMin     float64   `json:"killsPerMin"`
	KillsPerMatch   float64   `json:"killsPerMatch"`
	Deaths          int64     `json:"deaths"`
	KD              float64   `json:"kd"`
	Matches         int64     `json:"matches"`
	WinRate         float64   `json:"winRate"`
	MinutesPlayed   int64     `json:"minutesPlayed"`
	PlayersOutlived int64     `json:"playersOutlived"`
	LastModified    time.Time `json:"lastModified"`
}

type BRStatsOverallStats struct {
	BRStatsBaseStats
	Top3  int64 `json:"top3"`
	Top5  int64 `json:"top5"`
	Top6  int64 `json:"top6"`
	Top10 int64 `json:"top10"`
	Top12 int64 `json:"top12"`
	Top25 int64 `json:"top25"`
}

type BRStatsSoloStats struct {
	BRStatsBaseStats
	Top10 int64 `json:"top10"`
	Top25 int64 `json:"top25"`
}

type BRStatsDuoStats struct {
	BRStatsBaseStats
	Top5  int64 `json:"top5"`
	Top12 int64 `json:"top12"`
}

type BRStatsTeamStats struct {
	BRStatsBaseStats
	Top3 int64 `json:"top3"`
	Top6 int64 `json:"top6"`
}

type BRStatsInputStats struct {
	Overall *BRStatsOverallStats `json:"overall"`
	Solo    *BRStatsSoloStats    `json:"solo"`
	Duo     *BRStatsDuoStats     `json:"duo"`
	Trio    *BRStatsTeamStats    `json:"trio"`
	Squad   *BRStatsTeamStats    `json:"squad"`
	LTM     *BRStatsBaseStats    `json:"ltm"`
}

type BRStatsStats struct {
	All           BRStatsInputStats `json:"all"`
	KeyboardMouse BRStatsInputStats `json:"keyboardMouse"`
	Gamepad       BRStatsInputStats `json:"gamepad"`
	Touch         BRStatsInputStats `json:"touch"`
}

type BRStats struct {
	Account    BRStatsAccount    `json:"account"`
	BattlePass BRStatsBattlePass `json:"battlePass"`
	Image      string            `json:"image"`
	Stats      BRStatsStats      `json:"stats"`
}

// GetBRStats returns stats of the requested player account.
// small divergence from api by making accountType required, but i was too annoyed dealing with the types for that being an option
func (c *Client) GetBRStats(ctx context.Context, accountName string, accountType BRStatsAccountType, opts ...BRStatsOption) (BRStats, error) {
	if c.config.apiKey == "" {
		return BRStats{}, errors.New("api key required for stats. configure client using WithAPIKey")
	}

	if accountName == "" {
		return BRStats{}, errors.New("accountName is required")
	}

	cfg := brStatsConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	query.Set("name", accountName)
	query.Set("accountType", string(accountType))

	if cfg.timeWindow != "" {
		query.Set("timeWindow", string(cfg.timeWindow))
	}
	if cfg.imagePlatform != "" {
		query.Set("image", string(cfg.imagePlatform))
	}

	var data BRStats
	if err := c.get(ctx, "/v2/stats/br/v2", query, &data); err != nil {
		return BRStats{}, err
	}

	return data, nil
}

// GetBRStatsByAccountID returns stats of the requested player account/
func (c *Client) GetBRStatsByAccountID(ctx context.Context, accountID string, opts ...BRStatsOption) (BRStats, error) {
	if c.config.apiKey == "" {
		return BRStats{}, errors.New("api key required for stats. configure client using WithAPIKey")
	}

	if accountID == "" {
		return BRStats{}, errors.New("accountID is required")
	}

	cfg := brStatsConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}

	query := make(url.Values)
	if cfg.timeWindow != "" {
		query.Set("timeWindow", string(cfg.timeWindow))
	}
	if cfg.imagePlatform != "" {
		query.Set("image", string(cfg.imagePlatform))
	}

	var data BRStats
	if err := c.get(ctx, "/v2/stats/br/v2/"+url.PathEscape(accountID), query, &data); err != nil {
		return BRStats{}, err
	}

	return data, nil
}
