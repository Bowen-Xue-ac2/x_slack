package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
)

// All demo traffic stays inside this process.
func Demo(team, name string) *Client {
	return New(team, "offline", &example{team: team, messages: []Message{
		{TS: "1750000000.000001", User: "U01", Text: "Welcome to " + name, Replies: 1},
		{TS: "1750000000.000002", ThreadTS: "1750000000.000001", User: "U02", Text: "Here is the launch checklist."},
	}})
}

type example struct {
	team     string
	messages []Message
}

func (e *example) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		defer req.Body.Close()
	}
	r := response{OK: true}
	q := req.URL.Query()
	switch req.URL.Path {
	case "/api/auth.test":
		r.Team = e.team
	case "/api/conversations.list":
		r.Channels = []Channel{{ID: "C01", Name: "general"}}
	case "/api/conversations.history", "/api/conversations.replies":
		r.Messages = []Message{}
		for _, m := range e.messages {
			if (q.Get("ts") == "" && m.ThreadTS == "") || (q.Get("ts") != "" && (m.TS == q.Get("ts") || m.ThreadTS == q.Get("ts"))) {
				r.Messages = append(r.Messages, m)
			}
		}
		if q.Get("channel") != "C01" {
			r.OK = false
			r.Error = "channel_not_found"
		}
	case "/api/chat.postMessage":
		var post Post
		if err := json.NewDecoder(req.Body).Decode(&post); err != nil {
			return nil, err
		}
		if post.Channel != "C01" {
			r.OK = false
			r.Error = "channel_not_found"
			break
		}
		r.TS = strconv.Itoa(1750000000+len(e.messages)) + ".000001"
		if post.TS != "" {
			for i, m := range e.messages {
				if m.TS == post.TS {
					e.messages[i].Replies++
				}
			}
		}
		e.messages = append(e.messages, Message{TS: r.TS, ThreadTS: post.TS, User: "U03", Text: post.Text})
	default:
		r.OK = false
	}
	data, err := json.Marshal(r)
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, err
}
