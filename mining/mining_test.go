package mining

import (
	"strings"
	"testing"

	"toyblockchain/block"
)

// TestMine_SatisfiesDifficulty matches the acceptance criteria directly:
// given a difficulty of N leading zero digits, a mined block's hash must
// begin with at least N zeros, and the found nonce must reproduce that
// exact hash.
func TestMine_SatisfiesDifficulty(t *testing.T) {
	for difficulty := 1; difficulty <= 3; difficulty++ {
		b := block.New(1, 1700000000, nil, "prevhash123")
		result := Mine(b, difficulty)

		want := strings.Repeat("0", difficulty)
		if !strings.HasPrefix(b.Hash, want) {
			t.Fatalf("difficulty %d: hash %s does not have %d leading zeros", difficulty, b.Hash, difficulty)
		}
		if result.Attempts <= 0 {
			t.Errorf("difficulty %d: expected positive attempt count, got %d", difficulty, result.Attempts)
		}

		// The found nonce must reproduce the exact same hash.
		recomputed := block.CalculateHash(b)
		if recomputed != b.Hash {
			t.Fatalf("difficulty %d: nonce %d does not reproduce stored hash: got %s, want %s",
				difficulty, b.Nonce, recomputed, b.Hash)
		}
	}
}

func TestMeetsDifficulty(t *testing.T) {
	cases := []struct {
		hash       string
		difficulty int
		want       bool
	}{
		{"0000abcd", 4, true},
		{"0000abcd", 5, false},
		{"00abcd", 1, true},
		{"abcd", 0, true},
	}

	for _, c := range cases {
		if got := MeetsDifficulty(c.hash, c.difficulty); got != c.want {
			t.Errorf("MeetsDifficulty(%q, %d) = %v, want %v", c.hash, c.difficulty, got, c.want)
		}
	}
}
