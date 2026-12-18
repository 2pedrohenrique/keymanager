package get

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strings"
	"time"

	"pedrohenrique/keymanager/internal/vault"

	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"
)

func CreateGetCommand() *cobra.Command {
	cmd := newCommand(vault.Load, clipboard.WriteAll, clipboard.ReadAll)
	cmd.ValidArgsFunction = completeServices(vault.ListServices)
	return cmd
}

func completeServices(listServices func() ([]string, error)) cobra.CompletionFunc {
	return func(_ *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		services, err := listServices()
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		var matches []string
		for _, service := range services {
			if strings.HasPrefix(service, prefix) {
				matches = append(matches, service)
			}
		}
		slices.Sort(matches)
		return matches, cobra.ShellCompDirectiveNoFileComp
	}
}

func newCommand(
	load func(string) (vault.Credential, error),
	copyPassword func(string) error,
	readClipboard func() (string, error),
) *cobra.Command {
	var clearAfter time.Duration

	cmd := &cobra.Command{
		Use:   "get <service>",
		Short: "Search credential and copies the password",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cred, err := load(args[0])
			if err != nil {
				return fmt.Errorf("error on searching '%s': %w", args[0], err)
			}

			if err := copyPassword(cred.Password); err != nil {
				return fmt.Errorf("error on copying password: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Service: %s\nLogin:   %s\nSession:  %s\n", cred.Service, cred.Username, cred.Session)
			fmt.Fprintln(cmd.OutOrStdout(), "-> Password copied to clipboard!")

			if clearAfter <= 0 {
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Clipboard clears in %s (Ctrl+C to clear now)\n", clearAfter)

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()
			return clearIfUnchanged(
				ctx, clearAfter,
				cred.Password,
				readClipboard,
				copyPassword,
			)
		},
	}

	cmd.Flags().DurationVar(&clearAfter, "clear-after", 30*time.Second, "Clear the clipboard after this time (0 disables)")
	return cmd
}

func clearIfUnchanged(ctx context.Context, wait time.Duration, password string,
	read func() (string, error), write func(string) error) error {
	select {
	case <-time.After(wait):
	case <-ctx.Done():
	}
	current, err := read()
	if err != nil || current != password {
		return err
	}
	return write("")
}
