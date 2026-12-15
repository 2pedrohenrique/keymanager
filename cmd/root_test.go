package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootCommand(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{name: "help lists get", args: []string{"--help"}, want: "get"},
		{name: "help lists set", args: []string{"--help"}, want: "set"},
		{name: "set help", args: []string{"set", "--help"}, want: "--user"},
		{name: "get help", args: []string{"get", "--help"}, want: "get <service>"},
		{name: "list help", args: []string{"list", "--help"}, want: "kmng list"},
		{name: "remove help", args: []string{"remove", "--help"}, want: "remove <service>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := CreateRoot()
			var output bytes.Buffer
			root.SetOut(&output)
			root.SetArgs(tt.args)
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), tt.want) || strings.Contains(output.String(), "completion") {
				t.Fatalf("unexpected help output: %s", output.String())
			}
		})
	}
}
