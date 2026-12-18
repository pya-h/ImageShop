package main

import (
	"path/filepath"
	"testing"
)

func TestParseNumbers(t *testing.T) {
	vals, err := parseNumbers("1, 2,3;4", 4)
	if err != nil {
		t.Fatalf("parseNumbers: %v", err)
	}
	if vals[0] != 1 || vals[1] != 2 || vals[2] != 3 || vals[3] != 4 {
		t.Errorf("parseNumbers: got %v", vals)
	}
	if _, err := parseNumbers("1,2,3", 4); err == nil {
		t.Error("parseNumbers should reject wrong count")
	}
	if _, err := parseNumbers("1,x,3,4", 4); err == nil {
		t.Error("parseNumbers should reject non-numbers")
	}
}

func TestDefaultSavePath(t *testing.T) {
	if got := defaultSavePath("photos/cat.jpg"); got != "photos/cat.edited.jpg" {
		t.Errorf("defaultSavePath: got %q", got)
	}
	if got := defaultSavePath(""); got != "edited.png" {
		t.Errorf("defaultSavePath(empty): got %q", got)
	}
}

func TestApplyEditAndUndo(t *testing.T) {
	first := makeImg(2, 2, red)
	second := makeImg(2, 2, blue)
	m := newModel()
	m.setImage(first, "test.png")
	m.applyEdit(second, "edited")

	if !m.dirty() {
		t.Error("edited model should be dirty")
	}
	if m.img != second || len(m.history) != 1 || m.history[0] != first {
		t.Fatal("applyEdit did not record the previous frame")
	}

	m.img = m.history[len(m.history)-1]
	m.history = m.history[:len(m.history)-1]
	if m.dirty() {
		t.Error("undo back to the original should be clean")
	}
}

func TestHistoryIsCapped(t *testing.T) {
	m := newModel()
	m.setImage(makeImg(1, 1, red), "test.png")
	for i := 0; i < maxHistory+5; i++ {
		m.applyEdit(makeImg(1, 1, blue), "edited")
	}
	if len(m.history) != maxHistory {
		t.Errorf("history length: got %d, want %d", len(m.history), maxHistory)
	}
}

func TestSubmitOpenErrors(t *testing.T) {
	m := newModel()
	m.termW = 80
	m.startPrompt(modeOpen, "open ▸ ", "", "")
	m.prompt.SetValue(filepath.Join(t.TempDir(), "missing.png"))
	next, _ := m.submitPrompt()
	got := next.(model)
	if got.msgKind != msgErr || got.mode != modeOpen {
		t.Errorf("failed open should report an error and keep the prompt: kind=%v mode=%v", got.msgKind, got.mode)
	}
}
