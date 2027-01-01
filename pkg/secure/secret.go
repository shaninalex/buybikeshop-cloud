package secure

import "log/slog"

const redacted = "[REDACTED]"

// Secret wraps sensitive string values so they are never accidentally exposed
// in logs, fmt output, or JSON/text serialization.
type Secret string

func (Secret) String() string               { return redacted }
func (Secret) GoString() string             { return redacted }
func (Secret) MarshalText() ([]byte, error) { return []byte(redacted), nil }
func (Secret) MarshalJSON() ([]byte, error) { return []byte(`"` + redacted + `"`), nil }
func (Secret) LogValue() slog.Value         { return slog.StringValue(redacted) }
func (s Secret) IsEmpty() bool              { return len(s) == 0 }
func (s Secret) Reveal() string             { return string(s) }
