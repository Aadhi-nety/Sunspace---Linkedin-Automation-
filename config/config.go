package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Auth      AuthConfig      `yaml:"auth"`
	Search    SearchConfig    `yaml:"search"`
	Messaging MessagingConfig `yaml:"messaging"`
	Behavior  BehaviorConfig  `yaml:"behavior"`
	Stealth   StealthConfig   `yaml:"stealth"`
	Storage   StorageConfig   `yaml:"storage"`
}

type AuthConfig struct {
	Email        string        `yaml:"email"`
	Password     string        `yaml:"password"`
	SessionPath  string        `yaml:"session_path"`
	TwoFATimeout time.Duration `yaml:"twofa_timeout"`
}

type SearchConfig struct {
	Keywords   []string `yaml:"keywords"`
	Locations  []string `yaml:"locations"`
	Companies  []string `yaml:"companies"`
	JobTitles  []string `yaml:"job_titles"`
	MaxResults int      `yaml:"max_results"`
	MaxPages   int      `yaml:"max_pages"`
}

type MessagingConfig struct {
	DailyLimit         int               `yaml:"daily_limit"`
	ConnectionTemplate string            `yaml:"connection_template"`
	FollowUpTemplate   string            `yaml:"followup_template"`
	Templates          map[string]string `yaml:"templates"`
	MinDelay           time.Duration     `yaml:"min_delay"`
	MaxDelay           time.Duration     `yaml:"max_delay"`
}

type BehaviorConfig struct {
	OperatingHours   []TimeRange   `yaml:"operating_hours"`
	ThinkTimeMin     time.Duration `yaml:"think_time_min"`
	ThinkTimeMax     time.Duration `yaml:"think_time_max"`
	ActionDelayMin   time.Duration `yaml:"action_delay_min"`
	ActionDelayMax   time.Duration `yaml:"action_delay_max"`
	BreakDurationMin time.Duration `yaml:"break_duration_min"`
	BreakDurationMax time.Duration `yaml:"break_duration_max"`
	ScrollSpeedMin   int           `yaml:"scroll_speed_min"`
	ScrollSpeedMax   int           `yaml:"scroll_speed_max"`
}

type TimeRange struct {
	Start string `yaml:"start"`
	End   string `yaml:"end"`
}

type StealthConfig struct {
	BrowserWSEndpoint string     `yaml:"browser_ws_endpoint"`
	UserAgents        []string   `yaml:"user_agents"`
	Viewports         []Viewport `yaml:"viewports"`
	EnableMouseMove   bool       `yaml:"enable_mouse_move"`
	EnableTyping      bool       `yaml:"enable_typing"`
	EnableScrolling   bool       `yaml:"enable_scrolling"`
}

type Viewport struct {
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

type StorageConfig struct {
	Path string `yaml:"path"`
}

func Load() (*Config, error) {
	// Try to load from YAML first
	configFile := "config/config.yaml"
	if _, err := os.Stat(configFile); err == nil {
		data, err := os.ReadFile(configFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}

		var cfg Config
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}

		// Override with environment variables
		cfg.overrideFromEnv()

		// Set defaults
		cfg.setDefaults()

		return &cfg, nil
	}

	// Load from environment variables only
	cfg := &Config{}
	cfg.overrideFromEnv()
	cfg.setDefaults()

	return cfg, nil
}

