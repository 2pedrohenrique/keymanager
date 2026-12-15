package list

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestListCommand(t *testing.T) {
	failure := errors.New("keyring locked")
	for _, tt := range []struct {
		name     string
		args     []string
		services []string
		listErr  error
		want     string
	}{
		{name: "one name per line in alphabetical order", services: []string{"jenkins", "argocd"}, want: "argocd\njenkins\n"},
		{name: "empty keyring"},
		{name: "keyring error", listErr: failure},
		{name: "rejects positional arguments", args: []string{"argocd"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			cmd := newCommand(func() ([]string, error) {
				calls++
				return tt.services, tt.listErr
			})
			var output, stderr bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetErr(&stderr)
			cmd.SilenceUsage = true
			cmd.SetArgs(tt.args)
			err := cmd.Execute()
			switch {
			case len(tt.args) != 0:
				if err == nil || calls != 0 {
					t.Fatalf("expected argument error before reading the keyring, got %v (%d calls)", err, calls)
				}
			case tt.listErr != nil:
				if !errors.Is(err, tt.listErr) || !strings.Contains(err.Error(), "list services") || calls != 1 {
					t.Fatalf("expected contextual keyring error, got %v (%d calls)", err, calls)
				}
			default:
				if err != nil || calls != 1 {
					t.Fatalf("expected one successful keyring read, got %v (%d calls)", err, calls)
				}
			}
			if output.String() != tt.want {
				t.Fatalf("output = %q, want %q", output.String(), tt.want)
			}
		})
	}
}
