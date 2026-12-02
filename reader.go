package reader

import (
	"context"
	"io"

	"github.com/aaronland/go-roster/v2"
)

// Reader is an interface for reading data from multiple sources or targets.
type Reader interface {
	// Reader returns a `io.ReadSeekCloser` instance for a URI resolved by the instance implementing the `Reader` interface.
	Read(context.Context, string) (io.ReadSeekCloser, error)
	// Exists returns a boolean value indicating whether a URI already exists.
	Exists(context.Context, string) (bool, error)
	// The absolute path for the file is determined by the instance implementing the `Reader` interface.
	ReaderURI(context.Context, string) string
}

// registry maps URI schemes to Reader initialization functions.
var registry = roster.NewRegistry[Reader]()

// ReaderInitializationFunc is a function used to create a Reader from a URI.
type ReaderInitializationFunc = roster.Factory[Reader]

// MustRegisterReader is like RegisterReader but panics if registration fails.
func MustRegisterReader(ctx context.Context, scheme string, fn ReaderInitializationFunc) {

	err := RegisterReader(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterReader registers 'fn' as the function used to create Reader instances for 'scheme'.
func RegisterReader(ctx context.Context, scheme string, fn ReaderInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewReader returns a new Reader for 'uri', using the initialization function registered for its scheme.
func NewReader(ctx context.Context, uri string) (Reader, error) {
	return registry.New(ctx, uri)
}

// ReaderSchemes returns the list of registered reader schemes.
func ReaderSchemes() []string {
	return registry.Schemes(context.Background())
}
