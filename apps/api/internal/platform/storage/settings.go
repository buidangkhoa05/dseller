// Package storage keeps files in object storage, through the standard S3 API.
package storage

// Settings say where the files are kept, and how to get there.
type Settings struct {
	Endpoint  string // http://host[:port] or https://host[:port], without anything after it
	Region    string
	Bucket    string
	AccessKey string
	SecretKey Secret
}

// Secret is a text that fmt, slog and JSON never show, however deep it is inside other
// values: they do not follow the pointer. A String method would not be enough, because
// they cannot call it in unexported fields. Secrets with the same text are not ==.
type Secret struct{ value *string }

// NewSecret hides the value.
func NewSecret(value string) Secret { return Secret{value: &value} }

// Reveal returns the hidden value, or "" for the zero Secret.
func (s Secret) Reveal() string {
	if s.value == nil {
		return ""
	}

	return *s.value
}
