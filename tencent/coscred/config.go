package coscred

import (
	"errors"
	"fmt"
)

const (
	defaultRegion          = "ap-shanghai"
	defaultDurationSeconds = 3600
	maxDurationSeconds     = 7200
)

// Config holds COS STS settings.
type Config struct {
	AppID           string
	SecretID        string
	SecretKey       string
	Bucket          string
	Region          string
	DurationSeconds int64 // default 3600, capped at 7200
}

// DefaultConfig returns COS STS defaults.
func DefaultConfig() Config {
	return Config{
		Region:          defaultRegion,
		DurationSeconds: defaultDurationSeconds,
	}
}

// Validate checks required fields and applies defaults.
func (c *Config) Validate() error {
	if c.AppID == "" || c.SecretID == "" || c.SecretKey == "" || c.Bucket == "" {
		return errors.New("coscred: app_id, secret_id, secret_key, and bucket are required")
	}
	if c.Region == "" {
		c.Region = defaultRegion
	}
	if c.DurationSeconds <= 0 {
		c.DurationSeconds = defaultDurationSeconds
	}
	c.DurationSeconds = min(c.DurationSeconds, maxDurationSeconds)
	return nil
}

// String formats the config for logs; the secret key is never part of the output.
func (c Config) String() string {
	return fmt.Sprintf("coscred.Config{AppID:%q Bucket:%q Region:%q}", c.AppID, c.Bucket, c.Region)
}
