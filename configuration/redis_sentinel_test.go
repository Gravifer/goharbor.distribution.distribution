package configuration

import (
	"os"
	"strings"
	"testing"
)

const redisSentinelConfig = `
version: 0.1
storage: inmemory
redis:
  addr: sentinel1:26379,sentinel2:26379
  sentinelMasterSet: mymaster
  username: muser
  password: mpass
  sentinelusername: suser
  sentinelpassword: spass
`

func TestParseRedisSentinelCredentials(t *testing.T) {
	config, err := Parse(strings.NewReader(redisSentinelConfig))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if config.Redis.SentinelUsername != "suser" || config.Redis.SentinelPassword != "spass" {
		t.Errorf("unexpected sentinel credentials: %q / %q", config.Redis.SentinelUsername, config.Redis.SentinelPassword)
	}
	if config.Redis.Username != "muser" || config.Redis.Password != "mpass" {
		t.Errorf("unexpected redis credentials: %q / %q", config.Redis.Username, config.Redis.Password)
	}
}

func TestParseRedisSentinelPasswordFromEnv(t *testing.T) {
	os.Setenv("REGISTRY_REDIS_SENTINELPASSWORD", "fromenv")
	defer os.Unsetenv("REGISTRY_REDIS_SENTINELPASSWORD")

	config, err := Parse(strings.NewReader(redisSentinelConfig))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if config.Redis.SentinelPassword != "fromenv" {
		t.Errorf("expected the sentinel password from the environment, got %q", config.Redis.SentinelPassword)
	}
}
