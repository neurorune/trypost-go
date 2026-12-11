package app

import (
	"reflect"
	"testing"
)

const testNoteUser = "11111111-1111-1111-1111-111111111111"

func TestNoteParts(t *testing.T) {
	people := []notePerson{{ID: testNoteUser, Name: "Ada"}}
	body := "hi @[user:" + testNoteUser + "] and @[everyone]!"
	got := noteParts(body, people)
	want := []any{
		map[string]any{"type": "text", "text": "hi "},
		map[string]any{"type": "mention", "id": testNoteUser, "name": "Ada"},
		map[string]any{"type": "text", "text": " and "},
		map[string]any{"type": "everyone"},
		map[string]any{"type": "text", "text": "!"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parts = %#v", got)
	}
}

func TestNoteDropsMentionsOutsideAudience(t *testing.T) {
	people := []notePerson{{ID: testNoteUser, Name: "Ada"}}
	body := "hi @[user:" + testNoteUser + "] and @[user:22222222-2222-2222-2222-222222222222] @[everyone]"
	got := noteWithoutMentionsOutside(body, people)
	want := "hi @[user:" + testNoteUser + "] and  @[everyone]"
	if got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestNoteMentionIDs(t *testing.T) {
	body := "@[user:" + testNoteUser + "] @[user:22222222-2222-2222-2222-222222222222] @[user:" + testNoteUser + "] @[everyone]"
	got := noteMentionIDs(body)
	want := []string{testNoteUser, "22222222-2222-2222-2222-222222222222"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ids = %#v", got)
	}
}

func TestNoteMentionNameMissing(t *testing.T) {
	parts := noteParts("@[user:"+testNoteUser+"]", nil)
	want := map[string]any{"type": "mention", "id": testNoteUser, "name": nil}
	if !reflect.DeepEqual(parts, []any{want}) {
		t.Fatalf("parts = %#v", parts)
	}
}
