# x_slack

Work with Slack channels, messages and threads from a single prompt. Each workspace has its own verified team ID, credential, cached reads, channel names and pagination state.

## Try two workspaces offline

With Go 1.26 or newer, build from this directory.

```powershell
go build -o x_slack.exe .
.\x_slack.exe --demo
```

Enter these commands at the prompt. Demo messages are kept in memory until exit.

```text
workspaces
use blue
channels
history #general
thread C01 1750000000.000001
reply C01 1750000000.000001 "Looks good" --apply
refresh
use green
history C01
exit
```

Tab completes commands, aliases and previously listed channel names. Up and Down recall input in this session. Quote arguments that contain spaces. Run `x_slack --help` to list one-shot commands.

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

## Daily use

Start `x_slack` and type `ws`, `use 2`, then `channels`. Use `switch 1` to return. You can also type `login` inside the prompt and choose a workspace when asked. A successful login selects the workspace for that session. For a single PowerShell command use `x_slack -w 2 channels`. The numbers are local shortcuts. Tokens stay bound to team IDs.

- `x_slack` opens the first workspace. `use NAME` or `-w NAME` selects a workspace for the session. Names are matched exactly, ignoring case. `status` checks local credential availability.
- `channels` defaults to public channels. Try `channels --types public_channel,private_channel,im,mpim` when your token has the corresponding scopes. After listing channels, use `history #general` or supply the conversation ID directly.
- `thread CHANNEL PARENT_TS` accepts the exact timestamp from history. `thread LINK` also accepts a Slack message permalink. Reply links use the parent timestamp. Timestamps are never converted to floating point.
- `next` follows the cursor even if the previous page was empty. One-shot commands accept `--cursor`. `--json` preserves the next cursor. `refresh` or `--fresh` bypasses cached results. Channel lists are cached in memory for 60 seconds, history and threads for 5 seconds. Exiting drops the cache.
- `post CHANNEL TEXT` and `reply CHANNEL PARENT_TS TEXT` preview by default. Sending requires `--apply` and an explicitly chosen workspace when multiple workspaces are configured. Replies stay in the thread. After an ambiguous timeout, check Slack before resending.

The client uses the [Conversations API](https://docs.slack.dev/apis/web-api/using-the-conversations-api/) and [chat.postMessage](https://docs.slack.dev/reference/methods/chat.postMessage/). It loads a page at a time, authenticates once per workspace per process, and reports rate limits without replaying writes.

## Development

```sh
go test ./...
go vet ./...
go test -bench . -benchmem ./internal/api
```

Tests use fake HTTP responses and injected I/O. The benchmarks measure in-process reads with and without a cache hit, excluding Internet latency. Command design follows the [GitHub CLI guide](https://github.com/cli/cli/blob/trunk/docs/command-development.md), with a [go-prompt](https://github.com/c-bata/go-prompt) REPL and thread workflow informed by [slack-tui](https://github.com/kurenn/slack-tui). For a signed commit with a DCO sign-off, use `git commit -S -s`.
