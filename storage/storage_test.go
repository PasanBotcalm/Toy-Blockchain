package storage

import (
	"os"
	"path/filepath"
	"testing"

	"toyblockchain/blockchain"
	"toyblockchain/transaction"
)

func TestLoad_RejectsInvalidPendingTransaction(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chain.json")
	payload := []byte(`{
  "blocks": [],
  "pending": [{"sender":"alice","recipient":"bob","amount":10}],
  "difficulty": 1,
  "max_block_size": 5
}`)
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatalf("write test fixture: %v", err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("expected load to reject pending transaction that overdraws the empty ledger")
	}
}

func TestLoad_RejectsTamperedChain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chain.json")

	c := blockchain.New(1, 5)
	if err := c.AddTransaction(transaction.New(transaction.FaucetSender, "alice", 10)); err != nil {
		t.Fatalf("add faucet tx: %v", err)
	}
	if _, _, err := c.MineBlock(); err != nil {
		t.Fatalf("mine block: %v", err)
	}
	c.Blocks[1].Transactions[0].Amount = 999999

	if err := Save(c, path); err != nil {
		t.Fatalf("save chain: %v", err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected load to reject a chain that fails validation")
	}
}
