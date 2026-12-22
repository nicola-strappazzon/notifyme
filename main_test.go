package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExecCommand(t *testing.T) {
	tests := []struct {
		command  string
		stdout   string
		exitcode int
	}{
		{"echo foo | tr f b", "boo\n", 0},
		{"echo bar; exit 3", "bar\n", 3},
	}

	for _, tt := range tests {
		stdout, exitcode := exec_command(tt.command)
		if stdout != tt.stdout || exitcode != tt.exitcode {
			t.Errorf("exec_command(%q) = %q, %d; want %q, %d", tt.command, stdout, exitcode, tt.stdout, tt.exitcode)
		}
	}
}

func TestGetColor(t *testing.T) {
	for exitcode, want := range map[int]string{0: "good", 1: "danger", 127: "danger"} {
		if got := get_color(exitcode); got != want {
			t.Errorf("get_color(%d) = %q; want %q", exitcode, got, want)
		}
	}
}

func TestDuration(t *testing.T) {
	if got := duration("2018-06-14 23:59:30", "2018-06-15 00:01:00"); got != 90 {
		t.Errorf("duration() = %d; want 90", got)
	}
}

func TestClearStdout(t *testing.T) {
	for in, want := range map[string]string{"": "\n", "a": "\na\n", "\na\n": "\na\n"} {
		if got := clear_stdout(in); got != want {
			t.Errorf("clear_stdout(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestLookupEnv(t *testing.T) {
	t.Setenv("NOTIFYME_TEST", "foo")
	if got := lookup_env("NOTIFYME_TEST", "bar"); got != "foo" {
		t.Errorf("defined variable = %q; want foo", got)
	}
	if got := lookup_env("NOTIFYME_TEST_UNDEFINED", "bar"); got != "bar" {
		t.Errorf("undefined variable = %q; want bar", got)
	}
}

func setSlack(t *testing.T, url, token string) {
	oldURL, oldToken := SLACK_URL, SLACK_TOKEN
	t.Cleanup(func() { SLACK_URL, SLACK_TOKEN = oldURL, oldToken })
	SLACK_URL, SLACK_TOKEN = url, token
}

func TestSlackHook(t *testing.T) {
	var got Message
	var path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	setSlack(t, server.URL+"/", "token")

	msg := &Message{Text: "hello", Channel: "alerts"}
	msg.AddAttachment(&Attachment{Color: "good", Text: "done"})

	if code := slack_hook(msg); code != http.StatusOK {
		t.Errorf("response code = %d; want 200", code)
	}
	if path != "/token" {
		t.Errorf("path = %q; want /token", path)
	}
	if got.Text != "hello" || got.Channel != "alerts" || len(got.Attachments) != 1 || got.Attachments[0].Text != "done" {
		t.Errorf("unexpected message: %+v", got)
	}
}

func TestWithoutURL(t *testing.T) {
	setSlack(t, "http://127.0.0.1:0/", "secret")
	_, err := http.Get(SLACK_URL + SLACK_TOKEN)
	if err == nil {
		t.Fatal("expected an error")
	}
	if got := without_url(err).Error(); strings.Contains(got, "secret") {
		t.Errorf("error leaks the token: %s", got)
	}
}

// An unreachable Slack must not crash the program.
func TestSlackHookUnreachable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	setSlack(t, server.URL+"/", "token")

	if code := slack_hook(&Message{Text: "hello"}); code != 0 {
		t.Errorf("response code = %d; want 0", code)
	}
}
