package cli

import (
	"bytes"
	"github.com/Bowen-Xue-ac2/x_slack/internal/console"
	"strings"
	"testing"
)

func TestPrivateStartupAndDM(t *testing.T) {
	var out bytes.Buffer
	a := New(console.Streams{In: strings.NewReader("pwd\ncd /\ndm\ndm 1\npwd\nexit\n"), Out: &out, Err: &out})
	if err := a.Execute(t.Context(), []string{"--demo", "-w", "2", "-c", "planning"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/green/#planning", "#planning private", "/green/@alex"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
	if err := a.Execute(t.Context(), []string{"dm", "1"}); err == nil {
		t.Fatal("number without DM list")
	}
}
