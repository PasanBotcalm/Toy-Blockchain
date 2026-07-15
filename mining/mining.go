// Package mining implements proof-of-work: searching for a nonce that makes
// a block's hash satisfy a difficulty target expressed as a number of
// required leading hex zero digits.
package mining

import (
	"strings"
	"time"

	"toyblockchain/block"
)

// Result reports the outcome of mining a single block: how many attempts
// (nonce values) were tried and how long the search took. This is what the
// CLI's "mine" command and the research report's difficulty experiment
// both read.
type Result struct {
	Attempts int
	Duration time.Duration
}

// Mine searches for a nonce such that block.CalculateHash(b) begins with at
// least `difficulty` hexadecimal zero digits. On success it sets b.Nonce and
// b.Hash on the given block (mutating it in place) and returns statistics
// about the search.
//
// difficulty <= 0 is treated as "no proof-of-work required": the block is
// hashed once at nonce 0. This keeps the function well-defined for tests
// that don't care about mining cost, without a separate code path.
func Mine(b *block.Block, difficulty int) Result {
	start := time.Now()
	target := strings.Repeat("0", difficulty)

	attempts := 0
	for nonce := 0; ; nonce++ {
		b.Nonce = nonce
		hash := block.CalculateHash(b)
		attempts++
		if strings.HasPrefix(hash, target) {
			b.Hash = hash
			return Result{Attempts: attempts, Duration: time.Since(start)}
		}
	}
}

// MeetsDifficulty reports whether a hash satisfies the given difficulty
// (i.e. has at least `difficulty` leading hex zero digits). Used both by
// Mine's internal loop logic (conceptually) and by chain validation, which
// must independently re-check that every stored block still meets the
// target it was mined under.
func MeetsDifficulty(hash string, difficulty int) bool {
	if difficulty <= 0 {
		return true
	}
	return strings.HasPrefix(hash, strings.Repeat("0", difficulty))
}
