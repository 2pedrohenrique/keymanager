package main

import (
	"os"
	"testing"
)

func TestMainHelp(t *testing.T) {
	originalArgs := os.Args
	t.Cleanup(func() { os.Args = originalArgs })
	os.Args = []string{"keymanager", "--help"}

	main()
}
