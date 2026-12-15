package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Bowen-Xue-ac2/x_slack/internal/console"
)

func TestWorkspaceConfig(t *testing.T) {
	for _, s := range []string{`[]`, `[{"alias":"red","team_id":"T01"},{"alias":"RED","team_id":"T02"}]`, `[{"alias":"red","team_id":"T01"},{"alias":"tan","team_id":"T01"}]`, `[{"alias":"../bad","team_id":"T01"}]`} {
		if _, err := parseWorkspaces([]byte(s)); err == nil {
			t.Fatal(s)
		}
	}
	ws, err := parseWorkspaces([]byte(`[{"alias":"blue","team_id":"T01"},{"alias":"green","team_id":"T02"}]`))
	if err != nil || len(ws) != 2 || ws[1].variable() != "X_SLACK_TOKEN_GREEN" {
		t.Fatal(ws, err)
	}
}

func TestIsolatedWorkspaces(t *testing.T) {
	var out, errOut bytes.Buffer
	script := strings.Join([]string{"channels", "history #general", "use green", "post C01 local-green --apply", "history C01", "use blue", "refresh", "history #general", "exit"}, "\n")
	a := New(console.Streams{In: strings.NewReader(script), Out: &out, Err: &errOut})
	a.Credentials = console.Credentials{}
	a.Workspaces = func() ([]Workspace, error) { t.Fatal("demo read local config"); return nil, nil }
	if err := a.Execute(t.Context(), []string{"--demo"}); err != nil {
		t.Fatal(err)
	}
	if s := out.String(); strings.Count(s, "Welcome to blue") != 3 || strings.Count(s, "local-green") != 1 || errOut.Len() > 0 || strings.Contains(s, "\x1b") {
		t.Fatalf("%s / %s", s, errOut.String())
	}
	if _, err := a.sessions[1].channel("#general"); err == nil {
		t.Fatal("channel lookup crossed workspace")
	}
}

func TestExplicitSendAndOfflinePreview(t *testing.T) {
	var out bytes.Buffer
	a := New(console.Streams{In: strings.NewReader(""), Out: &out, Err: &out})
	a.Credentials = console.Credentials{}
	a.Workspaces = func() ([]Workspace, error) { return []Workspace{{"blue", "T01"}, {"green", "T02"}}, nil }
	if err := a.Execute(t.Context(), []string{"post", "C01", "hello", "--json"}); err != nil || !json.Valid(out.Bytes()) || !strings.Contains(out.String(), "preview") {
		t.Fatal(out.String(), err)
	}
	for _, args := range [][]string{{"post", "C01", "hello", "--apply"}, {"-w", "missing", "post", "C01", "hi", "--apply"}, {"login"}, {"thread", "C01", "invalid"}} {
		if err := a.Execute(t.Context(), args); err == nil {
			t.Fatal(args)
		}
	}
}

func TestWorkspaceCredentialBinding(t *testing.T) {
	var out bytes.Buffer
	a := New(console.Streams{In: strings.NewReader(""), Out: &out, Err: &out})
	a.Workspaces = func() ([]Workspace, error) { return []Workspace{{"blue", "T01"}, {"green", "T02"}}, nil }
	got := []string{}
	a.Credentials = console.Credentials{Env: func(string) string { return "" }, Get: func(service, team string) (string, error) {
		got = append(got, service+"/"+team)
		return "dummy", nil
	}}
	for _, alias := range []string{"green", "blue", "green"} {
		if err := a.Execute(t.Context(), []string{"-w", alias, "status"}); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(got, ",") != "x_slack/T02,x_slack/T01" {
		t.Fatal(got)
	}
}
