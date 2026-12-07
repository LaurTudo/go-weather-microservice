package main

import (
	"strings"
	"testing"
)

func TestTail(t *testing.T) {
	s := "line1\nline2\nline3\nline4\n"
	got := tail(s, 12)
	if !strings.HasPrefix(got, "[... ") {
		t.Errorf("expected truncation marker, got %q", got)
	}
	if !strings.HasSuffix(got, "line4\n") {
		t.Errorf("expected to keep the end, got %q", got)
	}
	if strings.Contains(got, "line1") {
		t.Errorf("expected start to be dropped, got %q", got)
	}
	if tail(s, 1000) != s {
		t.Error("short input should be returned unchanged")
	}
}

func TestHead(t *testing.T) {
	s := "line1\nline2\nline3\nline4\n"
	got := head(s, 13)
	if !strings.HasPrefix(got, "line1\nline2\n") {
		t.Errorf("expected to keep the start on a line boundary, got %q", got)
	}
	if strings.Contains(got, "line4") {
		t.Errorf("expected end to be dropped, got %q", got)
	}
}

func TestCleanLog(t *testing.T) {
	in := "2026-11-29T10:00:00.1234567Z \x1b[31m--- FAIL: TestX\x1b[0m"
	if got := cleanLog(in); got != "--- FAIL: TestX" {
		t.Errorf("cleanLog = %q", got)
	}
}

func TestNeutralizeMentions(t *testing.T) {
	got := neutralizeMentions("ping @octocat and @org/team, mail a@b.com")
	if strings.Contains(got, " @octocat") || strings.Contains(got, " @org") {
		t.Errorf("mentions not neutralized: %q", got)
	}
	if !strings.Contains(got, "a@b.com") {
		t.Errorf("email should be left alone: %q", got)
	}
}

func TestBuildUserPromptSkipsEmptySections(t *testing.T) {
	p := BuildUserPrompt(Inputs{JobLogs: "boom"})
	if !strings.Contains(p, "<job_logs>\nboom\n</job_logs>") {
		t.Errorf("missing job_logs section: %q", p)
	}
	if strings.Contains(p, "<pr_diff>") || strings.Contains(p, "<test_output>") {
		t.Errorf("empty sections should be omitted: %q", p)
	}
}

func TestRenderCommentHasMarker(t *testing.T) {
	c := RenderComment("### Root cause\nx", Inputs{ModelID: "m", RunURL: "https://example.com/run"}, Usage{10, 5})
	if !strings.HasPrefix(c, CommentMarker) {
		t.Error("comment must start with the marker so it can be updated in place")
	}
	if !strings.Contains(c, "[failed run](https://example.com/run)") {
		t.Errorf("missing run link: %q", c)
	}
}
