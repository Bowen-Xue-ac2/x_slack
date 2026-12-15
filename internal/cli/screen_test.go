package cli

import (
	tea "charm.land/bubbletea/v2"
	"github.com/Bowen-Xue-ac2/x_slack/internal/api"
	"github.com/Bowen-Xue-ac2/x_slack/internal/console"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func demoScreen(t *testing.T) *screen {
	t.Helper()
	a := New(console.Streams{TTY: true, Color: true})
	if err := a.configure(true, "2"); err != nil {
		t.Fatal(err)
	}
	m := newScreen(t.Context(), a, "general")
	finishJob(t, m, m.connect())
	if m.room.ID != "C01" || m.pane != timeline {
		t.Fatal(m.notice)
	}
	return m
}
func finishJob(t *testing.T, m *screen, cmd tea.Cmd) {
	t.Helper()
	for m.busy != "" {
		if cmd == nil {
			t.Fatal("lost command", m.busy)
		}
		result := cmd()
		_, cmd = m.Update(result)
	}
}
func key(t *testing.T, m *screen, code rune) {
	t.Helper()
	k := tea.KeyPressMsg{Code: code}
	if code >= 32 && code < 0x100000 {
		k.Text = string(code)
	}
	_, cmd := m.Update(k)
	finishJob(t, m, cmd)
}
func inputString(t *testing.T, m *screen, text string) {
	for _, r := range text {
		key(t, m, r)
	}
}
func TestCompleteThenSend(t *testing.T) {
	m := demoScreen(t)
	inputString(t, m, "i你好@")
	if len(m.choices) != 4 {
		t.Fatalf("choices %v, value %q", m.choices, m.input.Value())
	}
	key(t, m, tea.KeyDown)
	key(t, m, tea.KeyEnter)
	if m.input.Value() != "你好@sam " || len(m.main.rows) != 1 {
		t.Fatal(m.input.Value(), m.main.rows)
	}
	inputString(t, m, "#lau")
	key(t, m, tea.KeyTab)
	inputString(t, m, ":wa")
	key(t, m, tea.KeyEnter)
	if !strings.Contains(m.input.Value(), "#launch :wave: ") {
		t.Fatal(m.input.Value())
	}
	key(t, m, tea.KeyEnter)
	if got := m.main.current().Text; got != "你好<@U02> <#C02> :wave:" || len(m.main.rows) != 2 {
		t.Fatal(got, m.notice)
	}
	inputString(t, m, "e!")
	key(t, m, tea.KeyEnter)
	if !strings.HasSuffix(m.main.current().Text, ":wave:!") || len(m.main.rows) != 2 {
		t.Fatal(m.main.current(), m.notice)
	}
}
func TestScreenThreadTargetAndWorkspace(t *testing.T) {
	m := demoScreen(t)
	inputString(t, m, "rdraft")
	if m.pane != replies || m.mode != "write" {
		t.Fatal(m.mode, m.notice)
	}
	key(t, m, tea.KeyEsc)
	inputString(t, m, "i")
	if m.input.Value() != "draft" {
		t.Fatal("draft lost")
	}
	key(t, m, tea.KeyEnter)
	if len(m.main.rows) != 1 || len(m.thread.rows) != 3 || m.thread.current().ThreadTS != m.main.current().TS {
		t.Fatal("wrong thread", m.notice)
	}
	inputString(t, m, "aeyes")
	key(t, m, tea.KeyEnter)
	if len(m.thread.current().Reactions) > 0 {
		t.Fatal("accepting suggestion wrote reaction")
	}
	key(t, m, tea.KeyEnter)
	if len(m.thread.current().Reactions) != 1 {
		t.Fatal(m.notice, m.input.Value())
	}
	key(t, m, tea.KeyEsc)
	inputString(t, m, "igreen draft")
	key(t, m, tea.KeyEsc)
	inputString(t, m, "[")
	if m.app.active.Alias != "blue" || m.room.ID != "" {
		t.Fatal("workspace leaked")
	}
	key(t, m, tea.KeyEnter)
	inputString(t, m, "i")
	if m.input.Value() != "" {
		t.Fatal("draft leaked")
	}
	key(t, m, tea.KeyEsc)
	inputString(t, m, "]i")
	if m.input.Value() != "green draft" {
		t.Fatal(m.room, m.mode, m.input.Value())
	}
}
func TestDirectoryMenusAndSlashCommands(t *testing.T) {
	m := demoScreen(t)
	inputString(t, m, "/dm")
	key(t, m, tea.KeyEnter)
	if m.input.Value() != "/dm " || m.room.ID != "C01" {
		t.Fatal(m.input.Value())
	}
	key(t, m, tea.KeyEnter)
	if m.mode != "dm" || len(m.choices) != 1 {
		t.Fatal(m.mode, m.choices)
	}
	key(t, m, tea.KeyEnter)
	if m.room.ID != "D01" {
		t.Fatal(m.room)
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	finishJob(t, m, cmd)
	inputString(t, m, "plnn")
	key(t, m, tea.KeyEnter)
	if m.room.ID != "G01" {
		t.Fatal(m.mode, m.choices)
	}
	inputString(t, m, "/msg @alex hi")
	key(t, m, tea.KeyEnter)
	if len(m.main.rows) != 0 {
		t.Fatal("posted to current channel")
	}
	inputString(t, m, "d")
	key(t, m, tea.KeyEnter)
	if m.main.current().Text != "hi" {
		t.Fatal(m.notice)
	}
	inputString(t, m, "/task @alex 2027-01-12 Review")
	key(t, m, tea.KeyEnter)
	if !strings.Contains(m.main.current().Text, "Review") {
		t.Fatal(m.notice)
	}
}
func TestDisplayNameIDAndResponsiveViews(t *testing.T) {
	m := demoScreen(t)
	m.dir.users[1].Profile.Display = "乔乔"
	inputString(t, m, "i@乔")
	if len(m.choices) != 1 || m.choices[0].id != "U02" {
		t.Fatal(m.choices)
	}
	for _, size := range [][2]int{{36, 10}, {55, 18}, {80, 24}, {160, 42}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view := m.View()
		lines := strings.Split(view.Content, "\n")
		if len(lines) != size[1] || !view.AltScreen {
			t.Fatalf("height %d", len(lines))
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > size[0] {
				t.Fatalf("overflow %q", line)
			}
		}
		if size[0] >= 80 {
			plain := ansi.Strip(view.Content)
			for _, part := range []string{"@alex", "U01", "@sam", "U02", "CHANNELS", "DIRECT MESSAGES"} {
				if !strings.Contains(plain, part) {
					t.Fatal(part, plain)
				}
			}
		}
	}
}
func TestEditingCannotCrossReadInFlight(t *testing.T) {
	m := demoScreen(t)
	cmd := m.read(api.Channel{ID: "C02", Name: "launch"}, "", "", false, false)
	m.Update(tea.KeyPressMsg{Code: 'i', Text: "i"})
	if m.mode != "" {
		t.Fatal("composer opened for old conversation")
	}
	finishJob(t, m, cmd)
	if m.room.ID != "C02" {
		t.Fatal(m.room)
	}
}
