package cli

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Bowen-Xue-ac2/x_slack/internal/console"
)

type loginStub func(*http.Request) (*http.Response, error)

func (f loginStub) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestNumberedLoginAndSwitch(t *testing.T) {
	var out bytes.Buffer
	a := New(console.Streams{In: strings.NewReader("2\n"), Out: &out, Err: &out, TTY: true, ReadSecret: func() (string, error) { return "xoxp-" + "fixture", nil }})
	a.Workspaces = func() ([]Workspace, error) { return []Workspace{{"blue", "T01"}, {"green", "T02"}}, nil }
	saves, checks := 0, 0
	a.Credentials = console.Credentials{Env: func(string) string { return "" }, Get: func(string, string) (string, error) { return "", nil }, Set: func(_, team, _ string) error {
		if team != "T02" {
			t.Fatal("wrong team")
		}
		saves++
		return nil
	}}
	a.Transport = loginStub(func(r *http.Request) (*http.Response, error) {
		data := `{"ok":true,"channels":[]}`
		if r.URL.Path == "/api/auth.test" {
			checks++
			data = `{"ok":true,"team_id":"T02"}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})
	for _, args := range [][]string{{"setup"}, {"login"}, {"channels"}, {"ws"}} {
		if err := a.Execute(t.Context(), args); err != nil {
			t.Fatal(args, err)
		}
	}
	if checks != 1 || saves != 1 || a.active.Team != "T02" || strings.Contains(out.String(), "fixture") || !strings.Contains(out.String(), "verified") {
		t.Fatal(out.String(), checks, saves)
	}
	if err := a.Execute(t.Context(), []string{"login", "1"}); err == nil || saves != 1 || a.active.Team != "T02" {
		t.Fatal("workspace mismatch did not fail closed")
	}
	a.loop = true
	for _, args := range [][]string{{"switch", "1"}, {"use", "green"}, {"use", "1"}} {
		if err := a.Execute(t.Context(), args); err != nil {
			t.Fatal(err)
		}
	}
	if a.active.Team != "T01" {
		t.Fatal(a.active.Team)
	}
	if err := a.Execute(t.Context(), []string{"use", "0"}); err == nil || a.active.Team != "T01" {
		t.Fatal("unknown workspace")
	}
}
