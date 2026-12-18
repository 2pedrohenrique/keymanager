package set

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"pedrohenrique/keymanager/internal/vault"

	"github.com/spf13/cobra"
)

func TestSetCommand(t *testing.T) {
	failure := errors.New("keyring unavailable")
	for _, tt := range []struct {
		name     string
		args     []string
		password string
		saveErr  error
		wantErr  string
		wantSave bool
	}{
		{name: "saves credential", args: []string{"example", "-u", "alice", "-s", "https://example.test"}, password: "fake secret", wantSave: true},
		{name: "missing service", args: []string{"-u", "alice"}, wantErr: "accepts 1 arg"},
		{name: "missing user", args: []string{"example"}, wantErr: "required flag"},
		{name: "rejects password argument", args: []string{"example", "-u", "alice", "--pass", "fake"}, wantErr: "unknown flag"},
		{name: "empty password", args: []string{"example", "-u", "alice"}, wantErr: "password cannot be empty"},
		{name: "save failure", args: []string{"example", "-u", "alice"}, password: "fake secret", saveErr: failure, wantErr: failure.Error(), wantSave: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var saved []vault.Credential
			cmd := newCommand(func(*cobra.Command) ([]byte, error) {
				return []byte(tt.password), nil
			}, func(cred vault.Credential) error {
				saved = append(saved, cred)
				return tt.saveErr
			})
			var output bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetErr(&output)
			cmd.SetArgs(tt.args)
			err := cmd.Execute()
			if tt.wantErr == "" && err != nil {
				t.Fatal(err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("got error %v, want %q", err, tt.wantErr)
			}
			if (len(saved) == 1) != tt.wantSave {
				t.Fatalf("save called %d times", len(saved))
			}
			if tt.wantSave {
				want := vault.Credential{Service: "example", Username: "alice", Password: tt.password}
				if tt.saveErr == nil {
					want.Session = "https://example.test"
				}
				if saved[0] != want {
					t.Fatal("saved credential differs from input")
				}
			}
			if tt.password != "" && strings.Contains(output.String(), tt.password) {
				t.Fatal("password leaked to output")
			}
		})
	}
}

func TestSetRequiresTerminal(t *testing.T) {
	cmd := CreateSetCommand()
	cmd.SetIn(strings.NewReader("fake secret"))
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"example", "-u", "alice"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "terminal is required") {
		t.Fatalf("expected terminal error, got %v", err)
	}
}

func TestSetPropagatesPasswordReadError(t *testing.T) {
	failure := errors.New("input interrupted")
	cmd := newCommand(func(*cobra.Command) ([]byte, error) { return nil, failure }, func(vault.Credential) error {
		t.Fatal("saved after password read error")
		return nil
	})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"example", "-u", "alice"})
	if err := cmd.Execute(); !errors.Is(err, failure) {
		t.Fatalf("expected read error, got %v", err)
	}
}

func TestReadConfirmed(t *testing.T) {
	failure := errors.New("input interrupted")
	for _, tt := range []struct {
		name    string
		confirm string
		failAt  int
	}{
		{name: "matching passwords", confirm: "fake secret"},
		{name: "different passwords", confirm: "fake SECRET"},
		{name: "first read fails", failAt: 1},
		{name: "confirmation fails", failAt: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			labels := []string{"Password: ", "Confirm password: "}
			calls := 0
			got, err := readConfirmed(func(label string) ([]byte, error) {
				if calls >= len(labels) || label != labels[calls] {
					t.Fatalf("unexpected prompt %q", label)
				}
				calls++
				if calls == tt.failAt {
					return nil, failure
				}
				if calls == 1 {
					return []byte("fake secret"), nil
				}
				return []byte(tt.confirm), nil
			})
			if tt.failAt != 0 {
				if calls != tt.failAt || !errors.Is(err, failure) || got != nil {
					t.Fatalf("expected failure at read %d, got %d reads and error %v", tt.failAt, calls, err)
				}
				return
			}
			if calls != 2 {
				t.Fatalf("expected two prompts, got %d", calls)
			}
			if tt.confirm != "fake secret" {
				if err == nil || err.Error() != "passwords do not match" || got != nil {
					t.Fatal("expected mismatch error without a password")
				}
				return
			}
			if err != nil || string(got) != "fake secret" {
				t.Fatal("expected confirmed password")
			}
		})
	}
}
