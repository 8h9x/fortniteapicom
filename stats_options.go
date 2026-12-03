package fortniteapicom

type brStatsConfig struct {
	timeWindow    string
	imagePlatform string
}

type BRStatsOption func(*brStatsConfig)

func WithTimeWindow(timeWindow BRStatsTimeWindow) BRStatsOption {
	return func(cfg *brStatsConfig) {
		cfg.timeWindow = string(timeWindow)
	}
}

func WithImagePlatform(imagePlatform BRStatsImagePlatform) BRStatsOption {
	return func(cfg *brStatsConfig) {
		cfg.imagePlatform = string(imagePlatform)
	}
}
