package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/Bowen-Xue-ac2/x_slack/internal/api"
	"github.com/Bowen-Xue-ac2/x_slack/internal/console"
	"github.com/spf13/cobra"
)

func (a *App) display(ctx context.Context, q api.Query, opt options) error {
	c, err := a.service()
	if err != nil {
		return err
	}
	page, err := c.Read(ctx, q, opt.fresh)
	if err != nil {
		return err
	}
	s := a.active
	s.last = &q
	s.next = page.Next
	for _, ch := range page.Channels {
		if ch.Name != "" && ch.Name == console.Safe(ch.Name) && !strings.ContainsAny(ch.Name, " \t\n") {
			s.channels["#"+ch.Name] = ch.ID
		}
	}
	if opt.json {
		return json.NewEncoder(a.Out).Encode(page)
	}
	for _, ch := range page.Channels {
		name := "#" + ch.Name
		if ch.Name == "" {
			name = "@" + ch.User
		}
		marker := ""
		if ch.Private {
			marker = a.Paint("221", " private")
		}
		fmt.Fprintf(a.Out, "%s  %s%s\n", a.Paint("147", console.Safe(ch.ID)), a.Paint("81", console.Safe(name)), marker)
	}
	for _, m := range page.Messages {
		who := m.User
		if who == "" {
			who = m.Bot
		}
		marker := ""
		if m.Replies > 0 {
			marker = a.Paint("221", fmt.Sprintf("  ↳ %d", m.Replies))
		}
		if m.ThreadTS != "" && m.ThreadTS != m.TS {
			marker = a.Paint("147", "  ↳ "+console.Safe(m.ThreadTS))
		}
		fmt.Fprintf(a.Out, "%s  %s%s\n  %s\n", a.Paint("147", console.Safe(m.TS)), a.Paint("81", console.Safe(who)), marker, strings.ReplaceAll(console.Safe(m.Text), "\n", "\n  "))
	}
	if len(page.Channels)+len(page.Messages) == 0 {
		fmt.Fprintln(a.Out, "No results on this page.")
	}
	if page.Next != "" {
		if a.loop {
			fmt.Fprintln(a.Err, "More results · next")
		} else {
			fmt.Fprintln(a.Err, "--cursor", console.Safe(page.Next))
		}
	} else if page.More {
		fmt.Fprintln(a.Err, "Slack reports more items without a cursor. Results may be incomplete.")
	}
	return nil
}

func (a *App) repl(ctx context.Context, root *cobra.Command) error {
	a.loop = true
	defer func() { a.loop = false }()
	prefix := func() string {
		title := "x_slack"
		if a.demo {
			title += " / demo"
		}
		return title + " / " + a.active.Alias
	}
	if a.TTY {
		fmt.Fprintf(a.Out, "%s  %s  %s\n", a.Paint("81", "x_slack"), a.Paint("147", fmt.Sprintf("%d workspaces", len(a.sessions))), a.Paint("221", "Tab · ↑↓ · help · exit"))
		a.workspaceList()
		fmt.Fprintln(a.Out, "  channels    history ID    thread ID TS")
	}
	return a.Loop(prefix, func(words []string) []console.Hint {
		var h []console.Hint
		if len(words) == 0 {
			for _, c := range root.Commands() {
				if c.IsAvailableCommand() {
					h = append(h, console.Hint{Text: c.Name(), Description: c.Short})
				}
			}
			return append(h, console.Hint{Text: "exit", Description: "Close session"})
		}
		if len(words) != 1 {
			return nil
		}
		switch words[0] {
		case "use", "switch", "login", "-w", "--workspace":
			for _, s := range a.sessions {
				h = append(h, console.Hint{Text: s.Alias, Description: s.Team})
			}
		case "history", "thread", "post", "reply":
			for name, id := range a.active.channels {
				h = append(h, console.Hint{Text: name, Description: console.Safe(id)})
			}
			sort.Slice(h, func(i, j int) bool { return h[i].Text < h[j].Text })
		}
		return h
	}, func(args []string) error { return a.Execute(ctx, args) })
}
