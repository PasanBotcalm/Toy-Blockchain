package ledger

import (
	"testing"

	"toyblockchain/transaction"
)

func TestApplyTransaction_FaucetMintsFunds(t *testing.T) {
	l := New()
	tx := transaction.New(transaction.FaucetSender, "alice", 100)
	if err := l.ApplyTransaction(tx); err != nil {
		t.Fatalf("faucet transaction should succeed, got: %v", err)
	}
	if got := l.Balance("alice"); got != 100 {
		t.Errorf("alice balance = %.2f, want 100.00", got)
	}
}

func TestApplyTransaction_NormalTransfer(t *testing.T) {
	l := New()
	mustApply(t, l, transaction.New(transaction.FaucetSender, "alice", 100))
	mustApply(t, l, transaction.New("alice", "bob", 40))

	if got := l.Balance("alice"); got != 60 {
		t.Errorf("alice balance = %.2f, want 60.00", got)
	}
	if got := l.Balance("bob"); got != 40 {
		t.Errorf("bob balance = %.2f, want 40.00", got)
	}
}

// TestApplyTransaction_OverspendRejected matches the acceptance criteria
// scenario directly: given an account with balance 100, attempting to send
// 150 must be rejected and the balance must remain unchanged.
func TestApplyTransaction_OverspendRejected(t *testing.T) {
	l := New()
	mustApply(t, l, transaction.New(transaction.FaucetSender, "alice", 100))

	err := l.ApplyTransaction(transaction.New("alice", "bob", 150))
	if err == nil {
		t.Fatal("expected overspend to be rejected, got nil error")
	}
	if got := l.Balance("alice"); got != 100 {
		t.Errorf("alice balance after rejected tx = %.2f, want unchanged 100.00", got)
	}
	if got := l.Balance("bob"); got != 0 {
		t.Errorf("bob balance after rejected tx = %.2f, want unchanged 0.00", got)
	}
}

func TestApplyTransaction_MalformedRejected(t *testing.T) {
	l := New()
	mustApply(t, l, transaction.New(transaction.FaucetSender, "alice", 100))

	if err := l.ApplyTransaction(transaction.New("alice", "bob", -5)); err == nil {
		t.Error("expected malformed (non-positive amount) transaction to be rejected")
	}
}

func TestClone_IsIndependent(t *testing.T) {
	l := New()
	mustApply(t, l, transaction.New(transaction.FaucetSender, "alice", 100))

	clone := l.Clone()
	mustApply(t, clone, transaction.New("alice", "bob", 50))

	if got := l.Balance("bob"); got != 0 {
		t.Errorf("mutating clone affected original: bob balance = %.2f, want 0.00", got)
	}
	if got := clone.Balance("bob"); got != 50 {
		t.Errorf("clone bob balance = %.2f, want 50.00", got)
	}
}

func mustApply(t *testing.T, l *Ledger, tx transaction.Transaction) {
	t.Helper()
	if err := l.ApplyTransaction(tx); err != nil {
		t.Fatalf("ApplyTransaction(%v) failed: %v", tx, err)
	}
}