func (c *Config) overrideFromEnv() {
	// Auth
	if email := os.Getenv("LINKEDIN_EMAIL"); email != "" {
		c.Auth.Email = email
	}
	if password := os.Getenv("LINKEDIN_PASSWORD"); password != "" {
		c.Auth.Password = password
	}
	if sessionPath := os.Getenv("SESSION_PATH"); sessionPath != "" {
		c.Auth.SessionPath = sessionPath
	}

	// Messaging
	if limit := os.Getenv("DAILY_LIMIT"); limit != "" {
		fmt.Sscanf(limit, "%d", &c.Messaging.DailyLimit)
	}
	if minDelay := os.Getenv("MIN_DELAY"); minDelay != "" {
		if d, err := time.ParseDuration(minDelay); err == nil {
			c.Messaging.MinDelay = d
		}
	}
	if maxDelay := os.Getenv("MAX_DELAY"); maxDelay != "" {
		if d, err := time.ParseDuration(maxDelay); err == nil {
			c.Messaging.MaxDelay = d
		}
	}

	// Behavior
	if thinkMin := os.Getenv("THINK_TIME_MIN"); thinkMin != "" {
		if d, err := time.ParseDuration(thinkMin); err == nil {
			c.Behavior.ThinkTimeMin = d
		}
	}
	if thinkMax := os.Getenv("THINK_TIME_MAX"); thinkMax != "" {
		if d, err := time.ParseDuration(thinkMax); err == nil {
			c.Behavior.ThinkTimeMax = d
		}
	}
	if actionMin := os.Getenv("ACTION_DELAY_MIN"); actionMin != "" {
		if d, err := time.ParseDuration(actionMin); err == nil {
			c.Behavior.ActionDelayMin = d
		}
	}
	if actionMax := os.Getenv("ACTION_DELAY_MAX"); actionMax != "" {
		if d, err := time.ParseDuration(actionMax); err == nil {
			c.Behavior.ActionDelayMax = d
		}
	}

	// Search
	if maxResults := os.Getenv("MAX_RESULTS"); maxResults != "" {
		fmt.Sscanf(maxResults, "%d", &c.Search.MaxResults)
	}
	if maxPages := os.Getenv("MAX_PAGES"); maxPages != "" {
		fmt.Sscanf(maxPages, "%d", &c.Search.MaxPages)
	}

	// Stealth
	if browserWS := os.Getenv("BROWSER_WS_ENDPOINT"); browserWS != "" {
		c.Stealth.BrowserWSEndpoint = browserWS
	}

	// Storage
	if storagePath := os.Getenv("STORAGE_PATH"); storagePath != "" {
		c.Storage.Path = storagePath
	}
}

func (c *Config) setDefaults() {
	// Auth defaults
	if c.Auth.SessionPath == "" {
		c.Auth.SessionPath = "session.json"
	}
	if c.Auth.TwoFATimeout == 0 {
		c.Auth.TwoFATimeout = 120 * time.Second
	}

	// Messaging defaults
	if c.Messaging.DailyLimit == 0 {
		c.Messaging.DailyLimit = 30
	}
	if c.Messaging.MinDelay == 0 {
		c.Messaging.MinDelay = 3 * time.Second
	}
	if c.Messaging.MaxDelay == 0 {
		c.Messaging.MaxDelay = 12 * time.Second
	}
	if c.Messaging.ConnectionTemplate == "" {
		c.Messaging.ConnectionTemplate = "Hi {name}, I came across your profile and was impressed by your experience in {industry}. I'd love to connect and learn more about your work at {company}."
	}
	if c.Messaging.FollowUpTemplate == "" {
		c.Messaging.FollowUpTemplate = "Hi {name}, thanks for connecting! I noticed you work on {topic}. Would love to hear about your experiences sometime."
	}

	// Behavior defaults
	if c.Behavior.ThinkTimeMin == 0 {
		c.Behavior.ThinkTimeMin = 2 * time.Second
	}
	if c.Behavior.ThinkTimeMax == 0 {
		c.Behavior.ThinkTimeMax = 8 * time.Second
	}
	if c.Behavior.ActionDelayMin == 0 {
		c.Behavior.ActionDelayMin = 3 * time.Second
	}
	if c.Behavior.ActionDelayMax == 0 {
		c.Behavior.ActionDelayMax = 12 * time.Second
	}
	if c.Behavior.BreakDurationMin == 0 {
		c.Behavior.BreakDurationMin = 15 * time.Minute
	}
	if c.Behavior.BreakDurationMax == 0 {
		c.Behavior.BreakDurationMax = 45 * time.Minute
	}
	if c.Behavior.ScrollSpeedMin == 0 {
		c.Behavior.ScrollSpeedMin = 100
	}
	if c.Behavior.ScrollSpeedMax == 0 {
		c.Behavior.ScrollSpeedMax = 400
	}

	// Search defaults
	if c.Search.MaxResults == 0 {
		c.Search.MaxResults = 50
	}
	if c.Search.MaxPages == 0 {
		c.Search.MaxPages = 3
	}

	// Stealth defaults
	if len(c.Stealth.UserAgents) == 0 {
		c.Stealth.UserAgents = []string{
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:121.0) Gecko/20100101 Firefox/121.0",
		}
	}
	if len(c.Stealth.Viewports) == 0 {
		c.Stealth.Viewports = []Viewport{
			{Width: 1920, Height: 1080},
			{Width: 1366, Height: 768},
			{Width: 1536, Height: 864},
		}
	}

	// Storage defaults
	if c.Storage.Path == "" {
		c.Storage.Path = "linkedin_automation.db"
	}
}
