package block

import (
	"testing"

	"toyblockchain/transaction"
)

// TestCalculateHash_Deterministic matches the acceptance criteria directly:
// given a block with fixed fields and a fixed nonce, hashing it twice must
// yield identical results.
func TestCalculateHash_Deterministic(t *testing.T) {
	b := New(1, 1700000000, []transaction.Transaction{
		transaction.New("alice", "bob", 10),
	}, "prevhash123")
	b.Nonce = 42

	h1 := CalculateHash(b)
	h2 := CalculateHash(b)

	if h1 != h2 {
		t.Fatalf("hash not deterministic: %s != %s", h1, h2)
	}
	if len(h1) != 64 {
		t.Fatalf("expected 64 hex character SHA-256 digest, got length %d", len(h1))
	}
}

func TestCalculateHash_ChangesWithNonce(t *testing.T) {
	b := New(1, 1700000000, nil, "prevhash123")

	b.Nonce = 1
	h1 := CalculateHash(b)
	b.Nonce = 2
	h2 := CalculateHash(b)

	if h1 == h2 {
		t.Fatal("expected hash to change when nonce changes")
	}
}

func TestCalculateHash_ChangesWithTransactions(t *testing.T) {
	base := New(1, 1700000000, nil, "prevhash123")
	withTx := New(1, 1700000000, []transaction.Transaction{
		transaction.New("alice", "bob", 10),
	}, "prevhash123")

	if CalculateHash(base) == CalculateHash(withTx) {
		t.Fatal("expected hash to differ when transaction list differs")
	}
}

func TestNew_DoesNotAliasCallerSlice(t *testing.T) {
	txs := []transaction.Transaction{transaction.New("alice", "bob", 10)}
	b := New(1, 1700000000, txs, "prevhash123")

	txs[0].Amount = 999 // mutate the caller's slice after construction

	if b.Transactions[0].Amount != 10 {
		t.Fatalf("block transactions were aliased to caller's slice: got %.2f, want 10.00", b.Transactions[0].Amount)
	}
}