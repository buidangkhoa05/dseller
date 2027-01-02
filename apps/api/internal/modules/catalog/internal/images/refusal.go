package images

// Refusal is the reason why an image cannot be used, as a code that the web app can translate.
// Get it with errors.Is, or with errors.AsType.
type Refusal string

// The codes do not change, because the web app knows them.
const (
	TooLarge         Refusal = "image_too_large"
	TooManyPixels    Refusal = "image_too_many_pixels"
	TypeNotSupported Refusal = "image_type_not_supported"
	Damaged          Refusal = "image_damaged"
)

func (r Refusal) Error() string { return string(r) }
