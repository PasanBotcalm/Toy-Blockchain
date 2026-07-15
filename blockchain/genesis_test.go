package blockchain

import (
	"testing"
	"toyblockchain/block"
)

func TestNew_GenesisIsDeterministic(t *testing.T) {
	first := New(1, 5)
	second := New(1, 5)

	if first.Blocks[0].Timestamp != second.Blocks[0].Timestamp {
		t.Fatalf("genesis timestamp mismatch: %d != %d", first.Blocks[0].Timestamp, second.Blocks[0].Timestamp)
	}
	if first.Blocks[0].Nonce != second.Blocks[0].Nonce {
		t.Fatalf("genesis nonce mismatch: %d != %d", first.Blocks[0].Nonce, second.Blocks[0].Nonce)
	}
	if first.Blocks[0].Hash != second.Blocks[0].Hash {
		t.Fatalf("genesis hash mismatch: %s != %s", first.Blocks[0].Hash, second.Blocks[0].Hash)
	}
	if first.Blocks[0].PrevHash != block.GenesisPrevHash {
		t.Fatalf("genesis prev-hash mismatch: %s", first.Blocks[0].PrevHash)
	}
}
