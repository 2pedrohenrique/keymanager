package get

import (
	"fmt"
	"slices"
	"strings"

	"pedrohenrique/keymanager/internal/vault"

	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"
)

func CreateGetCommand() *cobra.Command {
	cmd := newCommand(vault.Load, clipboard.WriteAll)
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

func newCommand(load func(string) (vault.Credential, error), copyPassword func(string) error) *cobra.Command {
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
			return nil
		},
	}

	return cmd
}
