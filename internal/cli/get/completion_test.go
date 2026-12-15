package get

import (
	"errors"
	"slices"
	"testing"

	"github.com/spf13/cobra"
)

func TestCompleteServices(t *testing.T) {
	for _, tt := range []struct {
		name    string
		args    []string
		prefix  string
		want    []string
		listErr error
	}{
		{name: "sorts matching services", prefix: "j", want: []string{"jenkins", "jota"}},
		{name: "unique match", prefix: "jen", want: []string{"jenkins"}},
		{name: "no match", prefix: "missing"},
		{name: "no second service", args: []string{"jenkins"}},
		{name: "keyring unavailable", listErr: errors.New("keyring unavailable")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			complete := completeServices(func() ([]string, error) {
				if len(tt.args) != 0 {
					t.Fatal("queried the keyring after the service argument")
				}
				return []string{"jota", "grafana", "jenkins"}, tt.listErr
			})
			got, directive := complete(nil, tt.args, tt.prefix)
			if !slices.Equal(got, tt.want) || directive != cobra.ShellCompDirectiveNoFileComp {
				t.Fatalf("got %v (%v), want %v without file completion", got, directive, tt.want)
			}
		})
	}
}
