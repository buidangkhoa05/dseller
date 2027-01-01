package config

import "testing"

func TestLoad(t *testing.T) {
	const url = "postgres://localhost/dseller"
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "default address",
			env:  map[string]string{"DATABASE_URL": url},
			want: Config{Addr: "127.0.0.1:8080", DatabaseURL: url},
		},
		{
			name: "address from env",
			env:  map[string]string{"API_ADDR": ":9999", "DATABASE_URL": url},
			want: Config{Addr: ":9999", DatabaseURL: url},
		},
		{name: "database required", env: map[string]string{}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(key string) string { return tt.env[key] }

			got, err := Load(getenv)

			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}
