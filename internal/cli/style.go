package cli

import (
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/Bowen-Xue-ac2/x_slack/internal/console"
)

const (
	blue   = console.Sky
	purple = console.Iris
	gold   = console.Amber
	green  = console.Mint
	muted  = console.Steel
	red    = console.Coral
	soft   = console.Soft
	azure  = console.Azure
)

var daylight = map[string]string{
	blue: "#005F87", purple: "#7042A0", gold: "#915300", green: "#006957",
	red: "#AF3827", soft: "#445566", muted: "#586674", azure: "#24599C",
	"239": "#A4B3BF", "240": "#90A5B3",
}

func (m *screen) ink(code string) string {
	if m.light && daylight[code] != "" {
		return daylight[code]
	}
	return console.Ink(code)
}

func (m *screen) paint(code, s string, strong bool) string {
	if !m.app.Color || s == "" {
		return s
	}
	return lipgloss.NewStyle().Bold(strong).Foreground(lipgloss.Color(m.ink(code))).Render(s)
}
func (m *screen) color(code, s string) string { return m.paint(code, s, false) }
func (m *screen) bold(code, s string) string  { return m.paint(code, s, true) }
func (m *screen) badge(code, text string) string {
	if !m.app.Color {
		return text
	}
	fg := "#122128"
	if m.light {
		fg = "#FFFFFF"
	}
	return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(fg)).Background(lipgloss.Color(m.ink(code))).Render(text)
}
func (m *screen) selection(s string) string {
	if !m.app.Color {
		return s
	}
	bg := "#173F3C"
	if m.light {
		bg = "#D4F2EC"
	}
	return lipgloss.NewStyle().Background(lipgloss.Color(bg)).Foreground(lipgloss.Color(m.ink(green))).Bold(true).Render(s)
}

var messageMarks = regexp.MustCompile("\x60[^\x60]+\x60|https?://[^\\s>|]+|[@#][\\pL\\pM\\pN_.-]+|:[A-Za-z0-9_+-]+:|\\*[^*]+\\*")

func (m *screen) messageLine(line string) string {
	if !m.app.Color {
		return line
	}
	return messageMarks.ReplaceAllStringFunc(line, func(token string) string {
		switch token[0] {
		case '@':
			return m.bold(green, token)
		case '#':
			return m.color(purple, token)
		case '*':
			return m.bold(soft, token)
		case '\x60', ':':
			return m.color(gold, token)
		default:
			return m.color(blue, token)
		}
	})
}

func (m *screen) keys(text string) string {
	parts := strings.Split(text, "  ")
	for i, group := range parts {
		if group == "" {
			continue
		}
		key, desc, ok := strings.Cut(strings.TrimLeft(group, " "), " ")
		lead := group[:len(group)-len(strings.TrimLeft(group, " "))]
		parts[i] = lead + m.bold(gold, key)
		if ok {
			parts[i] += " " + m.color(soft, desc)
		}
	}
	return strings.Join(parts, "  ")
}
func (m *screen) noticeLine() string {
	tone := red
	if strings.HasPrefix(m.notice, "✓") {
		tone = green
	}
	if strings.HasPrefix(m.notice, "Select ") || strings.HasPrefix(m.notice, "Use ") {
		tone = gold
	}
	return m.bold(tone, single(m.notice))
}
