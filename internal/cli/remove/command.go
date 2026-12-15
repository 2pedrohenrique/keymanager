package remove

import (
	"errors"
	"fmt"
	"pedrohenrique/keymanager/internal/vault"

	"github.com/99designs/keyring"
	"github.com/spf13/cobra"
)

func CreateRemoveCommand() *cobra.Command {
	return newCommand(vault.Remove)
}

func newCommand(remove func(string) error) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <service>",
		Short: "Removes a service",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			service := args[0]
			err := remove(service)
			if errors.Is(err, keyring.ErrKeyNotFound) {
				return fmt.Errorf("service '%s' is not registered: %w", service, err)
			}
			if err != nil {
				return fmt.Errorf("error on removing service '%s': %w", args[0], err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "%s \n", service)
			return nil
		},
	}

	return cmd
}
