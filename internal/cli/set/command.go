package set

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"pedrohenrique/keymanager/internal/vault"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func CreateSetCommand() *cobra.Command {
	return newCommand(promptPassword, vault.Save)
}

func newCommand(readPassword func(*cobra.Command) ([]byte, error), save func(vault.Credential) error) *cobra.Command {
	var user, session string

	cmd := &cobra.Command{
		Use:   "set <service>",
		Short: "Saves a credential on keyring",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			service := args[0]
			password, err := readPassword(cmd)
			if err != nil {
				return err
			}
			if len(password) == 0 {
				return fmt.Errorf("password cannot be empty")
			}

			cred := vault.Credential{
				Service:  service,
				Username: user,
				Password: string(password),
				Session:  session,
			}
			if err := save(cred); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "%s \n", service)
			return nil
		},
	}

	cmd.Flags().StringVarP(&user, "user", "u", "", "Login/user")
	cmd.Flags().StringVarP(&session, "session", "s", "", "Session/URL")
	_ = cmd.MarkFlagRequired("user")

	return cmd
}

func promptPassword(cmd *cobra.Command) ([]byte, error) {
	input, ok := cmd.InOrStdin().(*os.File)
	if !ok || !term.IsTerminal(int(input.Fd())) {
		return nil, fmt.Errorf("a terminal is required to enter the password")
	}

	read := func(label string) ([]byte, error) {
		fmt.Fprint(cmd.ErrOrStderr(), label)
		password, err := term.ReadPassword(int(input.Fd()))
		fmt.Fprintln(cmd.ErrOrStderr())
		if err != nil {
			return nil, fmt.Errorf("read password: %w", err)
		}
		return password, nil
	}
	return readConfirmed(read)
}

func readConfirmed(read func(label string) ([]byte, error)) ([]byte, error) {
	first, err := read("Password: ")
	if err != nil {
		return nil, err
	}
	second, err := read("Confirm password: ")
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(first, second) {
		return nil, errors.New("passwords do not match")
	}
	return first, nil
}
