package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"github.com/Bowen-Xue-ac2/x_slack/internal/api"
	"github.com/charmbracelet/colorprofile"
)

const (
	sidebar = iota
	timeline
	replies
)

type feed struct {
	rows                       []api.Message
	selected                   int
	root, next, cursor, unread string
	offset                     int
}

func (f *feed) current() api.Message {
	if f.selected < 0 || f.selected >= len(f.rows) {
		return api.Message{}
	}
	return f.rows[f.selected]
}

type directory struct {
	channels      []api.Channel
	users         []api.User
	names         map[string]api.User
	groups        []api.Group
	emoji         []string
	scopes        []string
	self, warning string
}
type screen struct {
	light                       bool
	ctx                         context.Context
	app                         *App
	w, h                        int
	client                      *api.Client
	dir                         directory
	members                     []api.User
	start                       string
	room                        api.Channel
	main, thread                feed
	pane, side                  int
	mode, notice, busy          string
	input                       textarea.Model
	choices                     []choice
	pick, replace               int
	edit                        api.Message
	drafts                      map[string]string
	last                        map[string]string
	paused, writing, navigating bool
}

type poll struct{}
type arrived func(*screen) tea.Cmd

func ticker() tea.Cmd { return tea.Tick(25*time.Second, func(time.Time) tea.Msg { return poll{} }) }
func newScreen(ctx context.Context, a *App, start string) *screen {
	box := textarea.New()
	box.ShowLineNumbers = false
	box.Prompt = ""
	box.CharLimit = 0
	box.MaxWidth = 0
	box.SetWidth(72)
	box.SetHeight(2)
	box.Placeholder = "Write a message"
	box.Blur()
	return &screen{ctx: ctx, app: a, w: 90, h: 25, input: box, start: start, drafts: map[string]string{}, last: map[string]string{}}
}
func (a *App) fullScreen(ctx context.Context, start string) error {
	// At launch prefer a configured workspace over an empty first slot.
	if !a.explicit && !a.demo {
		for _, s := range a.sessions {
			if _, err := a.Credentials.Token(s.Team, s.variable()); err == nil {
				a.active = s
				break
			}
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m := newScreen(ctx, a, start)
	profile := colorprofile.ANSI256
	if a.TrueColor {
		profile = colorprofile.TrueColor
	}
	if !a.Color {
		profile = colorprofile.ASCII
	}
	_, err := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(a.In), tea.WithOutput(a.Out), tea.WithColorProfile(profile)).Run()
	return err
}
func (m *screen) Init() tea.Cmd { return tea.Batch(m.connect(), ticker(), tea.RequestBackgroundColor) }
func (m *screen) active() *feed {
	if m.pane == replies {
		return &m.thread
	}
	return &m.main
}
func (m *screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch x := msg.(type) {
	case tea.BackgroundColorMsg:
		if x.Color != nil {
			m.light = !x.IsDark()
		}
	case tea.WindowSizeMsg:
		m.w, m.h = x.Width, x.Height
		m.input.SetWidth(max(8, x.Width-7))
	case arrived:
		m.busy = ""
		m.writing = false
		m.navigating = false
		return m, x(m)
	case poll:
		var refresh tea.Cmd
		if !m.paused && m.busy == "" && m.room.ID != "" && m.active().cursor == "" && m.mode == "" {
			refresh = m.read(m.room, m.active().root, "", true, false)
		}
		return m, tea.Batch(ticker(), refresh)
	case tea.KeyPressMsg:
		return m, m.key(x)
	default:
		if m.mode != "" && m.mode != "help" && !m.writing {
			var cmd tea.Cmd
			before := m.input.Value()
			m.input, cmd = m.input.Update(msg)
			if before != m.input.Value() {
				m.suggest()
			}
			return m, cmd
		}
	}
	return m, nil
}

func failed(err error) arrived {
	return func(m *screen) tea.Cmd {
		m.notice = err.Error()
		return nil
	}
}

// Each workspace client owns mutable caches. Exactly one API job runs at a time.
// Commands capture request values only. All UI changes run on Update.
func (m *screen) connect() tea.Cmd {
	c, err := m.app.service()
	if err != nil {
		m.notice = "Login needed · run x_slack login " + m.app.active.Alias + "   [ ] switch workspace"
		return nil
	}
	m.client = c
	m.busy = "Loading conversations"
	m.navigating = true
	ctx := m.ctx
	return func() tea.Msg {
		d, err := loadDirectory(ctx, c)
		if err != nil {
			return failed(err)
		}
		return arrived(func(m *screen) tea.Cmd {
			m.dir = d
			m.side = max(0, min(m.side, len(d.channels)-1))
			m.notice = d.warning
			if m.mode != "" {
				m.suggest()
			}
			target := m.start
			m.start = ""
			if target == "" {
				target = m.last[m.app.active.Team]
			}
			if target != "" && m.mode == "" {
				if ch, found := m.channel(target); found {
					return m.read(ch, "", "", false, false)
				}
				m.notice = "Conversation unavailable · Ctrl+K to switch"
			}
			return nil
		})
	}
}
func loadDirectory(ctx context.Context, c *api.Client) (directory, error) {
	d := directory{names: map[string]api.User{}, emoji: slices.Clone(standardEmoji)}
	scopes, err := c.Permissions(ctx)
	if err != nil {
		return d, err
	}
	d.scopes = scopes
	d.self = c.Self()
	types, err := channelTypes(ctx, c)
	if err != nil {
		return d, err
	}
	if slices.Contains(scopes, "im:read") {
		types += ",im"
	}
	if slices.Contains(scopes, "mpim:read") {
		types += ",mpim"
	}
	q := api.Query{Kind: "channels", Types: types, Limit: 100}
	seen := map[string]bool{}
	for {
		page, err := c.Read(ctx, q, false)
		if err != nil {
			return d, err
		}
		d.channels = append(d.channels, page.Channels...)
		if page.Next == "" {
			break
		}
		if seen[page.Next] || len(seen) >= 99 {
			return d, errors.New("could not complete the conversation list")
		}
		seen[page.Next] = true
		q.Cursor = page.Next
	}
	if len(scopes) == 0 || slices.Contains(scopes, "users:read") {
		d.users, err = c.People(ctx, false)
		if err != nil {
			d.warning = "Names unavailable · " + err.Error()
		}
		for _, u := range d.users {
			d.names[u.ID] = u
		}
	} else {
		d.warning = "Usernames and @ suggestions require users:read"
	}
	if slices.Contains(scopes, "usergroups:read") {
		d.groups, err = c.Groups(ctx)
		if err != nil {
			d.warning = "User groups unavailable · " + err.Error()
		}
	}
	if slices.Contains(scopes, "emoji:read") {
		if names, err := c.Emoji(ctx); err == nil {
			d.emoji = append(d.emoji, names...)
		}
	}
	slices.SortStableFunc(d.channels, func(a, b api.Channel) int {
		if (a.User == "") != (b.User == "") {
			if a.User == "" {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(d.label(a)), strings.ToLower(d.label(b)))
	})
	return d, nil
}
func (m *screen) channel(name string) (api.Channel, bool) {
	for _, ch := range m.dir.channels {
		if name == ch.ID || ch.Name != "" && strings.EqualFold(strings.TrimPrefix(name, "#"), ch.Name) || ch.User != "" && strings.EqualFold(name, m.dir.label(ch)) {
			return ch, true
		}
	}
	if conversationID.MatchString(name) {
		return api.Channel{ID: name}, true
	}
	return api.Channel{}, false
}
func (m *screen) switchTeam(who string) tea.Cmd {
	if m.busy != "" {
		return nil
	}
	if err := m.app.choose(who); err != nil {
		m.notice = err.Error()
		return nil
	}
	m.room = api.Channel{}
	m.main, m.thread = feed{}, feed{}
	m.side, m.pane = 0, sidebar
	m.dir = directory{}
	m.members = nil
	m.client = nil
	m.paused = false
	m.notice = ""
	m.start = ""
	m.closeBox()
	return m.connect()
}
func (m *screen) read(ch api.Channel, root, cursor string, background, compose bool) tea.Cmd {
	if m.busy != "" || ch.ID == "" || m.client == nil {
		return nil
	}
	c, ctx := m.client, m.ctx
	q := api.Query{Kind: "history", Channel: ch.ID, Limit: 15, Cursor: cursor}
	if root != "" {
		q.Kind = "thread"
		q.TS = root
	}
	m.busy = "Syncing"
	if !background {
		m.navigating = true
		m.notice = ""
	}
	return func() tea.Msg {
		page, err := c.Read(ctx, q, true)
		if err != nil {
			return arrived(func(m *screen) tea.Cmd {
				m.paused = true
				m.notice = err.Error() + " · F5 to retry"
				return nil
			})
		}
		rows := slices.Clone(page.Messages)
		if root == "" {
			slices.Reverse(rows)
		}
		return arrived(func(m *screen) tea.Cmd {
			if background && (m.room.ID != ch.ID || root != "" && m.thread.root != root || m.mode != "") {
				return nil
			}
			m.paused = false
			f := &m.main
			if root != "" {
				f = &m.thread
			}
			next := feed{rows: rows, selected: max(0, len(rows)-1), root: root, cursor: cursor, next: page.Next}
			if ch.ID == m.room.ID && root == f.root && cursor == f.cursor {
				next.unread = f.unread
				if len(f.rows) > 0 && len(rows) > 0 {
					last := f.rows[len(f.rows)-1].TS
					if last != rows[len(rows)-1].TS && next.unread == "" {
						for _, row := range rows {
							if row.TS > last && (m.dir.self == "" || row.User != m.dir.self) {
								next.unread = row.TS
								break
							}
						}
					}
					if f.selected != len(f.rows)-1 || m.mode != "" || m.pane == sidebar {
						for i, r := range rows {
							if r.TS == f.current().TS {
								next.selected = i
								next.offset = f.offset
								break
							}
						}
					}
				}
			}
			*f = next
			if !background {
				if m.room.ID != ch.ID {
					m.members = nil
				}
				m.room = ch
				m.last[m.app.active.Team] = ch.ID
				for i, v := range m.dir.channels {
					if v.ID == ch.ID {
						m.side = i
						break
					}
				}
				if root == "" {
					m.thread = feed{}
					m.pane = timeline
				} else {
					m.pane = replies
				}
			}
			if compose {
				return m.write("")
			}
			return nil
		})
	}
}
func (m *screen) openDM(name string) tea.Cmd {
	if m.busy != "" || m.client == nil {
		return nil
	}
	c, ctx := m.client, m.ctx
	m.busy = "Opening direct message"
	m.navigating = true
	return func() tea.Msg {
		uid, err := c.Resolve(ctx, name)
		if err != nil {
			return failed(err)
		}
		id, err := c.DM(ctx, uid)
		if err != nil {
			return failed(err)
		}
		return arrived(func(m *screen) tea.Cmd {
			ch := api.Channel{ID: id, User: uid}
			if _, ok := m.channelInList(id); !ok {
				m.dir.channels = append(m.dir.channels, ch)
			}
			return m.read(ch, "", "", false, false)
		})
	}
}
func (m *screen) channelInList(id string) (int, bool) {
	i := slices.IndexFunc(m.dir.channels, func(ch api.Channel) bool { return ch.ID == id })
	return i, i >= 0
}
func (m *screen) openThread(compose bool) tea.Cmd {
	if m.pane == replies && compose {
		return m.write("")
	}
	row := m.active().current()
	if row.TS == "" {
		return nil
	}
	root := row.ThreadTS
	if root == "" {
		root = row.TS
	}
	return m.read(m.room, root, "", false, compose)
}
func (m *screen) draftKey() string {
	return fmt.Sprintf("%s/%s/%s", m.app.active.Team, m.room.ID, m.active().root)
}
