package get

import (
	"fmt"
	"pedrohenrique/keymanager/internal/vault"

	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"
)

func CreateGetCommand() *cobra.Command {
	return newCommand(vault.Load, clipboard.WriteAll)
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
