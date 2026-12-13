package config_test

import (
	"testing"

	"myanimeapi/internal/config"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig_ReturnsConfig(t *testing.T) {
	t.Setenv("DB_PASSWORD", "testpass")
	t.Setenv("API_KEY", "testapikey")

	cfg := config.LoadConfig()

	assert.NotNil(t, cfg)
	assert.Equal(t, "testpass", cfg.Database.Password)
	assert.Equal(t, "testapikey", cfg.API.Key)
}

func TestLoadConfig_CustomValues(t *testing.T) {
	t.Setenv("SERVER_HOST", "0.0.0.0")
	t.Setenv("SERVER_PORT", "9090")
	t.Setenv("DB_TYPE", "sqlite")
	t.Setenv("DB_HOST", "db-host")
	t.Setenv("DB_PORT", "3306")
	t.Setenv("DB_USER", "admin")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "mydb")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FILE", "/tmp/app.log")
	t.Setenv("API_KEY", "my-api-key")

	cfg := config.LoadConfig()

	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
	assert.Equal(t, 9090, cfg.Server.Port)
	assert.Equal(t, "sqlite", cfg.Database.Type)
	assert.Equal(t, "db-host", cfg.Database.Host)
	assert.Equal(t, 3306, cfg.Database.Port)
	assert.Equal(t, "admin", cfg.Database.User)
	assert.Equal(t, "secret", cfg.Database.Password)
	assert.Equal(t, "mydb", cfg.Database.Name)
	assert.Equal(t, "debug", cfg.Logging.Level)
	assert.Equal(t, "/tmp/app.log", cfg.Logging.File)
	assert.Equal(t, "my-api-key", cfg.API.Key)
}

func TestLoadConfig_InvalidPort_UsesDefault(t *testing.T) {
	t.Setenv("SERVER_PORT", "not-a-number")
	t.Setenv("DB_PASSWORD", "pass")
	t.Setenv("API_KEY", "key")

	cfg := config.LoadConfig()
	assert.Equal(t, 8080, cfg.Server.Port)
}
