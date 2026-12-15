package get

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"pedrohenrique/keymanager/internal/vault"
)

func TestGetCommand(t *testing.T) {
	failure := errors.New("unavailable")
	for _, tt := range []struct {
		name    string
		loadErr error
		copyErr error
	}{
		{name: "copies only password"},
		{name: "load failure", loadErr: failure},
		{name: "clipboard failure", copyErr: failure},
	} {
		t.Run(tt.name, func(t *testing.T) {
			const password = "fake secret"
			var copied []string
			cmd := newCommand(func(service string) (vault.Credential, error) {
				if service != "example" {
					t.Fatalf("unexpected service %q", service)
				}
				return vault.Credential{Service: service, Username: "alice", Password: password, Session: "https://example.test"}, tt.loadErr
			}, func(value string) error {
				copied = append(copied, value)
				return tt.copyErr
			})
			var output bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetErr(&output)
			cmd.SetArgs([]string{"example"})
			err := cmd.Execute()
			if tt.loadErr != nil || tt.copyErr != nil {
				if !errors.Is(err, failure) || strings.Contains(output.String(), "Password copied") {
					t.Fatalf("expected failure without success message, got %v", err)
				}
			} else if err != nil || !strings.Contains(output.String(), "Password copied") || !strings.Contains(output.String(), "alice") {
				t.Fatalf("expected success with login, got %v", err)
			}
			if tt.loadErr != nil {
				if len(copied) != 0 {
					t.Fatal("clipboard called after load failure")
				}
			} else if len(copied) != 1 || copied[0] != password {
				t.Fatal("clipboard did not receive the password exactly once")
			}
			if strings.Contains(output.String(), password) {
				t.Fatal("password leaked to output")
			}
		})
	}
}
