package featureflag

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

type Config struct {
	AdminURL       string        `mapstructure:"admin_url"`
	FlagKey        string        `mapstructure:"flag_key"`
	PollInterval   time.Duration `mapstructure:"poll_interval"`
	DefaultEnabled bool          `mapstructure:"default_enabled"`
	Timeout        time.Duration `mapstructure:"timeout"`
}

func (c Config) withDefaults() Config {
	if c.PollInterval == 0 {
		c.PollInterval = 30 * time.Second
	}
	if c.Timeout == 0 {
		c.Timeout = 5 * time.Second
	}
	return c
}

type Client struct {
	cfg        Config
	httpClient *http.Client
	logger     *zap.Logger

	mu          sync.RWMutex
	lastKnown   bool
	initialized bool
}

func NewClient(cfg Config, logger *zap.Logger) *Client {
	cfg = cfg.withDefaults()
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
		logger:     logger.Named("featureflag"),
		lastKnown:  cfg.DefaultEnabled,
	}
}

type flagResponse struct {
	Data struct {
		Key     string `json:"key"`
		Enabled bool   `json:"enabled"`
	} `json:"data"`
}

func (c *Client) IsEnabled(ctx context.Context) bool {
	url := fmt.Sprintf("%s/internal/v1/admin/flags/%s", c.cfg.AdminURL, c.cfg.FlagKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		c.logger.Warn("failed to create flag request", zap.Error(err))
		return c.fallback()
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Warn("failed to query flag", zap.String("flag", c.cfg.FlagKey), zap.Error(err))
		return c.fallback()
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.logger.Warn("flag query returned non-200", zap.String("flag", c.cfg.FlagKey), zap.Int("status", resp.StatusCode))
		return c.fallback()
	}

	var result flagResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		c.logger.Warn("failed to decode flag response", zap.Error(err))
		return c.fallback()
	}

	c.mu.Lock()
	c.lastKnown = result.Data.Enabled
	c.initialized = true
	c.mu.Unlock()

	return result.Data.Enabled
}

func (c *Client) fallback() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.initialized {
		return c.lastKnown
	}
	return c.cfg.DefaultEnabled
}
