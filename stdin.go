package reader

import (
	"context"
	"io"
	"os"

	"github.com/whosonfirst/go-ioutil"
)

// Constant string value representing STDIN.
const STDIN string = "-"

// StdinReader is a struct that implements the `Reader` interface for reading documents from STDIN.
type StdinReader struct {
	Reader
}

func init() {
	MustRegisterReader(context.Background(), "stdin", NewStdinReader)
}

// NewStdinReader returns a new `Reader` instance for reading documents from STDIN,
// configured by 'uri' in the form of:
//
//	stdin://
//
// Technically 'uri' can also be an empty string.
func NewStdinReader(ctx context.Context, uri string) (Reader, error) {

	r := &StdinReader{}
	return r, nil
}

// Read will open a `io.ReadSeekCloser` instance wrapping `os.Stdin`.
func (r *StdinReader) Read(ctx context.Context, uri string) (io.ReadSeekCloser, error) {
	return ioutil.NewReadSeekCloser(os.Stdin)
}

// Exists returns a boolean value indicating whether 'path' already exists (meaning it will always return false).
func (r *StdinReader) Exists(ctx context.Context, path string) (bool, error) {
	return false, nil
}

// ReaderURI will return the value of the `STDIN` constant.
func (r *StdinReader) ReaderURI(ctx context.Context, uri string) string {
	return STDIN
}
