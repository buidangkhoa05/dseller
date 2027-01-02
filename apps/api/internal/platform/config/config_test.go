package config

import (
	"crypto/rand"
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
)

const databaseURL = "postgres://localhost/dseller"

// required is an environment with every setting that has no default.
func required() map[string]string {
	return map[string]string{
		"DATABASE_URL":  databaseURL,
		"S3_ENDPOINT":   "http://storage:9000",
		"S3_REGION":     "us-east-1",
		"S3_BUCKET":     "images",
		"S3_ACCESS_KEY": "key",
		"S3_SECRET_KEY": rand.Text(),
	}
}

func getenv(env map[string]string) func(string) string {
	return func(name string) string { return env[name] }
}

func TestLoad(t *testing.T) {
	tests := map[string]struct{ addr, want string }{
		"default address":  {want: "127.0.0.1:8080"},
		"address from env": {addr: ":9999", want: ":9999"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			env := required()
			env["API_ADDR"] = test.addr

			want := Config{
				Addr:        test.want,
				DatabaseURL: databaseURL,
				Storage: storage.Settings{
					Endpoint:  "http://storage:9000",
					Region:    "us-east-1",
					Bucket:    "images",
					AccessKey: "key",
					SecretKey: storage.NewSecret(env["S3_SECRET_KEY"]),
				},
			}

			got, err := Load(getenv(env))

			// Not ==, which would compare the addresses of the secrets.
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestLoadNamesTheMissingSetting(t *testing.T) {
	for name := range required() {
		missing := required()
		delete(missing, name)

		empty := maps.Clone(missing)
		empty[name] = ""

		for state, env := range map[string]map[string]string{"missing": missing, "empty": empty} {
			t.Run(name+" "+state, func(t *testing.T) {
				_, err := Load(getenv(env))

				if err == nil || !strings.Contains(err.Error(), name) {
					t.Fatalf("got %v, want an error that names the setting", err)
				}
			})
		}
	}
}
