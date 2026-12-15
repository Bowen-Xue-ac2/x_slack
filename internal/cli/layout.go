package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *screen) accent() string {
	if len(m.app.sessions) > 1 && m.app.active == m.app.sessions[1] {
		return purple
	}
	return blue
}
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = ansi.Truncate(s, w, "…")
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}
func (m *screen) bar(w int) string { return m.color("239", strings.Repeat("─", max(0, w))) }
func (m *screen) header() string {
	title := m.badge(green, " X_SLACK ")
	if m.app.demo {
		title += m.color(gold, "DEMO ")
	}
	for i, s := range m.app.sessions {
		label := fmt.Sprintf("%d %s", i+1, s.Alias)
		if s == m.app.active {
			title += m.bold(m.accent(), " ◆ "+label+" ")
		} else {
			title += m.color(muted, "   "+label+" ")
		}
	}
	if ansi.StringWidth(title) > m.w-14 {
		title = m.color(m.accent(), " X_SLACK  ◆ "+m.app.active.Alias)
	}
	tail := m.keys("Ctrl+K jump   ? keys ")
	if m.w < 72 {
		tail = m.keys("? keys ")
	}
	return fit(title, m.w-ansi.StringWidth(tail)) + tail
}

func (m *screen) sidebarLines(w, h int) []string {
	d := m.dir
	rows := []string{}
	selected := 0
	group := ""
	for i, ch := range d.channels {
		label := "CHANNELS"
		if ch.User != "" {
			label = "DIRECT MESSAGES"
		}
		if label != group {
			if group != "" {
				rows = append(rows, "")
			}
			tone := purple
			if ch.User != "" {
				tone = green
			}
			rows = append(rows, m.bold(tone, " "+label))
			group = label
		}
		prefix := "  "
		name := d.label(ch)
		if ch.Private && ch.User == "" {
			name += "  •"
		}
		raw := name
		if ch.User != "" {
			name = m.color(blue, name)
		} else if ch.Private {
			name = m.color(purple, name)
		} else {
			name = m.color(soft, name)
		}
		if ch.ID == m.room.ID {
			prefix = m.color(gold, "• ")
			name = m.bold(green, raw)
		}
		if i == m.side {
			selected = len(rows)
			if m.pane == sidebar {
				prefix = ""
				name = m.selection(fit("› "+raw, w))
			}
		}
		rows = append(rows, prefix+name)
	}
	if len(rows) == 0 {
		rows = []string{" CONVERSATIONS", "", m.color(muted, " Ctrl+K  Jump")}
	}
	top := min(max(0, selected-h+2), max(0, len(rows)-h))
	return rows[top:min(len(rows), top+h)]
}
func replyCount(n int) string {
	if n == 1 {
		return "↳ 1 reply"
	}
	return fmt.Sprintf("↳ %d replies", n)
}
func clockLabel(ts string) string {
	sec, _, _ := strings.Cut(ts, ".")
	n, err := strconv.ParseInt(sec, 10, 64)
	if err != nil {
		return ""
	}
	t := time.Unix(n, 0).Local()
	if now := time.Now(); now.Year() != t.Year() || now.YearDay() != t.YearDay() {
		return t.Format("Jan 02 15:04")
	}
	return t.Format("15:04")
}
func (m *screen) feedLines(f *feed, w, h int, thread bool) []string {
	focus := m.pane == timeline && !thread || thread && m.pane == replies
	accent := m.accent()
	if !focus {
		accent = muted
	}
	title := m.dir.label(m.room)
	info := m.room.ID
	if m.room.User != "" {
		info = m.room.User + " · " + info
	}
	if m.room.Private && m.room.User == "" {
		title += "  private"
	}
	if thread {
		title = "↳ Thread"
		info = clockLabel(f.root)
	}
	if m.room.ID == "" {
		if h < 5 {
			return []string{"  Select a conversation"}
		}
		lines := make([]string, max(1, h/2-4))
		lines = append(lines, m.color(m.accent(), "    X_SLACK  /  "+m.app.active.Alias), "",
			"    ↑ ↓    select a conversation",
			"    Enter  open the conversation",
			"    Ctrl+K search channels and DMs",
			"    /      browse commands")
		if m.client == nil {
			lines = append(lines, m.color(gold, "    x_slack login "+m.app.active.Alias))
		}
		return lines
	}
	header := " " + m.bold(accent, title) + "  " + m.color(soft, info)
	if f.next != "" {
		header += m.color(gold, "   n more")
	}
	if f.cursor != "" {
		header += m.color(gold, "   F5 latest")
	}
	if len(f.rows) == 0 {
		return []string{header, "", m.color(muted, "  No messages yet · i to write")}
	}
	lines := []string{}
	start, end := 0, 0
	for i, row := range f.rows {
		if row.TS == f.unread {
			lines = append(lines, m.color(gold, "  ── New messages ──"))
		}
		selected := i == f.selected
		if selected {
			start = len(lines)
		}
		marker := "  "
		if selected && focus {
			marker = m.bold(gold, "› ")
		}
		name, id := m.dir.author(row)
		code := blue
		if id != "" && id == m.dir.self {
			code = green
		}
		if thread && row.TS == f.root {
			code = purple
		}
		if name == id {
			id = ""
		}
		who := marker + m.bold(code, name)
		if selected && focus {
			who = marker + m.selection(name)
		}
		meta := m.color(muted, "  "+id) + "  " + m.color(purple, clockLabel(row.TS))
		if ansi.StringWidth(who+meta) > w && id != "" {
			lines = append(lines, who)
			who = "  "
			meta = m.color(muted, id) + "  " + m.color(purple, clockLabel(row.TS))
		}
		lines = append(lines, who+meta)
		text := m.dir.render(row.Text)
		if text == "" {
			text = "(attachment or app message)"
		}
		for _, line := range strings.Split(ansi.Wrap(text, max(1, w-4), ""), "\n") {
			lines = append(lines, "  "+m.messageLine(line))
		}
		var tags []string
		if row.Replies > 0 && !thread {
			tags = append(tags, m.color(purple, replyCount(row.Replies)))
		}
		for _, r := range row.Reactions {
			tags = append(tags, m.color(gold, fmt.Sprintf(":%s: %d", single(r.Name), r.Count)))
		}
		if len(tags) > 0 {
			lines = append(lines, "  "+strings.Join(tags, "  "))
		}
		if selected {
			end = len(lines)
		}
		if i != len(f.rows)-1 {
			lines = append(lines, "")
		}
	}
	height := max(1, h-1)
	top := max(0, end-height)
	if end-start > height {
		top = start + min(f.offset, end-start-height)
	} else if f.selected != len(f.rows)-1 {
		top = max(top, start-height/3)
	}
	top = min(top, max(0, len(lines)-height))
	if end-start > height {
		header += m.color(gold, "  PgUp/Dn")
	}
	return append([]string{header}, lines[top:min(len(lines), top+height)]...)
}
func (m *screen) panes(h int) []string {
	if m.mode == "help" {
		return m.helpLines()
	}
	type pane struct {
		w     int
		lines []string
	}
	var cols []pane
	left := 0
	if m.w >= 74 && (m.thread.root == "" || m.w >= 106) || m.pane == sidebar {
		left = min(31, max(20, m.w/4))
		if m.w < 60 {
			left = m.w
		}
		cols = append(cols, pane{left, m.sidebarLines(left, h)})
		left++
	}
	remain := m.w - left
	if remain >= 72 && m.thread.root != "" {
		rw := remain * 44 / 100
		lw := remain - rw - 1
		cols = append(cols, pane{lw, m.feedLines(&m.main, lw, h, false)}, pane{rw, m.feedLines(&m.thread, rw, h, true)})
	} else if remain > 0 {
		cols = append(cols, pane{remain, m.feedLines(m.active(), remain, h, m.pane == replies)})
	}
	lines := make([]string, h)
	for i := range lines {
		for j, col := range cols {
			if j > 0 {
				lines[i] += m.color(azure, "│")
			}
			s := ""
			if i < len(col.lines) {
				s = col.lines[i]
			}
			lines[i] += fit(s, col.w)
		}
	}
	return lines
}
func (m *screen) helpLines() []string {
	return []string{
		m.color(m.accent(), "   X_SLACK    Keyboard shortcuts"), "",
		"   Ctrl+K   Jump to channel, DM or person     [ ]   Switch workspace",
		"   Alt+1/2  Select workspace                  Tab   Change pane",
		"   ↑ ↓ j k  Select conversation or message    g G   First / last",
		"   Enter t  Open channel or thread            r     Reply in thread",
		"   i        Write to focused pane             e     Edit your message",
		"   a        React to selected message         d     Direct messages",
		"   F5       Latest page                       n     Next page",
		"   f        Search loaded page                PgUp/Dn   Long text",
		"   Esc      Back or save draft                q     Quit", "",
		m.color(blue, "   @ people   # channels   : emoji   / commands"),
		"   ↑ ↓ to choose · Tab or Enter to insert · Esc to dismiss",
		"   Enter sends · Alt+Enter for a new line · Ctrl+C exits",
	}
}
func (m *screen) menu(limit int) []string {
	items := m.choices
	if len(items) == 0 {
		if m.mode != "" && m.mode != "help" && m.mode != "write" {
			return []string{m.color(gold, "  No matches · Esc to go back")}
		}
		return nil
	}
	n := min(limit, len(items))
	top := min(max(m.pick-n/2, 0), len(items)-n)
	lines := []string{}
	for i, c := range items[top : top+n] {
		mark := "  "
		name := single(c.label)
		switch c.kind {
		case "cmd":
			name = m.bold(gold, name)
		case "channel", "group":
			name = m.color(purple, name)
		case "emoji":
			name = m.color(green, name)
		default:
			name = m.color(blue, name)
		}
		if top+i == m.pick {
			mark = m.bold(gold, "› ")
			name = m.selection(fit(single(c.label), min(32, m.w*2/5)))
		}
		info := single(c.info)
		if c.kind == "user" || c.kind == "group" || c.kind == "channel" {
			// Preserve identifying IDs even when names are long.
			if ansi.StringWidth(info) > m.w/2 {
				info = ansi.TruncateLeft(info, m.w/2, "…")
			}
		}
		lines = append(lines, mark+fit(name, min(32, m.w*2/5))+" "+m.color(soft, info))
	}
	return lines
}
func (m *screen) View() tea.View {
	if m.h < 10 || m.w < 34 {
		v := tea.NewView("Enlarge terminal · Ctrl+C to quit")
		v.AltScreen = true
		return v
	}
	prompt := m.mode != "" && m.mode != "help"
	menu := m.menu(min(6, max(1, min(m.h/3, m.h-8))))
	extra := 0
	if prompt {
		extra = 2
	}
	h := max(1, m.h-5-extra-len(menu))
	lines := []string{m.header(), m.bar(m.w)}
	body := m.panes(h)
	for i := 0; i < h; i++ {
		line := ""
		if i < len(body) {
			line = body[i]
		}
		lines = append(lines, line)
	}
	lines = append(lines, m.bar(m.w))
	lines = append(lines, menu...)
	target := m.dir.label(m.room)
	if m.pane == replies {
		target += "  ↳ thread " + clockLabel(m.thread.root)
	}
	if m.pane == sidebar {
		target = "Conversations"
	}
	label := "NORMAL"
	if prompt {
		label = strings.ToUpper(m.mode)
	}
	if m.edit.TS != "" {
		label = "EDIT"
	}
	if m.mode == "find" {
		target = "Search loaded messages"
	}
	if m.mode == "dm" {
		target = "Direct messages"
	}
	if m.mode == "people" {
		target = "People · Enter opens DM"
	}
	if m.mode == "members" {
		target = "Members · Enter mentions"
	}
	if m.mode == "jump" {
		target = "Jump to a conversation"
	}
	if m.mode == "write" && strings.HasPrefix(m.input.Value(), "/msg ") {
		target = "To " + strings.Split(strings.TrimPrefix(m.input.Value(), "/msg "), " ")[0]
	}
	if m.mode == "" && m.pane == sidebar && m.side < len(m.dir.channels) {
		ch := m.dir.channels[m.side]
		target = m.dir.label(ch) + "   " + ch.User + "  " + ch.ID
	}
	if m.busy != "" {
		target += "  · " + m.busy
	}
	modeColor := green
	if prompt {
		modeColor = gold
	}
	if m.edit.TS != "" {
		modeColor = purple
	}
	lines = append(lines, m.badge(modeColor, " "+label+" ")+"  "+m.bold(m.accent(), single(target)))
	if prompt {
		box := strings.Split(m.input.View(), "\n")
		for i := 0; i < 2; i++ {
			s := ""
			if i < len(box) {
				s = box[i]
			}
			prefix := "   "
			if i == 0 {
				prefix = m.color(blue, " › ")
			}
			lines = append(lines, prefix+s)
		}
	}
	hint := "↑↓ move   Enter open   Tab pane   d DMs   / commands   [ ] workspace   q quit"
	if m.pane != sidebar {
		hint = "i write   r reply   t thread   a react   e edit   / commands   Esc back"
	}
	if prompt {
		hint = "Enter send   Alt+Enter newline   @ people   # channels   : emoji   Esc back"
	}
	if prompt && m.mode != "write" {
		hint = "Type to filter   Esc back"
	}
	if len(m.choices) > 0 {
		hint = fmt.Sprintf("↑↓ select  %d/%d   Tab / Enter choose   Esc close", min(m.pick+1, len(m.choices)), len(m.choices))
	}
	if m.mode == "help" {
		hint = "Press any key to return"
	}
	hint = m.keys(hint)
	if m.notice != "" && (len(m.choices) == 0 || m.mode == "write") {
		hint = m.noticeLine()
	}
	lines = append(lines, " "+hint)
	for i, line := range lines {
		lines[i] = fit(line, m.w)
	}
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	return v
}
