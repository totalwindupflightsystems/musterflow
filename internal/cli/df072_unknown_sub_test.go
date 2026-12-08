package cli

// DF-072: unknown subcommands under built-in groups (auth/flow/transform/...)
// previously printed group help and exited 0 — silent success for shell
// scripts. These tests pin the fixed behavior:
//   - unknown sub under a built-in group → nonzero-exit error naming the group
//   - bare group invocation → nil error (help, rc 0) — documented behavior
//   - top-level unknown verb and unknown flag stay nonzero (DF-007 populations)
//   - no-arg leaf commands reject extra positionals with the same discipline

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/totalwindupflightsystems/musterflow/internal/app"
)

// df072Root builds a root command over an isolated registry, mirroring the
// cli_test.go convention.
func df072Root(t *testing.T) *cobra.Command {
	t.Helper()
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	return NewRootCommand(r)
}

func TestDF072_UnknownSubcommandUnderBuiltInGroup(t *testing.T) {
	groups := []string{"auth", "flow", "transform", "catalog", "config"}
	for _, group := range groups {
		t.Run(group, func(t *testing.T) {
			root := df072Root(t)
			root.SetArgs([]string{group, "bogus-sub"})

			err := root.Execute()
			if err == nil {
				t.Fatalf("musterflow %s bogus-sub: expected nonzero-exit error, got nil (silent success)", group)
			}
			want := `unknown command "bogus-sub" for "musterflow ` + group + `"`
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not name the group with shape %q", err.Error(), want)
			}
		})
	}
}

func TestDF072_BareGroupHelpExitsZero(t *testing.T) {
	groups := []string{"auth", "flow", "transform", "catalog", "config"}
	for _, group := range groups {
		t.Run(group, func(t *testing.T) {
			root := df072Root(t)
			root.SetArgs([]string{group})

			if err := root.Execute(); err != nil {
				t.Errorf("musterflow %s: expected nil error (help, rc 0), got %v", group, err)
			}
		})
	}
}

func TestDF072_TopLevelUnknownVerbAndFlagStayNonzero(t *testing.T) {
	t.Run("unknown verb", func(t *testing.T) {
		root := df072Root(t)
		root.SetArgs([]string{"bogus-verb"})

		if err := root.Execute(); err == nil {
			t.Error("musterflow bogus-verb: expected nonzero-exit error, got nil")
		}
	})
	t.Run("unknown flag single error line", func(t *testing.T) {
		root := df072Root(t)
		root.SetArgs([]string{"--bogus-flag"})

		err := root.Execute()
		if err == nil {
			t.Fatal("musterflow --bogus-flag: expected nonzero-exit error, got nil")
		}
		if strings.Contains(err.Error(), "\n") {
			t.Errorf("unknown-flag error must be a single error line, got: %q", err.Error())
		}
	})
}

func TestDF072_NoArgLeafRejectsExtraPositional(t *testing.T) {
	cases := []struct {
		args []string
		path string // expected command path in the error
	}{
		{[]string{"transform", "list", "extraneous-arg"}, "musterflow transform list"},
		{[]string{"flow", "list", "extra"}, "musterflow flow list"},
		{[]string{"auth", "list", "extra"}, "musterflow auth list"},
		{[]string{"config", "show", "extra"}, "musterflow config show"},
		{[]string{"list", "extra"}, "musterflow list"},
		{[]string{"mcp", "extra"}, "musterflow mcp"},
		{[]string{"start", "extra"}, "musterflow start"},
	}
	for _, tc := range cases {
		name := strings.Join(tc.args, " ")
		t.Run(name, func(t *testing.T) {
			root := df072Root(t)
			root.SetArgs(tc.args)

			err := root.Execute()
			if err == nil {
				t.Fatalf("musterflow %s: expected nonzero-exit error for extra positional, got nil", name)
			}
			extra := tc.args[len(tc.args)-1]
			want := `unknown command "` + extra + `" for "` + tc.path + `"`
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not match discipline %q", err.Error(), want)
			}
		})
	}
}
