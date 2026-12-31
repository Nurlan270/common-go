package jwt

import "time"

type Config struct {
	Issuer     string
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func buildDefaultConfig() Config {
	return Config{
		Issuer:     "jwt.token-manager",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * time.Hour * 7, // 1 Week
	}
}
