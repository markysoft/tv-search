package config

import (
	"os"
)

type Config struct {
	// TVHURL is the Tvheadend base URL, e.g. http://localhost:9981
	TVHURL string
	// Listen is the address this app binds to.
	Listen string
	// DVRConfig is an optional recording profile name; empty = first profile.
	DVRConfig string
}

func Load() (*Config, error) {
	return &Config{
		TVHURL:    env("TVH_URL", "http://192.168.0.233:9981"),
		Listen:    env("LISTEN", ":8080"),
		DVRConfig: env("TVH_DVR_CONFIG", ""),
	}, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
