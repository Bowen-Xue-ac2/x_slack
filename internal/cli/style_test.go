package cli

import (
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestColorRolesAndLightBackground(t *testing.T) {
	m := demoScreen(t)
	m.Update(tea.WindowSizeMsg{Width: 112, Height: 26})
	m.main.rows[0].Text = "Hello @alex #general :eyes: https://example.com"
	dark := m.View().Content
	for _, rgb := range []string{"78;201;176", "198;160;255", "156;220;254", "255;213;128", "23;63;60"} {
		if !strings.Contains(dark, rgb) {
			t.Errorf("missing color %s", rgb)
		}
	}
	m.Update(tea.BackgroundColorMsg{Color: color.White})
	day := m.View().Content
	if !strings.Contains(day, "0;105;87") || ansi.Strip(day) != ansi.Strip(dark) {
		t.Fatal("background changed layout or colors did not adapt")
	}
	m.app.Color = false
	plain := m.View().Content
	if strings.Contains(plain, "\x1b") || ansi.Strip(dark) != plain {
		t.Error("theme changed plain content")
	}
}
