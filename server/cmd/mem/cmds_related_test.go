package main

import (
	"strings"
	"testing"
)

func TestFormatMarkdown_WithResults(t *testing.T) {
	resp := relatedResp{
		FileID: "f1",
		Related: []relatedHit{
			{FileID: "f2", Name: "notes.md", Path: "/Docs", Type: "same_topic", Score: 0.95},
			{FileID: "f3", Name: "photo.jpg", Path: "/Photos", Type: "same_event", Score: 0.87},
			{FileID: "f4", Name: "contract.pdf", Path: "/Work", Type: "same_person", Score: 0.72},
		},
	}
	got := formatMarkdown(resp)

	// Should have a header row
	if !strings.Contains(got, "| # | Score | Type | Name | Path |") {
		t.Fatalf("missing table header:\n%s", got)
	}

	// Should have a separator row
	if !strings.Contains(got, "|---|-------|------|------|------|") {
		t.Fatalf("missing table separator:\n%s", got)
	}

	// Should list all related files
	for _, want := range []string{"0.950", "same_topic", "notes.md", "/Docs"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in output:\n%s", want, got)
		}
	}
}

func TestFormatMarkdown_EmptyResults(t *testing.T) {
	resp := relatedResp{
		FileID:  "f1",
		Related: nil,
		Note:    "file not found",
	}
	got := formatMarkdown(resp)
	if !strings.Contains(got, "no related") {
		t.Fatalf("expected 'no related' note, got: %s", got)
	}
}

func TestFormatMarkdown_EmptyNoNote(t *testing.T) {
	resp := relatedResp{
		FileID:  "f1",
		Related: []relatedHit{},
	}
	got := formatMarkdown(resp)
	if !strings.Contains(got, "no related files") {
		t.Fatalf("expected 'no related files', got: %s", got)
	}
}
