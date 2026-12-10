package query

// Limits bounds the resources a single parse may consume. They protect
// against oversized or adversarial input before any schema validation runs.
// A zero field means "use the default"; see [DefaultLimits].
type Limits struct {
	// MaxParams is the maximum number of key/value pairs accepted.
	MaxParams int
	// MaxKeyLength is the maximum length in bytes of a single key.
	MaxKeyLength int
	// MaxValueLength is the maximum length in bytes of a single value.
	MaxValueLength int
	// MaxPathDepth is the maximum number of path segments in one key.
	MaxPathDepth int
	// MaxListValues is the maximum number of values for $in, $notIn.
	MaxListValues int
	// MaxBodyBytes is the maximum request body size read for QUERY/POST
	// bodies.
	MaxBodyBytes int64
}

// Default limit values.
const (
	DefaultMaxParams      = 512
	DefaultMaxKeyLength   = 512
	DefaultMaxValueLength = 1024
	DefaultMaxPathDepth   = 32
	DefaultMaxListValues  = 100
	DefaultMaxBodyBytes   = 256 << 10
)

// DefaultLimits returns the secure-by-default limits.
func DefaultLimits() Limits {
	return Limits{
		MaxParams:      DefaultMaxParams,
		MaxKeyLength:   DefaultMaxKeyLength,
		MaxValueLength: DefaultMaxValueLength,
		MaxPathDepth:   DefaultMaxPathDepth,
		MaxListValues:  DefaultMaxListValues,
		MaxBodyBytes:   DefaultMaxBodyBytes,
	}
}

// WithDefaults returns l with every non-positive field replaced by its
// default.
func (l Limits) WithDefaults() Limits {
	d := DefaultLimits()
	if l.MaxParams <= 0 {
		l.MaxParams = d.MaxParams
	}
	if l.MaxKeyLength <= 0 {
		l.MaxKeyLength = d.MaxKeyLength
	}
	if l.MaxValueLength <= 0 {
		l.MaxValueLength = d.MaxValueLength
	}
	if l.MaxPathDepth <= 0 {
		l.MaxPathDepth = d.MaxPathDepth
	}
	if l.MaxListValues <= 0 {
		l.MaxListValues = d.MaxListValues
	}
	if l.MaxBodyBytes <= 0 {
		l.MaxBodyBytes = d.MaxBodyBytes
	}
	return l
}
