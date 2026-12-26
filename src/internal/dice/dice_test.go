package dice

import "testing"

func TestD20RollsEveryFaceWithinRange(t *testing.T) {
	seen := map[Roll]bool{}
	for range 10_000 {
		r := D20()
		if r < 1 || r > sides {
			t.Fatalf("rolled %d", r)
		}
		seen[r] = true
	}
	if len(seen) != sides {
		t.Fatalf("saw %d of %d faces", len(seen), sides)
	}
}

func TestMessage(t *testing.T) {
	for roll, want := range map[Roll]string{
		0:  "",
		1:  "A natural 1. The dice are cruel today.",
		12: "You rolled 12.",
		20: "Natural 20! Fortune is with you.",
	} {
		if got := roll.Message(); got != want {
			t.Errorf("Roll(%d).Message() = %q, want %q", roll, got, want)
		}
	}
}
