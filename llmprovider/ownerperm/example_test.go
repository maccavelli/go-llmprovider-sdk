package ownerperm_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/ownerperm"
)

// A directory is made private, then a file in it is secured before
// anything secret is written to it.
func Example() {
	base, err := os.MkdirTemp("", "ownerperm-example-")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(base)
	dir := filepath.Join(base, "tokens")
	if err := ownerperm.EnsureDir(dir); err != nil {
		fmt.Println(err)
		return
	}
	f, err := os.CreateTemp(dir, "session-*.json")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	if err := ownerperm.SecureFile(f); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("private")
	// A file where a directory is wanted is refused.
	err = ownerperm.EnsureDir(f.Name())
	fmt.Println(errors.Is(err, ownerperm.ErrWrongKind))
	// Output:
	// private
	// true
}
