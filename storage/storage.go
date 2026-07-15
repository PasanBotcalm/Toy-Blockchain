// Package storage persists a Chain to disk as JSON and reloads it (FR-8).
//
// Only the blocks, the pending pool, and the chain's configuration
// (difficulty, max block size) are written. Ledger balances are
// deliberately NOT persisted directly: on load, they are rederived by
// replaying every block's transactions (see blockchain.Rebuild). This
// guarantees the ledger can never drift out of sync with block history,
// which is the actual source of truth.
package storage

import (
	"encoding/json"
	"fmt"
	"os"

	"toyblockchain/block"
	"toyblockchain/blockchain"
	"toyblockchain/transaction"
)

// fileFormat is the on-disk JSON shape.
type fileFormat struct {
	Blocks       []*block.Block            `json:"blocks"`
	Pending      []transaction.Transaction `json:"pending"`
	Difficulty   int                       `json:"difficulty"`
	MaxBlockSize int                       `json:"max_block_size"`
}

// Save writes the chain's current state to path as indented JSON.
func Save(c *blockchain.Chain, path string) error {
	data := fileFormat{
		Blocks:       c.Blocks,
		Pending:      c.Pending,
		Difficulty:   c.Difficulty,
		MaxBlockSize: c.MaxBlockSize,
	}

	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	tempPath := path + ".tmp"
	if err := os.WriteFile(tempPath, bytes, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return nil
}

// Load reads a chain previously written by Save and reconstructs it,
// rebuilding the ledger from block history. If path does not exist, Load
// returns (nil, os.ErrNotExist) so callers can distinguish "no saved state
// yet" (create a fresh chain) from a real read/parse failure.
func Load(path string) (*blockchain.Chain, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var data fileFormat
	if err := json.Unmarshal(bytes, &data); err != nil {
		return nil, err
	}

	rebuilt, err := blockchain.Rebuild(data.Blocks, data.Pending, data.Difficulty, data.MaxBlockSize)
	if err != nil {
		return nil, err
	}
	if !rebuilt.Validate().Valid {
		return nil, fmt.Errorf("persisted chain failed validation")
	}
	return rebuilt, nil
}
