package ai

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRestoredProviderCredential(t *testing.T) {
	url := os.Getenv("OPSWATCH_TEST_RESTORED_DATABASE_URL")
	if url == "" {
		t.Skip("requires the isolated restored E2E database")
	}
	key := os.Getenv("OPSWATCH_AI_KEY")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal("restore connection configuration rejected")
	}
	defer pool.Close()
	var provider Provider
	err = pool.QueryRow(ctx, "SELECT kind,endpoint,secret FROM ai_providers WHERE name='Restore fixture provider'").Scan(&provider.Kind, &provider.Endpoint, &provider.Secret)
	if err != nil {
		t.Fatal("restored provider missing")
	}
	wrong := base64.StdEncoding.EncodeToString(make([]byte, 32))
	for _, value := range []string{"", wrong, key} {
		client, err := NewClient("", value)
		if err != nil {
			t.Fatal("fixture key configuration rejected")
		}
		secret, err := client.key(provider)
		if value == key && value != "" {
			if err != nil || secret != "rotated-selfhost-fixture-provider-credential" {
				t.Fatal("original encryption key did not recover the rotated credential")
			}
		} else if !errors.Is(err, ErrKey) || secret != "" {
			t.Fatal("missing or different key did not fail closed")
		}
	}
	if key == "" || key == wrong {
		t.Fatal("original fixture encryption key is missing")
	}
}
