package cli

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/Bowen-Xue-ac2/x_slack/internal/api"
	"github.com/Bowen-Xue-ac2/x_slack/internal/console"
)

type choice struct {
	key, label, info, kind, id string
	rank                       int
}

var slashCommands = []struct{ name, desc string }{
	{"msg", "@person or #channel  ·  message"}, {"dm", "Open direct messages or @person"},
	{"people", "Find a person by username, display name or ID"}, {"browse", "Browse channels"},
	{"search", "Find text in this loaded page"}, {"send", "Compose a message here"},
	{"shortcuts", "Show keyboard controls"}, {"shrug", "Append a shrug to the message"},
	{"cd", "Open #channel or .."}, {"use", "Switch workspace"}, {"thread", "Open selected thread"},
	{"reply", "Compose in the selected thread"}, {"react", "Add :emoji: to selected message"},
	{"unreact", "Remove :emoji: from selected message"}, {"edit", "Edit your selected message"},
	{"task", "@owner YYYY-MM-DD title"}, {"members", "Find people in this conversation"},
	{"refresh", "Reload messages"}, {"quit", "Close x_slack"},
}

func single(text string) string { return strings.Join(strings.Fields(console.Safe(text)), " ") }
func handle(u api.User) string {
	if name := single(u.Name); name != "" {
		return "@" + name
	}
	return "@" + u.ID
}
func displayName(u api.User) string {
	if name := single(u.Profile.Display); name != "" && name != u.Name {
		return name
	}
	if name := single(u.RealName); name != "" && name != u.Name {
		return name
	}
	return ""
}
func (d directory) who(id string) string {
	if u, ok := d.names[id]; ok {
		return handle(u)
	}
	return "@" + single(id)
}
func (d directory) label(c api.Channel) string {
	if c.User != "" {
		return d.who(c.User)
	}
	if c.Name != "" {
		return "#" + single(c.Name)
	}
	return single(c.ID)
}
func (d directory) author(r api.Message) (string, string) {
	if u, ok := d.names[r.User]; ok {
		return handle(u), u.ID
	}
	id := cmp.Or(r.User, r.Bot)
	name := r.Username
	if name == "" && r.BotProfile != nil {
		name = r.BotProfile.Name
	}
	if name != "" {
		return "@" + single(name), id
	}
	return cmp.Or(single(id), "Slack"), ""
}

var markup = regexp.MustCompile(`<(@[UW][A-Z0-9]+|#[CG][A-Z0-9]+|!subteam\^S[A-Z0-9]+)(?:\|[^>]*)?>`)

func (d directory) render(text string) string {
	text = markup.ReplaceAllStringFunc(text, func(token string) string {
		key := markup.FindStringSubmatch(token)[1]
		switch key[0] {
		case '@':
			return d.who(key[1:])
		case '#':
			for _, ch := range d.channels {
				if ch.ID == key[1:] {
					return d.label(ch)
				}
			}
		case '!':
			for _, g := range d.groups {
				if key == "!subteam^"+g.ID {
					return "@" + g.Handle
				}
			}
		}
		return key
	})
	return strings.NewReplacer("&amp;", "&", "&gt;", ">", "&lt;", "<", "\t", "  ").Replace(console.Safe(text))
}
func (d directory) refs() map[string]string {
	out := map[string]string{}
	set := func(name, id string) {
		name = strings.ToLower(name)
		if old, ok := out[name]; ok && old != id {
			out[name] = "?"
			return
		}
		out[name] = id
	}
	for _, u := range d.users {
		set(handle(u), u.ID)
	}
	for _, ch := range d.channels {
		if ch.Name != "" {
			set("#"+ch.Name, ch.ID)
		}
	}
	for _, g := range d.groups {
		set("@"+g.Handle, g.ID)
	}
	return out
}

func score(needle, hay string) int {
	if needle == "" {
		return 0
	}
	hay = strings.ToLower(hay)
	if hay == needle {
		return 0
	}
	if strings.HasPrefix(hay, needle) {
		return 1
	}
	if strings.Contains(hay, needle) {
		return 2
	}
	for _, r := range needle {
		pos := strings.IndexRune(hay, r)
		if pos < 0 {
			return -1
		}
		hay = hay[pos+utf8.RuneLen(r):]
	}
	return 3
}

var emojiGlyph = map[string]string{
	"wave": "👋", "eyes": "👀", "white_check_mark": "✅", "+1": "👍", "-1": "👎", "rocket": "🚀", "tada": "🎉", "heart": "❤️", "fire": "🔥", "pray": "🙏", "thinking_face": "🤔", "joy": "😂", "clap": "👏", "raised_hands": "🙌", "hourglass_flowing_sand": "⏳",
}

