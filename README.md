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

## Conversation commands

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
| [Reactions](https://docs.slack.dev/reference/methods/reactions.add/) | `reactions:write` |
| Workspace emoji names | `emoji:read`. Standard emoji work without this scope. |
| Private channels | `groups:read`, `groups:history` |
| Existing DMs | `im:read`, `im:history` |
| Open a new DM | `im:write` |
| Group DMs | `mpim:read`, `mpim:history` |

## Daily use

Start `x_slack` and type `ws`, `use 2`, then `channels`. Use `switch 1` to return. You can also type `login` inside the prompt and choose a workspace when asked. A successful login selects the workspace for that session. For a single PowerShell command use `x_slack -w 2 channels`. The numbers are local shortcuts. Tokens stay bound to team IDs.

- `x_slack` opens the first workspace. `use NAME` or `-w NAME` selects a workspace for the session. Names are matched exactly, ignoring case. `status` checks local credential availability.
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

Tests use fake HTTP responses and injected I/O. The benchmarks measure in-process reads with and without a cache hit, excluding Internet latency. Command design follows the [GitHub CLI guide](https://github.com/cli/cli/blob/trunk/docs/command-development.md), with a [go-prompt](https://github.com/c-bata/go-prompt) REPL and thread workflow informed by [slack-tui](https://github.com/kurenn/slack-tui). For a signed commit with a DCO sign-off, use `git commit -S -s`.
