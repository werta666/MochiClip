package publisher

import "context"

type SetupStatus struct {
	Ready       bool   `json:"ready"`
	Backend     string `json:"backend"` // native_rod
	BrowserPath string `json:"browserPath"`
	Message     string `json:"message"`
}

type PublishRequest struct {
	AccountID        string
	Platform         string // one of SupportedPlatforms() IDs
	Mode             string // video | images
	CookiePath       string
	VideoPath        string
	ImagePaths       []string
	CoverPath        string
	Title            string
	Body             string
	Tags             []string
	ScheduledAt      string
	ScreenshotPath   string
	ProxyURL         string
	AutoClickPublish bool
}

// Publisher abstracts native browser publishing across all supported platforms.
type Publisher interface {
	Name() string
	CheckSetup(ctx context.Context) SetupStatus
	Login(ctx context.Context, accountID, platform, cookiePath string, onLog func(string)) error
	CheckAuth(ctx context.Context, accountID, platform, cookiePath string) (bool, string, error)
	Publish(ctx context.Context, req PublishRequest, onLog func(string)) error
}
