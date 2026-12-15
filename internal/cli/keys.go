package cli

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/Bowen-Xue-ac2/x_slack/internal/api"
)

func (m *screen) closeBox() {
	m.input.Blur()
	m.input.Reset()
	m.mode = ""
	m.choices = nil
	m.edit = api.Message{}
	m.pick = 0
}
func (m *screen) begin(mode, text string) tea.Cmd {
	m.closeBox()
	m.notice = ""
	m.mode = mode
	m.input.Placeholder = "Type to filter"
	if mode == "write" {
		m.input.Placeholder = "Write a message"
	}
	m.input.SetValue(text)
	m.suggest()
	return m.input.Focus()
}
func (m *screen) write(text string) tea.Cmd {
	if !strings.HasPrefix(text, "/") && (m.pane == sidebar || m.room.ID == "") {
		m.notice = "Select a conversation first · Ctrl+K"
		return nil
	}
	if text == "" {
		text = m.drafts[m.draftKey()]
	}
	return m.begin("write", text)
}
func (m *screen) cancelBox() {
	if m.mode == "write" && m.edit.TS == "" && !strings.HasPrefix(m.input.Value(), "/") {
		m.drafts[m.draftKey()] = m.input.Value()
	}
	m.closeBox()
}
func (m *screen) editSelected() tea.Cmd {
	r := m.active().current()
	if m.pane == sidebar || !r.Editable(m.dir.self) {
		m.notice = "Select one of your own text messages to edit"
		return nil
	}
	text := m.dir.render(r.Text)
	if strings.Contains(text, "<") || strings.Contains(r.Text, "<!") {
		m.notice = "Use Slack to edit messages with special links or groups"
		return nil
	}
	cmd := m.begin("write", text)
	m.edit = r
	return cmd
}
func (m *screen) key(k tea.KeyPressMsg) tea.Cmd {
	key := k.String()
	if m.writing {
		return nil
	}
	if key == "ctrl+c" {
		return tea.Quit
	}
	if m.navigating {
		if key == "q" && m.mode == "" {
			return tea.Quit
		}
		return nil
	}
	if m.mode == "help" {
		m.closeBox()
		return nil
	}
	if m.mode != "" && (key == "ctrl+k" || key == "ctrl+t") {
		m.cancelBox()
		return m.begin("jump", "")
	}
	if m.mode != "" {
		if len(m.choices) > 0 {
			switch key {
			case "up", "ctrl+p", "shift+tab":
				m.pick = (m.pick + len(m.choices) - 1) % len(m.choices)
				return nil
			case "down", "ctrl+n":
				m.pick = (m.pick + 1) % len(m.choices)
				return nil
			case "tab", "enter":
				return m.accept()
			case "esc":
				if m.mode == "write" {
					m.choices = nil
					return nil
				}
			}
		}
		switch key {
		case "esc":
			m.cancelBox()
			return nil
		case "enter":
			if m.mode == "write" {
				return m.submit()
			}
			return nil
		case "shift+enter", "alt+enter", "ctrl+j":
			if m.mode == "write" {
				m.input.InsertString("\n")
				m.suggest()
			}
			return nil
		case "tab":
			return nil
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(k)
		m.suggest()
		return cmd
	}
	switch key {
	case "q":
		return tea.Quit
	case "?", "f1":
		m.mode = "help"
	case "ctrl+k", "ctrl+t":
		return m.begin("jump", "")
	case "ctrl+1", "alt+1", "ctrl+2", "alt+2":
		return m.switchTeam(key[len(key)-1:])
	case "[", "]":
		for i, s := range m.app.sessions {
			if m.app.active == s {
				n := len(m.app.sessions)
				if key == "]" {
					i++
				} else {
					i--
				}
				return m.switchTeam(strconv.Itoa((i+n)%n + 1))
			}
		}
	case "/":
		return m.write("/")
	case "d":
		return m.begin("dm", "")
	case "f":
		if m.pane != sidebar {
			return m.begin("find", "")
		}
	case "esc", "left", "h":
		if m.pane == replies {
			m.thread = feed{}
			m.pane = timeline
		} else {
			m.pane = sidebar
		}
	case "tab", "shift+tab":
		if m.room.ID != "" {
			n := 2
			if m.thread.root != "" {
				n = 3
			}
			if key == "tab" {
				m.pane = (m.pane + 1) % n
			} else {
				m.pane = (m.pane + n - 1) % n
			}
		}
	case "j", "k", "up", "down", "g", "G", "shift+g", "home", "end":
		pos, count := &m.side, len(m.dir.channels)
		f := m.active()
		if m.pane != sidebar {
			pos, count = &f.selected, len(f.rows)
			f.offset = 0
		}
		switch key {
		case "j", "down":
			*pos++
		case "k", "up":
			*pos--
		case "home", "g":
			*pos = 0
		default:
			*pos = count - 1
		}
		*pos = max(0, min(*pos, count-1))
		if m.pane != sidebar && *pos == count-1 {
			f.unread = ""
		}
	case "pgdown", "pgup":
		if key == "pgdown" {
			m.active().offset += max(1, m.h/3)
		} else {
			m.active().offset = max(0, m.active().offset-max(1, m.h/3))
		}
	case "enter", "right", "l", "t":
		if m.pane == sidebar {
			if len(m.dir.channels) > m.side {
				m.app.explicit = true
				return m.read(m.dir.channels[m.side], "", "", false, false)
			}
		} else if m.pane == timeline {
			return m.openThread(false)
		}
	case "f5", "ctrl+r":
		if m.busy != "" {
			return nil
		}
		if m.pane == sidebar {
			return m.connect()
		}
		return m.read(m.room, m.active().root, "", false, false)
	case "n":
		if m.pane != sidebar && m.active().next != "" {
			return m.read(m.room, m.active().root, m.active().next, false, false)
		}
	case "i", "@", ":", "#":
		if key == "i" {
			key = ""
		}
		return m.write(key)
	case "r":
		if m.pane != sidebar {
			return m.openThread(true)
		}
	case "e":
		return m.editSelected()
	case "a":
		if m.pane != sidebar && m.active().current().TS != "" {
			return m.write("/react :")
		}
	}
	return nil
}

func (m *screen) showMembers() tea.Cmd {
	if m.room.ID == "" || m.pane == sidebar {
		m.notice = "Open a conversation first"
		return nil
	}
	c, ctx, id := m.client, m.ctx, m.room.ID
	m.busy = "Loading members"
	m.navigating = true
	return func() tea.Msg {
		list, err := c.Members(ctx, id, false)
		if err != nil {
			return failed(err)
		}
		return arrived(func(m *screen) tea.Cmd {
			if m.room.ID != id || m.mode != "" {
				return nil
			}
			m.members = list
			return m.begin("members", "")
		})
	}
}
func (m *screen) submit() tea.Cmd {
	if m.busy != "" {
		m.notice = "Wait for the current operation, then press Enter"
		return nil
	}
	raw := strings.TrimSpace(m.input.Value())
	if raw == "" {
		return nil
	}
	if m.edit.TS != "" {
		return m.perform("edit", raw, "")
	}
	if !strings.HasPrefix(raw, "/") {
		return m.perform("send", raw, "")
	}
	op, arg, _ := strings.Cut(raw, " ")
	arg = strings.TrimSpace(arg)
	switch op {
	case "/use":
		if arg == "" {
			m.notice = "Use /use 1 or /use 2"
			return nil
		}
		return m.switchTeam(arg)
	case "/shortcuts", "/help":
		m.closeBox()
		m.mode = "help"
	case "/quit":
		return tea.Quit
	case "/dm":
		if arg == "" {
			return m.begin("dm", "")
		}
		m.closeBox()
		m.app.explicit = true
		return m.openDM(arg)
	case "/people":
		return m.begin("people", arg)
	case "/browse":
		return m.begin("browse", strings.TrimPrefix(arg, "channels"))
	case "/members":
		m.closeBox()
		return m.showMembers()
	case "/search":
		if m.pane == sidebar {
			return m.begin("jump", arg)
		}
		return m.begin("find", arg)
	case "/cd":
		if arg == ".." || arg == "/" {
			m.closeBox()
			if arg == ".." && m.pane == replies {
				m.thread = feed{}
				m.pane = timeline
			} else {
				m.pane = sidebar
			}
			return nil
		}
		if ch, ok := m.channel(arg); ok {
			m.app.explicit = true
			m.closeBox()
			return m.read(ch, "", "", false, false)
		}
		return m.begin("jump", arg)
	case "/thread", "/reply":
		m.closeBox()
		if m.pane == sidebar {
			m.notice = "Select a message first"
			return nil
		}
		return m.openThread(op == "/reply")
	case "/edit":
		m.closeBox()
		return m.editSelected()
	case "/refresh":
		m.closeBox()
		if m.pane == sidebar {
			return m.connect()
		}
		return m.read(m.room, m.active().root, "", false, false)
	case "/send":
		if arg == "" {
			m.closeBox()
			return m.write("")
		}
		return m.perform("send", arg, "")
	case "/shrug":
		return m.perform("send", strings.TrimSpace(arg+" ¯\\_(ツ)_/¯"), "")
	case "/msg":
		dest, body, _ := strings.Cut(arg, " ")
		if strings.TrimSpace(body) == "" || !(strings.HasPrefix(dest, "@") || strings.HasPrefix(dest, "#")) {
			m.notice = "Use /msg @name text or /msg #channel text"
			return nil
		}
		return m.perform("send", strings.TrimSpace(body), dest)
	case "/task", "/mission":
		return m.perform("task", arg, "")
	case "/react", "/unreact":
		return m.perform(op[1:], arg, "")
	default:
		m.notice = "Unknown command · /shortcuts"
	}
	return nil
}

func (m *screen) perform(op, body, dest string) tea.Cmd {
	if m.client == nil {
		m.notice = "Select a connected workspace"
		return nil
	}
	if !m.app.explicit {
		m.notice = "Esc then /use " + m.app.active.Alias + " to confirm workspace"
		return nil
	}
	ch, root, row := m.room, m.active().root, m.active().current()
	if dest == "" && (m.pane == sidebar || ch.ID == "") {
		m.notice = "Select a conversation first"
		return nil
	}
	refs := m.dir.refs()
	dmUser := ""
	if dest != "" {
		root = ""
		if refs[strings.ToLower(dest)] == "?" {
			m.notice = "Ambiguous destination. Open a DM by ID first"
			return nil
		}
		found, ok := m.channel(dest)
		if ok {
			ch = found
		} else if strings.HasPrefix(dest, "@") {
			dmUser = refs[strings.ToLower(dest)]
			if dmUser == "" || dmUser == "?" {
				m.notice = "Choose a unique @username from the menu"
				return nil
			}
		} else {
			m.notice = "Unknown destination"
			return nil
		}
	}
	if op == "edit" {
		row = m.edit
	}
	if (op == "react" || op == "unreact") && row.TS == "" {
		m.notice = "Select a message first"
		return nil
	}
	if op == "task" && len(strings.Fields(body)) < 3 {
		m.notice = "Use /task @name YYYY-MM-DD title"
		return nil
	}
	if len(m.dir.scopes) > 0 {
		need := "chat:write"
		if op == "react" || op == "unreact" {
			need = "reactions:write"
		}
		if !slices.Contains(m.dir.scopes, need) {
			m.notice = "Missing " + need + " · see x_slack setup"
			return nil
		}
	}
	ctx, c := m.ctx, m.client
	m.busy = "Sending"
	m.writing = true
	return func() tea.Msg {
		var err error
		post := api.Post{Channel: ch.ID, TS: root, Rich: true}
		switch op {
		case "react", "unreact":
			err = c.React(ctx, ch.ID, row.TS, body, op == "unreact")
		case "task":
			parts := strings.Fields(body)
			owner := parts[0]
			if id := refs[strings.ToLower(owner)]; id != "" && id != "?" {
				owner = id
			}
			post, err = c.TaskPost(ctx, post, owner, parts[1], strings.Join(parts[2:], " "))
			if err == nil {
				_, err = c.Send(ctx, post)
			}
		default:
			post.Text, err = c.Compose(ctx, body, refs)
			if err == nil && dmUser != "" {
				post.Channel, err = c.DM(ctx, dmUser)
			}
			if err == nil {
				if op == "edit" {
					err = c.UpdateText(ctx, ch.ID, row, post.Text)
				} else {
					_, err = c.Send(ctx, post)
				}
			}
		}
		if err != nil {
			return failed(err)
		}
		return arrived(func(m *screen) tea.Cmd {
			if dest == "" && op == "send" {
				delete(m.drafts, m.draftKey())
			}
			m.closeBox()
			m.notice = fmt.Sprintf("✓ %s  %s", op, cmp.Or(dest, m.dir.label(ch)))
			if dest == "" || post.Channel == m.room.ID && m.active().root == "" {
				return m.read(m.room, root, "", true, false)
			}
			return nil
		})
	}
}
