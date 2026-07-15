// Package block defines the Block type: the fundamental unit of the chain.
// It also owns the deterministic hashing scheme (see hash.go), since the
// hash is intrinsically tied to a block's own fields.
package block

import (
	"fmt"
	"strings"

	"toyblockchain/transaction"
)

// GenesisPrevHash is the fixed, well-known previous-hash value used by the
// genesis block. It is 64 hex characters of zero, matching the width of a
// real SHA-256 hex digest so that genesis "looks like" every other block.
const GenesisPrevHash = "0000000000000000000000000000000000000000000000000000000000000000"

// Block is one entry in the chain. Height, Timestamp, Transactions,
// PrevHash and Nonce are the fields that feed the hash (see hash.go);
// Hash is the block's own computed digest and is excluded from its own
// input.
type Block struct {
	Height       int                       `json:"height"`
	Timestamp    int64                     `json:"timestamp"`
	Transactions []transaction.Transaction `json:"transactions"`
	PrevHash     string                    `json:"prev_hash"`
	Nonce        int                       `json:"nonce"`
	Hash         string                    `json:"hash"`
}

// New builds a block ready for mining: height, timestamp, transactions and
// prevHash are set; Nonce and Hash start at their zero values and are filled
// in later by the mining package.
func New(height int, timestamp int64, txs []transaction.Transaction, prevHash string) *Block {
	// Copy the slice defensively so the caller's pending-pool slice can't
	// alias (and later mutate) a committed block's transaction list.
	txsCopy := make([]transaction.Transaction, len(txs))
	copy(txsCopy, txs)

	return &Block{
		Height:       height,
		Timestamp:    timestamp,
		Transactions: txsCopy,
		PrevHash:     prevHash,
		Nonce:        0,
		Hash:         "",
	}
}

// String renders a block in a readable, multi-line form for the CLI's
// "print chain" command.
func (b *Block) String() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Block #%d\n", b.Height)
	fmt.Fprintf(&sb, "  Timestamp : %d\n", b.Timestamp)
	fmt.Fprintf(&sb, "  PrevHash  : %s\n", b.PrevHash)
	fmt.Fprintf(&sb, "  Hash      : %s\n", b.Hash)
	fmt.Fprintf(&sb, "  Nonce     : %d\n", b.Nonce)
	if len(b.Transactions) == 0 {
		fmt.Fprintf(&sb, "  Transactions: (none)\n")
	} else {
		fmt.Fprintf(&sb, "  Transactions:\n")
		for _, tx := range b.Transactions {
			fmt.Fprintf(&sb, "    - %s\n", tx.String())
		}
	}
	return sb.String()
}
