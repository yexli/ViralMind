package credentials

import (
	"context"
	"errors"
)

var (
	ErrNotFound    = errors.New("credential not found")
	ErrInvalidRef  = errors.New("invalid credential reference")
	ErrEmptySecret = errors.New("credential secret is empty")
)

// Store is the secret port. Production uses DPAPIStore; the DB only ever stores
// an opaque reference returned by the caller, never the secret itself.
type Store interface {
	Set(ctx context.Context, ref, secret string) error
	Get(ctx context.Context, ref string) (string, error)
	Delete(ctx context.Context, ref string) error
	Exists(ctx context.Context, ref string) (bool, error)
}

func ValidRef(ref string) bool {
	if len(ref) == 0 || len(ref) > 80 {
		return false
	}
	for _, r := range ref {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}
