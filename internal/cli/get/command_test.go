package get

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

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
			}, func() (string, error) {
				t.Fatal("unexpected clipboard read with cleanup disabled")
				return "", nil
			})
			var output bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetErr(&output)
			cmd.SetArgs([]string{"example", "--clear-after=0"})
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

func TestGetClipboardCleanup(t *testing.T) {
	const password = "fake secret"
	for _, tt := range []struct {
		name      string
		args      []string
		message   string
		cancelNow bool
	}{
		{"default on cancellation", []string{"example"}, "Clipboard clears in 30s", true},
		{"custom timeout", []string{"example", "--clear-after=1ms"}, "Clipboard clears in 1ms", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var writes []string
			cmd := newCommand(func(string) (vault.Credential, error) {
				return vault.Credential{Password: password}, nil
			}, func(value string) error {
				writes = append(writes, value)
				return nil
			}, func() (string, error) {
				return password, nil
			})
			var output bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetArgs(tt.args)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tt.cancelNow {
				cancel()
			}
			start := time.Now()
			if err := cmd.ExecuteContext(ctx); err != nil {
				t.Fatal(err)
			}
			if tt.cancelNow && time.Since(start) >= 30*time.Second {
				t.Fatal("cancellation did not interrupt the countdown")
			}
			if !slices.Equal(writes, []string{password, ""}) {
				t.Fatal("expected password followed by an empty clipboard")
			}
			if !strings.Contains(output.String(), tt.message) || strings.Contains(output.String(), password) {
				t.Fatal("missing cleanup notice or password leaked to output")
			}
		})
	}
}

func TestClearIfUnchanged(t *testing.T) {
	const password = "fake secret"
	readErr, writeErr := errors.New("read failed"), errors.New("write failed")
	for _, tt := range []struct {
		name              string
		current           string
		readErr, writeErr error
		wantClear         bool
		wantErr           error
	}{
		{name: "unchanged", current: password, wantClear: true},
		{name: "new content", current: "other text"},
		{name: "read failure", current: password, readErr: readErr, wantErr: readErr},
		{name: "clear failure", current: password, writeErr: writeErr, wantClear: true, wantErr: writeErr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				cleared := false
				err := clearIfUnchanged(t.Context(), 30*time.Second, password, func() (string, error) {
					if elapsed := time.Since(start); elapsed != 30*time.Second {
						t.Fatalf("clipboard read after %v", elapsed)
					}
					return tt.current, tt.readErr
				}, func(value string) error {
					if value != "" || cleared {
						t.Fatal("unexpected clipboard write")
					}
					cleared = true
					return tt.writeErr
				})
				if !errors.Is(err, tt.wantErr) || cleared != tt.wantClear {
					t.Fatalf("clear attempted=%v, error=%v", cleared, err)
				}
			})
		})
	}
}
