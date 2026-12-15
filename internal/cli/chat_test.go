package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Bowen-Xue-ac2/x_slack/internal/console"
)

func TestChatNavigationAndActions(t *testing.T) {
	var out bytes.Buffer
	script := strings.Join([]string{
		"use 2", "ls", "1", "members", "pwd", "chat", "It's ready @alex :wave:", "/thread 1", "I'll check", "/react 2 👀", "/task @sam 2027-01-15 Review draft", "/refresh", "/stop", "unreact 2 eyes", "reply 2 Follow up", "refresh", "link 2", "..", "refresh", "cd /", "ls private", "cd 1", "send Private", "cd ..", "cd -", "ls dm", "cd 1", "send hello", "cd /", "dm @alex", "emoji --custom", "use 1", "pwd", "ls", "cd 1", "refresh", "use 2", "pwd", "exit",
	}, "\n")
	a := New(console.Streams{In: strings.NewReader(script), Out: &out, Err: &out})
	if err := a.Execute(t.Context(), []string{"--demo"}); err != nil {
		t.Fatal(err, out.String())
	}
	got := out.String()
	for _, part := range []string{"/green/#general/thread/1750000000.000001", "It's ready @alex :wave:", "I'll check", "☐ Review draft · @sam · due 2027-01-15", "Follow up", "https://demo.slack.com/archives/C01/p1750000000000002", "/green/#planning", "/green/@alex", "hello", ":shipit:", "Welcome to blue"} {
		if !strings.Contains(got, part) {
			t.Fatalf("missing %q\n%s", part, got)
		}
	}
	if strings.Count(got, ":eyes: 1\n") != 1 || a.chat || a.active.Alias != "green" || a.active.last.Channel != "D01" {
		t.Fatal(got)
	}
}

func TestBadTargetsAndWorkspaceChangesStopChat(t *testing.T) {
	var out bytes.Buffer
	a := New(console.Streams{In: strings.NewReader(""), Out: &out, Err: &out})
	ctx := t.Context()
	exec := func(args ...string) {
		if err := a.Execute(ctx, args); err != nil {
			t.Fatal(args, err)
		}
	}
	exec("--demo", "ls")
	a.loop = true
	exec("cd", "1")
	if err := a.Execute(ctx, []string{"send", "unselected"}); err == nil {
		t.Fatal("missing workspace accepted")
	}
	exec("use", "1")
	for _, args := range [][]string{{"react", "9", "eyes"}, {"cd", "99"}, {"send", "@unknown"}, {"reply", "0", "text"}, {"task", "@alex", "invalid", "draft"}} {
		if err := a.Execute(ctx, args); err == nil {
			t.Fatal(args)
		}
	}
	if strings.Contains(out.String(), "Sent") || a.active.path() != "/blue/#general" {
		t.Fatal(out.String())
	}
	a.TTY = true
	exec("chat")
	if _, err := a.handleLine(ctx, "/thread 1"); err != nil || !a.chat || !strings.Contains(out.String(), "Enter sends · /members") {
		t.Fatal(err, out.String())
	}
	if _, err := a.handleLine(ctx, "/cd .."); err != nil || !a.chat {
		t.Fatal(err)
	}
	if _, err := a.handleLine(ctx, "/thread 99"); err == nil || a.chat {
		t.Fatal("chat remained armed")
	}
	exec("chat")
	if _, err := a.handleLine(ctx, "/use 2"); err != nil || a.chat || a.active.path() != "/green/" {
		t.Fatal(err)
	}
	if err := a.Execute(ctx, []string{"send", "cross-workspace"}); err == nil {
		t.Fatal("reused previous conversation")
	}
}
