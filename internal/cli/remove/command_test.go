package remove

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/99designs/keyring"
)

func TestRemoveCommand(t *testing.T) {
	failure := errors.New("keyring locked")
	for _, tt := range []struct {
		name       string
		args       []string
		removeErr  error
		wantCalls  []string
		wantError  string
		wantOutput string
	}{
		{name: "removes requested service", args: []string{"example"}, wantCalls: []string{"example"}, wantOutput: "example"},
		{name: "reports keyring error", args: []string{"example"}, removeErr: failure, wantCalls: []string{"example"}, wantError: "error on removing service 'example'"},
		{name: "reports missing service", args: []string{"example"}, removeErr: keyring.ErrKeyNotFound, wantCalls: []string{"example"}, wantError: "service 'example' is not registered"},
		{name: "requires service", wantError: "accepts 1 arg"},
		{name: "rejects extra service", args: []string{"example", "other"}, wantError: "accepts 1 arg"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			cmd := newCommand(func(service string) error {
				calls = append(calls, service)
				return tt.removeErr
			})
			var output bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetErr(&bytes.Buffer{})
			cmd.SilenceUsage = true
			cmd.SetArgs(tt.args)
			err := cmd.Execute()
			if tt.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("error = %v, want %q", err, tt.wantError)
			}
			if tt.removeErr != nil && !errors.Is(err, tt.removeErr) {
				t.Fatalf("error does not wrap keyring failure: %v", err)
			}
			if !slices.Equal(calls, tt.wantCalls) {
				t.Fatalf("removal calls = %v, want %v", calls, tt.wantCalls)
			}
			if got := strings.TrimSpace(output.String()); got != tt.wantOutput {
				t.Fatalf("output = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}
