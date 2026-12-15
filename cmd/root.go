package cmd

import (
	"os"
	"pedrohenrique/keymanager/internal/cli/get"
	"pedrohenrique/keymanager/internal/cli/list"
	"pedrohenrique/keymanager/internal/cli/remove"
	"pedrohenrique/keymanager/internal/cli/set"

	"github.com/spf13/cobra"
)

func CreateRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "kmng",
		Short: "Cli tool for managing passwords",
		Long:  "A Cli tool for managing passwords locally using keyring",
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}

	root.AddCommand(
		get.CreateGetCommand(),
		set.CreateSetCommand(),
		list.CreateListCommand(),
		remove.CreateRemoveCommand(),
	)

	return root
}

func Execute() {
	if err := CreateRoot().Execute(); err != nil {
		os.Exit(1)
	}
}
