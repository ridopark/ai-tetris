package config

import "os"

type Config struct {
	Port              string
	AIDifficulty      int
	AnthropicKey      string
	DiscordWebhookURL string
	Env               string
}

func Load() Config {
	cfg := Config{
		Port:              getEnv("PORT", "8080"),
		AIDifficulty:      7,
		AnthropicKey:      os.Getenv("ANTHROPIC_API_KEY"),
		DiscordWebhookURL: os.Getenv("DISCORD_WEBHOOK_URL"),
		Env:               getEnv("ENV", "development"),
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
