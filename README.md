# x_slack

Interactive sessions use the X_mail Dark+ palette by default, including when the host sets `NO_COLOR=1`. Run `x_slack --no-color` to disable styling. Redirected output, pipelines and JSON stay free of theme codes.

Browse Slack channels, direct messages and threads in a full-screen terminal client or use the command-line interface. Each workspace has its own verified team ID, credential, cached reads, channel names and pagination state.

## Try two workspaces offline

With Go 1.26 or newer, build from this directory.

```powershell
go build -o x_slack.exe .
.\x_slack.exe --demo
```

Select a channel with the arrow keys and Enter. Press `i` and type `Hello @`. Pick a name with ↓ and Tab. Press Enter again to send in the demo. Demo messages are kept in memory until exit.

## Full-screen controls

Run `x_slack -w 2 -c general` to start in a channel. Without `-w` the full-screen client prefers the first configured credential. The top bar shows the workspace. The bottom bar identifies the conversation or thread receiving your message. A terminal narrower than 74 columns shows the sidebar on demand.

| Keys | Action |
| --- | --- |
| `Ctrl+K` or `Ctrl+T` | Find a conversation or person by name or ID. Enter opens the selection. |
| `[` and `]` | Switch workspaces. Alt+1/2 and Ctrl+1/2 also work in terminals that forward them. |
| `j` / `k` or ↓ / ↑ | Select a conversation or message. Tab changes pane. |
| `Enter` / `t` / `r` | Open a conversation, inspect the selected thread or compose a thread reply. |
| `i` / `Enter` / `Alt+Enter` | Write to the focused pane, send, or add a new line. |
| `@`, `#`, `:`, `/` | Complete a username, channel, emoji or command. Use arrows to select and Tab or Enter to insert. While suggestions are open, Enter accepts the suggestion only. |
| `d` / `a` / `e` | Browse DMs, react to a message or edit your own text. |
| `F5` / `n` / `PgUp` / `PgDn` | Reload the latest page, follow a cursor or scroll within a long message. |
| `Esc` | Dismiss suggestions, leave the composer or go back. Plain drafts stay in memory per workspace, conversation and thread. |
| `?` / `q` | Show controls or quit from normal mode. |

