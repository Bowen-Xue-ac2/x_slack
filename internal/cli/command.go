package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Bowen-Xue-ac2/x_slack/internal/api"
	"github.com/Bowen-Xue-ac2/x_slack/internal/console"
	"github.com/spf13/cobra"
)

type App struct {
	console.Streams
	Credentials          console.Credentials
	Transport            http.RoundTripper
	Workspaces           func() ([]Workspace, error)
	sessions             []*session
	active               *session
	explicit, loop, demo bool
}
type options struct {
	json, fresh, demo bool
	alias             string
}

func New(s console.Streams) *App {
	return &App{Streams: s, Credentials: console.Keychain(), Workspaces: loadWorkspaces}
}
func (a *App) Execute(ctx context.Context, args []string) error {
	root := a.command()
	root.SetArgs(args)
	root.SetIn(a.In)
	root.SetOut(a.Out)
	root.SetErr(a.Err)
	return root.ExecuteContext(ctx)
}

func (a *App) command() *cobra.Command {
	var opt options
	root := &cobra.Command{Use: "x_slack", Short: "Conversations and threads across Slack workspaces", Version: "0.1.0", SilenceErrors: true, SilenceUsage: true, Args: cobra.NoArgs}
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().BoolVar(&opt.demo, "demo", a.demo, "use two in-memory example workspaces")
	root.PersistentFlags().StringVarP(&opt.alias, "workspace", "w", "", "select a workspace by alias or team ID")
	root.PersistentFlags().BoolVar(&opt.json, "json", false, "structured output for reads and posts")
	root.PersistentFlags().BoolVar(&opt.fresh, "fresh", false, "bypass the session read cache")
	root.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		if cmd.Name() == "help" {
			return nil
		}
		return a.configure(opt.demo, opt.alias)
	}
	root.RunE = func(cmd *cobra.Command, _ []string) error {
		if a.loop {
			return cmd.Help()
		}
		return a.repl(cmd.Context(), root)
	}
	add := func(use, desc string, args cobra.PositionalArgs, run func(*cobra.Command, []string) error) *cobra.Command {
		cmd := &cobra.Command{Use: use, Short: desc, Args: args, RunE: run}
		root.AddCommand(cmd)
		return cmd
	}
	add("workspaces", "Show local aliases and team IDs", cobra.NoArgs, func(cmd *cobra.Command, _ []string) error {
		var items []Workspace
		for _, s := range a.sessions {
			items = append(items, s.Workspace)
			if !opt.json {
				mark := " "
				if s == a.active {
					mark = a.Paint("114", "›")
				}
				fmt.Fprintln(a.Out, mark, a.Paint("81", s.Alias), a.Paint("147", s.Team))
			}
		}
		if opt.json {
			return json.NewEncoder(a.Out).Encode(items)
		}
		return nil
	})
	add("use NAME", "Switch workspace in this session", cobra.ExactArgs(1), func(cmd *cobra.Command, args []string) error {
		if !a.loop {
			return errors.New("use -w NAME for a single command, or run use inside x_slack")
		}
		if err := a.choose(args[0]); err != nil {
			return err
		}
		fmt.Fprintln(a.Out, "Workspace", a.active.Alias)
		return nil
	})
	add("status", "Check local credentials without connecting", cobra.NoArgs, func(cmd *cobra.Command, _ []string) error {
		if a.demo {
			fmt.Fprintln(a.Out, "Demo · offline")
			return nil
		}
		if _, err := a.service(); err != nil {
			return err
		}
		fmt.Fprintln(a.Out, a.active.Alias, "· credential found · not checked online")
		return nil
	})
	add("login", "Verify a workspace token and save it in the OS credential store", cobra.NoArgs, func(cmd *cobra.Command, _ []string) error {
		if a.demo {
			return errors.New("login is disabled in demo mode")
		}
		if !a.explicit {
			return errors.New("select a workspace with -w NAME or use NAME before login")
		}
		s := a.active
		fmt.Fprintln(a.Err, s.Alias, s.Team)
		err := a.Credentials.Login(a.Streams, s.Team, s.variable(), func(secret string) error {
			return api.New(s.Team, secret, a.Transport).Verify(cmd.Context())
		})
		if err == nil {
			s.client = nil
			s.last = nil
			s.next = ""
			clear(s.channels)
		}
		return err
	})
	for _, spec := range []struct {
		use, desc string
		args      cobra.PositionalArgs
		limit     int
	}{
		{"channels", "List available conversations", cobra.NoArgs, 100},
		{"history CHANNEL", "Read recent messages", cobra.ExactArgs(1), 15},
		{"thread CHANNEL PARENT_TS | LINK", "Read a thread, including its parent", cobra.RangeArgs(1, 2), 15},
	} {
		var q api.Query
		cmd := add(spec.use, spec.desc, spec.args, func(cmd *cobra.Command, args []string) error {
			q.Kind = cmd.Name()
			if len(args) > 0 {
				ch, err := a.active.channel(args[0])
				if err != nil {
					return err
				}
				if q.Kind == "history" {
					q.Channel = ch
				} else {
					q.Channel, q.TS, err = api.ThreadRef(append([]string{ch}, args[1:]...))
					if err != nil {
						return err
					}
				}
			}
			return a.display(cmd.Context(), q, opt)
		})
		cmd.Flags().IntVarP(&q.Limit, "limit", "n", spec.limit, "results per request (1–200, Slack may cap this)")
		cmd.Flags().StringVar(&q.Cursor, "cursor", "", "next_cursor from the previous response")
		if cmd.Name() == "channels" {
			cmd.Flags().StringVar(&q.Types, "types", "public_channel", "comma-separated public_channel,private_channel,im,mpim")
		}
	}
	for _, name := range []string{"next", "refresh"} {
		desc := "Fetch the next page for this workspace"
		if name == "refresh" {
			desc = "Reload the last read in this workspace"
		}
		add(name, desc, cobra.NoArgs, func(cmd *cobra.Command, _ []string) error {
			s := a.active
			if s.last == nil {
				return errors.New("open channels, history or a thread first")
			}
			q := *s.last
			if name == "next" {
				if s.next == "" {
					return errors.New("no next page")
				}
				q.Cursor = s.next
			} else {
				opt.fresh = true
			}
			return a.display(cmd.Context(), q, opt)
		})
	}
	for _, spec := range []struct {
		use, desc string
		n         int
	}{
		{"post CHANNEL TEXT...", "Preview a message in a conversation", 2},
		{"reply CHANNEL PARENT_TS TEXT...", "Preview a thread reply without broadcasting", 3},
	} {
		var apply bool
		cmd := add(spec.use, spec.desc, cobra.MinimumNArgs(spec.n), func(cmd *cobra.Command, args []string) error {
			channel, err := a.active.channel(args[0])
			if err != nil {
				return err
			}
			post := api.Post{Channel: channel, Text: strings.Join(args[spec.n-1:], " ")}
			if spec.n == 3 {
				post.TS = args[1]
			}
			if err := post.Validate(); err != nil {
				return err
			}
			return a.submit(cmd.Context(), post, apply, opt.json)
		})
		cmd.Flags().BoolVar(&apply, "apply", false, "send to the explicitly selected workspace")
	}
	return root
}

func (a *App) submit(ctx context.Context, post api.Post, apply, jsonOut bool) error {
	alias := a.active.Alias
	if !apply {
		if jsonOut {
			return json.NewEncoder(a.Out).Encode(map[string]any{"workspace": alias, "preview": post})
		}
		fmt.Fprintln(a.Out, a.Paint("221", "Preview"), alias, post.Channel, post.TS)
		fmt.Fprintln(a.Out, console.Safe(post.Text))
		fmt.Fprintln(a.Out, "Preview only · select the workspace and add --apply to send.")
		return nil
	}
	if !a.explicit {
		return errors.New("choose the destination with -w NAME or use NAME before sending")
	}
	c, err := a.service()
	if err != nil {
		return err
	}
	ts, err := c.Send(ctx, post)
	if err != nil {
		return err
	}
	if jsonOut {
		return json.NewEncoder(a.Out).Encode(map[string]string{"workspace": alias, "ts": ts})
	}
	fmt.Fprintln(a.Out, a.Paint("114", "Sent"), alias, post.Channel, ts)
	return nil
}
