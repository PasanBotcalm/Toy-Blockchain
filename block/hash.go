package block

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"toyblockchain/transaction"
)

// CalculateHash computes the SHA-256 hash of a block over a stable,
// deterministic serialisation of its fields. It is a pure function of the
// block's *current* field values, so hashing the same block twice (with the
// same Nonce) always yields the same result — this is required by FR-3 and
// is exercised directly in block_test.go.
//
// Fields fed into the hash, in order:
//  1. Height
//  2. Timestamp
//  3. Transactions, serialised as "sender>recipient:amount" joined by ";",
//     in slice order (transaction order is part of the committed record)
//  4. PrevHash
//  5. Nonce
//
// The Hash field itself is deliberately excluded — it is the output, not an
// input, and including it would make the function self-referential.
func CalculateHash(b *Block) string {
	record := fmt.Sprintf(
		"%d|%d|%s|%s|%d",
		b.Height,
		b.Timestamp,
		serializeTransactions(b.Transactions),
		b.PrevHash,
		b.Nonce,
	)
	sum := sha256.Sum256([]byte(record))
	return hex.EncodeToString(sum[:])
}

// serializeTransactions renders a transaction list into a single stable
// string. Using explicit separators (";" between transactions, ">" and ":"
// within one) avoids ambiguity that a naive concatenation could introduce.
func serializeTransactions(txs []transaction.Transaction) string {
	parts := make([]string, len(txs))
	for i, tx := range txs {
		parts[i] = fmt.Sprintf("%s>%s:%.8f", tx.Sender, tx.Recipient, tx.Amount)
	}
	return strings.Join(parts, ";")
}