**Sending is live outside `--demo`.** Usernames appear alongside IDs. Use [mentions](https://slack.com/help/articles/205240127-Use-mentions-in-Slack) to notify individuals or authorized user groups. The composer follows [Slack shortcut conventions](https://slack.com/help/articles/360057554553-Use-shortcuts-to-take-actions-in-Slack) for `/msg @name text`, `/msg #channel text`, `/dm`, `/people`, `/browse` and `/shortcuts`. The client implements its own command list. `/search` searches the loaded page. `/cd`, `/use`, `/thread`, `/reply`, `/members`, `/task`, `/react` and `/unreact` are local controls.

The latest page of the active conversation refreshes every 25 seconds while idle. New-message dividers reflect changes seen in this session. A failed refresh pauses polling until the next successful read. Open the thread pane on wider terminals or use Esc to return on narrow terminals.

## Line mode

Run `x_slack --demo --line` for the original prompt. Piped input and one-shot commands keep the command-line interface. Try these commands in line mode.

```text
ws
use 2
permissions
ls
cd 1
members
chat
It's ready @alex :wave:
/thread 1
Can you check this?
/react 2 eyes
/task @sam 2027-01-15 Review the launch plan
/refresh
/stop
cd ..
pwd
cd /
use 1
exit
```

Tab completes commands, aliases and previously listed channel names. Up and Down recall input in this session. Quote arguments that contain spaces. Run `x_slack --help` to list one-shot commands.

### Line-mode commands

Select the workspace first. The prompt shows the active destination. A channel list, conversation and thread correspond to three levels of navigation. Use `refresh` for incoming messages. There is no background polling.

| At the prompt | Behavior |
| --- | --- |
| `ls`, `ls private`, `ls dm`, `ls group`, `ls all` | List the current view or switch to a conversation list. The root includes private channels when the token has `groups:read`. Use `ls public` for public channels alone. |
| `cd 1` or `1` | Enter a numbered conversation. On a message, enter its thread. |
| `cd #general`, `cd C01` | Enter by listed channel name or conversation ID. |
| `pwd`, `..`, `cd /`, `cd -` | Show the path, go up, return to the channel list or revisit the previous view. |
| `people alex`, `members` | Look up people in the workspace or current channel. Tab completes loaded handles. Use a Slack user ID if names are ambiguous. |
| `dm`, `dm 1`, `dm @alex` | List direct messages or pick one by number. Open a DM. With only DM read scopes, look up an existing conversation. |
| `send Hello @alex :wave:` | **Send immediately** to the current channel, DM or thread. Supports Slack formatting, Unicode and `@USER_ID`. Broadcast mentions are disabled. |
| `chat` | **Enter sends each line.** Use `/refresh`, `/thread 1` or `/react 2 eyes`. `/stop` returns to commands. A failed action or workspace switch leaves chat mode. |
| `thread 1`, `reply 1 Thanks` | Open the selected thread, or **send** a reply directly. A reply to a reply goes to its root. |
| `react 2 eyes`, `unreact 2 eyes` | Add or remove a reaction. Use `emoji` for common names and `emoji --custom` for workspace emoji. |
| `task @alex 2027-01-15 Review draft` | **Post** a [Block Kit](https://docs.slack.dev/block-kit/) card. `mission` is an alias. Use replies for progress and a ✅ reaction for completion. No Slack Lists record or due-date reminder is created. |
| `link 1` | Print a message permalink. |

Numbers belong to the current result page. Check them after `refresh`, `next` or changing workspaces. Confirmed sends in the current view get a number immediately. Other commands use quoted arguments when necessary. In chat mode, text is literal, including quotes. Lines starting with `/` run commands. `q`, `quit` and `exit` close the session.

## Connect your own workspaces

Create `x_slack.workspaces.json` beside the executable, or set `X_SLACK_WORKSPACES` to an equivalent JSON string. Replace these examples with the workspace IDs shown in Slack URLs such as `app.slack.com/client/T…/C…`. Aliases accept letters, digits and underscores, beginning with a letter.

```json
[
  {"alias": "blue",  "team_id": "T12345678"},
  {"alias": "green", "team_id": "T87654321"}
]
```

### Sign in

1. Run `x_slack setup`. The workspace order in the file determines the numbers. The marker `›` indicates the current choice. A saved token is checked when you connect.
2. Open [Slack apps](https://api.slack.com/apps). Choose an app installed in the first workspace or create one from scratch there. Some workspaces require admin approval.
3. In **OAuth & Permissions → User Token Scopes**, add `channels:read` and `channels:history` for public channels. Private channels, DMs and group DMs require their corresponding [conversation scopes](https://docs.slack.dev/apis/web-api/using-the-conversations-api/). Posting requires `chat:write` and access to the destination.
4. Install or reinstall the app in that workspace and copy the **User OAuth Token**. Run `x_slack login 1` and paste it at the hidden prompt. Repeat for the second installation with `x_slack login 2`. A [bot token](https://docs.slack.dev/authentication/tokens/) can also be used for conversations available to the bot.

```powershell
x_slack workspaces
x_slack login 1
x_slack login 2
x_slack -w blue channels
x_slack -w green history C12345678 --limit 10 --json
```

Use the hidden token prompt for each login. `auth.test` must return the configured team ID before a token is stored or used. Credentials live in the OS credential store under the team ID. For noninteractive use, `X_SLACK_TOKEN_BLUE` and `X_SLACK_TOKEN_GREEN` take precedence, following the uppercase alias. Never put secrets in the workspace file or command arguments.

Run `x_slack -w 2 permissions` to verify the workspace and inspect reported scopes. To add permissions, update the app's OAuth scopes, reinstall the app and repeat login for that workspace. Slack may still restrict an operation by conversation membership, workspace policy or token type.

| Feature | Additional scopes |
| --- | --- |
| Send, reply, post cards | `chat:write` |
| [Resolve mentions](https://docs.slack.dev/messaging/formatting-message-text/), list people | `users:read` |
| [User group mentions](https://docs.slack.dev/reference/methods/usergroups.list/) | `usergroups:read` |
| [Reactions](https://docs.slack.dev/reference/methods/reactions.add/) | `reactions:write` |
| Workspace emoji names | `emoji:read`. Standard emoji work without this scope. |
| Private channels | `groups:read`, `groups:history` |
| Existing DMs | `im:read`, `im:history` |
| Open a new DM | `im:write` |
| Group DMs | `mpim:read`, `mpim:history` |

## Command-line use

Start `x_slack --line` and type `ws`, `use 2`, then `channels`. Use `switch 1` to return. You can also type `login` inside the prompt and choose a workspace when asked. A successful login selects the workspace for that session. For a single PowerShell command use `x_slack -w 2 channels`. The numbers are local shortcuts. Tokens stay bound to team IDs.

- `x_slack --line` opens the first workspace. `use NAME` or `-w NAME` selects a workspace for the session. Names are matched exactly, ignoring case. `status` checks local credential availability.
- `channels` uses the same permission-aware defaults as `ls`. Start directly with `x_slack -w 2 -c general` or type `cd #general` without listing channels first. Try `channels --types public_channel,private_channel,im,mpim` when your token has the corresponding scopes. After listing channels, use `history #general` or supply the conversation ID directly.
- `thread CHANNEL PARENT_TS` accepts the exact timestamp from history. `thread LINK` also accepts a Slack message permalink. Reply links use the parent timestamp. Timestamps are never converted to floating point.
- `next` follows the cursor even if the previous page was empty. One-shot commands accept `--cursor`. `--json` preserves the next cursor. `refresh` or `--fresh` bypasses cached results. Channel lists are cached in memory for 60 seconds, history and threads for 5 seconds. Exiting drops the cache.
- The explicit-ID forms `post CHANNEL TEXT` and `reply CHANNEL PARENT_TS TEXT` preview by default. Sending with those forms requires `--apply` and an explicitly chosen workspace when multiple workspaces are configured. Replies stay in the thread. After an ambiguous timeout, check Slack before resending.

The client uses the [Conversations API](https://docs.slack.dev/apis/web-api/using-the-conversations-api/) and [chat.postMessage](https://docs.slack.dev/reference/methods/chat.postMessage/). It loads a page at a time, authenticates once per workspace per process, and reports rate limits without replaying writes.

## Development

```sh
go test ./...
go vet ./...
go test -bench . -benchmem ./internal/api
```

Tests use fake HTTP responses and injected I/O. The benchmarks measure in-process reads with and without a cache hit, excluding Internet latency. Command design follows the [GitHub CLI guide](https://github.com/cli/cli/blob/trunk/docs/command-development.md), with a Bubble Tea, Bubbles and Lip Gloss interface, a [go-prompt](https://github.com/c-bata/go-prompt) REPL and thread workflow informed by [slack-tui](https://github.com/kurenn/slack-tui). For a signed commit with a DCO sign-off, use `git commit -S -s`.
