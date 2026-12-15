package list

import (
	"fmt"
	"slices"

	"pedrohenrique/keymanager/internal/vault"

	"github.com/spf13/cobra"
)

func CreateListCommand() *cobra.Command {
	return newCommand(vault.ListServices)
}

func newCommand(listServices func() ([]string, error)) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists all services saved locally",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			services, err := listServices()
			if err != nil {
				return fmt.Errorf("list services: %w", err)
			}

			slices.Sort(services)
			for _, service := range services {
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), service); err != nil {
					return fmt.Errorf("write service name: %w", err)
				}
			}
			return nil
		},
	}

	return cmd
}
