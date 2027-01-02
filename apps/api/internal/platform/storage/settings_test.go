package storage_test

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
)

// verbs are the formats of fmt, also those that do not fit a text.
const verbs = "v +v #v s +s #s q +q #q x X #x d +d t c U b o O e f g p T w"

// printed is the value as every way of printing and logging shows it.
func printed(value any) string {
	var out bytes.Buffer
	for verb := range strings.FieldsSeq(verbs) {
		_, _ = fmt.Fprintf(&out, "%"+verb+"\n", value)
	}

	slog.New(slog.NewTextHandler(&out, nil)).Info("text", "value", value)
	slog.New(slog.NewJSONHandler(&out, nil)).Info("json", "value", value)

	encoded, err := json.Marshal(value)
	_, _ = fmt.Fprintln(&out, string(encoded), err)

	return out.String()
}

// spellings are the ways in which the formats could show a secret.
func spellings(secret string) []string {
	return []string{
		secret,
		fmt.Sprintf("%x", secret),
		fmt.Sprintf("%X", secret),
		fmt.Sprintf("%# x", secret),
		strings.Trim(fmt.Sprintf("%d", []byte(secret)), "[]"),
	}
}

func requireHidden(t *testing.T, secret, text string) {
	t.Helper()

	for _, spelling := range spellings(secret) {
		if strings.Contains(text, spelling) {
			t.Fatalf("the secret is shown as %q", spelling)
		}
	}
}

// A caller may keep the settings in an unexported field, where Go calls no String method.
func TestSecretIsNeverPrinted(t *testing.T) {
	type holder struct {
		settings storage.Settings
		pointer  *storage.Settings
		secret   storage.Secret
	}

	value := rand.Text()
	settings := storage.Settings{AccessKey: "key", SecretKey: storage.NewSecret(value)}
	held := holder{settings: settings, pointer: &settings, secret: settings.SecretKey}

	tests := map[string]any{
		"secret":             settings.SecretKey,
		"pointer to secret":  &settings.SecretKey,
		"settings":           settings,
		"pointer":            &settings,
		"unexported":         held,
		"pointer to holder":  &held,
		"list of settings":   []storage.Settings{settings},
		"map with a holder":  map[string]holder{"held": held},
		"interface in a map": map[string]any{"settings": settings},
	}

	for name, shown := range tests {
		t.Run(name, func(t *testing.T) { requireHidden(t, value, printed(shown)) })
	}
}

func TestSecretReveals(t *testing.T) {
	value := rand.Text()
	if got := storage.NewSecret(value).Reveal(); got != value {
		t.Fatal("the secret changed")
	}

	if got := (storage.Secret{}).Reveal(); got != "" {
		t.Fatalf("got %q for the zero value", got)
	}
}
