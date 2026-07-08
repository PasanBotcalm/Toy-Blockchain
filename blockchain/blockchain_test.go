package blockchain

import (
	"testing"

	"toyblockchain/block"
	"toyblockchain/transaction"
)

// TestNew_GenesisBlock matches the acceptance criteria directly: a freshly
// initialised chain contains exactly one block at height 0, whose
// previous-hash equals the fixed genesis value.
func TestNew_GenesisBlock(t *testing.T) {
	c := New(2, 5)

	if len(c.Blocks) != 1 {
		t.Fatalf("expected exactly 1 block, got %d", len(c.Blocks))
	}
	if c.Blocks[0].Height != 0 {
		t.Errorf("expected genesis height 0, got %d", c.Blocks[0].Height)
	}
	if c.Blocks[0].PrevHash != block.GenesisPrevHash {
		t.Errorf("genesis prev-hash = %s, want %s", c.Blocks[0].PrevHash, block.GenesisPrevHash)
	}
}

func TestAddTransaction_RejectsOverspendAgainstPendingPool(t *testing.T) {
	c := New(1, 10)

	mustAdd(t, c, transaction.New(transaction.FaucetSender, "alice", 100))
	mustAdd(t, c, transaction.New("alice", "bob", 60))

	// alice has 40 left after the pending 60; a further 60 should be
	// rejected even though her *committed* ledger balance is still 100,
	// because it hasn't been mined yet.
	err := c.AddTransaction(transaction.New("alice", "carol", 60))
	if err == nil {
		t.Fatal("expected transaction to be rejected due to pending-pool overspend")
	}
	if len(c.Pending) != 2 {
		t.Fatalf("expected rejected transaction to not be added, pending pool has %d entries", len(c.Pending))
	}
}

// TestValidate_HonestChain matches the acceptance criteria directly: a
// chain of several honestly mined blocks must validate as valid.
func TestValidate_HonestChain(t *testing.T) {
	c := New(1, 10)

	mustAdd(t, c, transaction.New(transaction.FaucetSender, "alice", 100))
	mustMine(t, c)

	mustAdd(t, c, transaction.New("alice", "bob", 30))
	mustMine(t, c)

	result := c.Validate()
	if !result.Valid {
		t.Fatalf("expected honest chain to validate, got invalid: %s", result.Reason)
	}
}

// TestValidate_DetectsTamperedTransaction matches the acceptance criteria
// directly: altering a transaction inside an earlier block must cause
// validation to fail and identify that block as the first offender.
func TestValidate_DetectsTamperedTransaction(t *testing.T) {
	c := New(1, 10)

	mustAdd(t, c, transaction.New(transaction.FaucetSender, "alice", 100))
	mustMine(t, c) // block #1

	mustAdd(t, c, transaction.New("alice", "bob", 30))
	mustMine(t, c) // block #2

	before := c.Validate()
	if !before.Valid {
		t.Fatalf("chain should be valid before tampering, got: %s", before.Reason)
	}

	// Tamper with the transaction amount inside the earlier block (#1).
	c.Blocks[1].Transactions[0].Amount = 999999

	after := c.Validate()
	if after.Valid {
		t.Fatal("expected tampered chain to fail validation")
	}
	if after.FailedBlock != 1 {
		t.Errorf("expected tampering to be caught at block 1, got block %d", after.FailedBlock)
	}
}

func TestMineBlock_NoPendingTransactions(t *testing.T) {
	c := New(1, 10)
	if _, _, err := c.MineBlock(); err == nil {
		t.Fatal("expected error when mining with an empty pending pool")
	}
}

func TestMineBlock_RespectsMaxBlockSize(t *testing.T) {
	c := New(1, 2) // max 2 transactions per block

	mustAdd(t, c, transaction.New(transaction.FaucetSender, "alice", 100))
	mustAdd(t, c, transaction.New("alice", "bob", 10))
	mustAdd(t, c, transaction.New("alice", "carol", 10))

	mined, _, err := c.MineBlock()
	if err != nil {
		t.Fatalf("unexpected error mining: %v", err)
	}
	if len(mined.Transactions) != 2 {
		t.Errorf("expected block to contain 2 transactions (max block size), got %d", len(mined.Transactions))
	}
	if len(c.Pending) != 1 {
		t.Errorf("expected 1 transaction to remain pending, got %d", len(c.Pending))
	}
}

func TestRebuild_ReproducesLedgerFromBlocks(t *testing.T) {
	c := New(1, 10)
	mustAdd(t, c, transaction.New(transaction.FaucetSender, "alice", 100))
	mustMine(t, c)
	mustAdd(t, c, transaction.New("alice", "bob", 40))
	mustMine(t, c)

	rebuilt, err := Rebuild(c.Blocks, c.Pending, c.Difficulty, c.MaxBlockSize)
	if err != nil {
		t.Fatalf("Rebuild failed: %v", err)
	}

	if got := rebuilt.Ledger.Balance("alice"); got != c.Ledger.Balance("alice") {
		t.Errorf("rebuilt alice balance = %.2f, want %.2f", got, c.Ledger.Balance("alice"))
	}
	if got := rebuilt.Ledger.Balance("bob"); got != c.Ledger.Balance("bob") {
		t.Errorf("rebuilt bob balance = %.2f, want %.2f", got, c.Ledger.Balance("bob"))
	}
}

func mustAdd(t *testing.T, c *Chain, tx transaction.Transaction) {
	t.Helper()
	if err := c.AddTransaction(tx); err != nil {
		t.Fatalf("AddTransaction(%v) failed: %v", tx, err)
	}
}

func mustMine(t *testing.T, c *Chain) {
	t.Helper()
	if _, _, err := c.MineBlock(); err != nil {
		t.Fatalf("MineBlock failed: %v", err)
	}
}