func (m *screen) suggest() {
	m.choices = nil
	m.pick = 0
	m.replace = 0
	val := m.input.Value()
	kind, word := m.mode, val
	if kind == "write" {
		lines := strings.Split(val, "\n")
		if m.input.Line() >= len(lines) {
			return
		}
		rs := []rune(lines[m.input.Line()])
		end := min(m.input.Column(), len(rs))
		start := end
		for start > 0 && !unicode.IsSpace(rs[start-1]) && !strings.ContainsRune("（(，。！", rs[start-1]) {
			start--
		}
		for i := end - 1; i > start; i-- {
			if (rs[i] == '@' || rs[i] == '#') && unicode.Is(unicode.Han, rs[i-1]) {
				start = i
				break
			}
		}
		word = string(rs[start:end])
		m.replace = end - start
		prefix := strings.TrimSpace(string(rs[:start]))
		switch {
		case start == 0 && m.input.Line() == 0 && strings.HasPrefix(word, "/"):
			kind = "cmd"
		case strings.HasPrefix(word, "@"):
			kind = "user"
		case strings.HasPrefix(word, "#"):
			kind = "channel"
		case strings.HasPrefix(word, ":") && !strings.Contains(word[1:], ":"):
			kind = "emoji"
		case prefix == "/use":
			kind = "team"
		case prefix == "/cd":
			kind = "channel"
		case prefix == "/task" || prefix == "/dm" && word != "":
			kind = "person"
		case prefix == "/msg":
			kind = "target"
		case prefix == "/react" || prefix == "/unreact":
			kind = "emoji"
		default:
			return
		}
	}
	needle := strings.ToLower(strings.TrimLeft(word, "@#:/"))
	add := func(c choice) {
		base := strings.TrimLeft(c.key, "@#:/")
		c.rank = score(needle, base)
		if c.rank < 0 || c.rank == 3 {
			if secondary := score(needle, c.info+" "+c.label); secondary >= 0 && secondary < 3 {
				c.rank = 2
			}
		}
		if c.rank >= 0 {
			m.choices = append(m.choices, c)
		}
	}
	switch kind {
	case "cmd":
		for _, cmd := range slashCommands {
			add(choice{key: "/" + cmd.name, label: "/" + cmd.name, info: cmd.desc, kind: kind})
		}
	case "emoji":
		for _, e := range m.dir.emoji {
			add(choice{key: ":" + e + ":", label: ":" + e + ":", info: emojiGlyph[e], kind: kind})
		}
	case "team":
		for i, s := range m.app.sessions {
			add(choice{key: s.Alias, label: fmt.Sprintf("%d  %s", i+1, s.Alias), info: s.Team, kind: kind})
		}
	case "find":
		for i, r := range m.active().rows {
			name, _ := m.dir.author(r)
			add(choice{key: single(m.dir.render(r.Text)), label: single(m.dir.render(r.Text)), info: name, kind: "hit", id: r.TS, rank: i})
		}
	default:
		seen := map[string]bool{}
		if kind == "jump" || kind == "target" || kind == "channel" || kind == "dm" || kind == "browse" {
			for _, ch := range m.dir.channels {
				if kind == "dm" && ch.User == "" || kind != "dm" && kind != "jump" && ch.User != "" {
					continue
				}
				key := m.dir.label(ch)
				info := ch.ID
				if ch.User != "" {
					info = displayName(m.dir.names[ch.User]) + "  " + ch.User + "  " + ch.ID
					seen[ch.User] = true
				} else if ch.Private {
					info = "private  " + ch.ID
				}
				add(choice{key: key, label: key, info: info, kind: "channel", id: ch.ID})
			}
		}
		if kind == "jump" || kind == "target" || kind == "user" || kind == "people" || kind == "person" || kind == "members" {
			users := m.dir.users
			if kind == "members" {
				users = m.members
			}
			for _, u := range users {
				if seen[u.ID] {
					continue
				}
				key := handle(u)
				add(choice{key: key, label: key, info: displayName(u) + "  " + u.ID, kind: "user", id: u.ID})
			}
			if kind == "user" && !strings.HasPrefix(val, "/task ") && !strings.HasPrefix(val, "/msg ") && !strings.HasPrefix(val, "/dm ") {
				for _, g := range m.dir.groups {
					add(choice{key: "@" + g.Handle, label: "@" + g.Handle, info: "group · " + single(g.Name) + "  " + g.ID, kind: "group", id: g.ID})
				}
			}
		}
	}
	slices.SortStableFunc(m.choices, func(a, b choice) int { return a.rank - b.rank })
}

func (m *screen) accept() tea.Cmd {
	if len(m.choices) == 0 {
		return nil
	}
	c := m.choices[m.pick]
	if m.mode == "write" {
		for i := 0; i < m.replace; i++ {
			m.input, _ = m.input.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
		}
		key := c.key
		if c.kind == "user" && m.dir.refs()[strings.ToLower(key)] == "?" {
			key = "@" + c.id
		}
		m.input.InsertString(key + " ")
		m.suggest()
		return nil
	}
	if m.busy != "" {
		return nil
	}
	mode := m.mode
	m.closeBox()
	switch mode {
	case "find":
		f := m.active()
		for i, r := range f.rows {
			if r.TS == c.id {
				f.selected = i
				f.offset = 0
				break
			}
		}
	case "members":
		return m.write(c.key + " ")
	default:
		m.app.explicit = true
		if c.kind == "user" {
			return m.openDM(c.id)
		}
		if ch, ok := m.channel(c.id); ok {
			return m.read(ch, "", "", false, false)
		}
	}
	return nil
}
