package agent

import (
	"regexp"
	"testing"
)

var hex32 = regexp.MustCompile(`^[0-9a-f]{32}$`)

// Default (flag unset): every call gets a fresh random nonce, as before.
func TestTaskEnvelopeRandomByDefault(t *testing.T) {
	a := newTaskDataEnvelope(7)
	b := newTaskDataEnvelope(7)
	if !hex32.MatchString(a.nonce) || !hex32.MatchString(b.nonce) {
		t.Fatalf("nonce not 32-hex: %q %q", a.nonce, b.nonce)
	}
	if a.nonce == b.nonce {
		t.Fatalf("default nonces should differ per call, both %q", a.nonce)
	}
}

// Flag on: same task → stable nonce across rounds; different task → different.
func TestTaskEnvelopeStableWhenEnabled(t *testing.T) {
	t.Setenv(StableEnvelopeEnv, "1")
	if !stableEnvelopeEnabled() {
		t.Fatal("flag not read as enabled")
	}
	a := newTaskDataEnvelope(42)
	b := newTaskDataEnvelope(42)
	if a.nonce != b.nonce {
		t.Fatalf("same task should give a stable nonce: %q vs %q", a.nonce, b.nonce)
	}
	if !hex32.MatchString(a.nonce) {
		t.Fatalf("stable nonce not 32-hex: %q", a.nonce)
	}
	if c := newTaskDataEnvelope(43); c.nonce == a.nonce {
		t.Fatalf("different tasks should give different nonces, both %q", a.nonce)
	}
}

// Flag on but no real task id → fall back to random (never collapse all tasks
// onto one nonce).
func TestTaskEnvelopeFallsBackWithoutID(t *testing.T) {
	t.Setenv(StableEnvelopeEnv, "on")
	a := newTaskDataEnvelope(0)
	b := newTaskDataEnvelope(0)
	if a.nonce == b.nonce {
		t.Fatalf("taskID<=0 must stay random, both %q", a.nonce)
	}
}

// The lessons block (system prompt) holds a stable nonce under the flag, so the
// system prefix matches round-to-round when the lessons text is unchanged.
func TestLessonsBlockStableWhenEnabled(t *testing.T) {
	const block = "RSI: prefer read-only recon first."
	if frameLessonsBlock(block) == frameLessonsBlock(block) {
		t.Fatal("default lessons framing should use a fresh nonce each call")
	}
	t.Setenv(StableEnvelopeEnv, "true")
	if frameLessonsBlock(block) != frameLessonsBlock(block) {
		t.Fatal("under the flag, identical lessons should frame identically")
	}
	if frameLessonsBlock("") != "" {
		t.Fatal("empty lessons must stay empty")
	}
}
