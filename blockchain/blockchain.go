// Package blockchain ties block, ledger and mining together into a single
// append-only chain: it owns the genesis block, the pending transaction
// pool, mining new blocks from that pool, and validating the whole chain.
package blockchain

import (
	"fmt"

	"toyblockchain/block"
	"toyblockchain/ledger"
	"toyblockchain/mining"
	"toyblockchain/transaction"
)

// Chain is an in-memory blockchain plus the ledger derived from it and the
// pool of transactions waiting to be mined into a block.
type Chain struct {
	Blocks       []*block.Block
	Ledger       *ledger.Ledger
	Pending      []transaction.Transaction
	Difficulty   int
	MaxBlockSize int // maximum transactions per mined block
}

// New creates a fresh chain: a single genesis block at height 0, an empty
// ledger, and an empty pending pool. The genesis block's previous-hash is
// the fixed value block.GenesisPrevHash (FR-2), and — for consistency with
// every other block in the chain — the genesis block is itself mined at the
// configured difficulty, so a single validation rule ("every block meets
// the proof-of-work target") applies uniformly with no special case. This
// is a deliberate engineering choice; see the README for discussion.
func New(difficulty, maxBlockSize int) *Chain {
	c := &Chain{
		Ledger:       ledger.New(),
		Pending:      []transaction.Transaction{},
		Difficulty:   difficulty,
		MaxBlockSize: maxBlockSize,
	}

	genesis := block.New(0, 0, nil, block.GenesisPrevHash)
	mining.Mine(genesis, difficulty)
	c.Blocks = []*block.Block{genesis}

	return c
}

// LatestBlock returns the most recently committed block. It is always safe
// to call: a Chain is never empty, since New always creates a genesis block.
func (c *Chain) LatestBlock() *block.Block {
	return c.Blocks[len(c.Blocks)-1]
}

// AddTransaction validates tx and, if it would be valid *given the chain's
// committed ledger plus every transaction already sitting in the pending
// pool*, appends it to the pending pool. This ordering matters: without
// replaying already-pending transactions, two transactions each individually
// affordable could together overdraw an account before either is mined.
//
// The committed ledger itself is never mutated here — only simulated against
// via a clone — so a rejected transaction leaves all state untouched.
func (c *Chain) AddTransaction(tx transaction.Transaction) error {
	if err := tx.Validate(); err != nil {
		return err
	}

	sim := c.Ledger.Clone()
	for _, pending := range c.Pending {
		// Already-accepted pending transactions were valid against this
		// same replay when they were added, so this should never fail;
		// ignoring the error here would only hide a real bug, so we still
		// check it defensively.
		if err := sim.ApplyTransaction(pending); err != nil {
			return fmt.Errorf("internal error replaying pending pool: %w", err)
		}
	}
	if err := sim.ApplyTransaction(tx); err != nil {
		return err
	}

	c.Pending = append(c.Pending, tx)
	return nil
}

// MineBlock takes up to MaxBlockSize transactions from the front of the
// pending pool, mines a new block on top of the current chain tip, commits
// those transactions to the ledger, and appends the block to the chain.
//
// It returns the newly mined block and mining statistics (attempts taken,
// time elapsed), or an error if there are no pending transactions to mine.
func (c *Chain) MineBlock() (*block.Block, mining.Result, error) {
	if len(c.Pending) == 0 {
		return nil, mining.Result{}, fmt.Errorf("no pending transactions to mine")
	}

	n := c.MaxBlockSize
	if n <= 0 || n > len(c.Pending) {
		n = len(c.Pending)
	}
	batch := c.Pending[:n]

	prev := c.LatestBlock()
	newBlock := block.New(prev.Height+1, prev.Timestamp+1, batch, prev.Hash)

	result := mining.Mine(newBlock, c.Difficulty)

	// Commit: apply the batch to the real ledger. Each transaction in the
	// batch was already validated against the pending-pool simulation when
	// it was added, so this should not fail; if it somehow does, we
	// surface the error rather than silently mining an invalid block.
	for _, tx := range batch {
		if err := c.Ledger.ApplyTransaction(tx); err != nil {
			return nil, mining.Result{}, fmt.Errorf("failed to commit transaction to ledger: %w", err)
		}
	}

	c.Blocks = append(c.Blocks, newBlock)
	c.Pending = c.Pending[n:]

	return newBlock, result, nil
}

// ValidationResult is the outcome of validating a chain: whether it is
// valid, and — if not — the height of the first offending block plus a
// human-readable reason (FR-6 requires identifying the first bad block).
type ValidationResult struct {
	Valid       bool
	FailedBlock int // height of first invalid block; meaningless if Valid
	Reason      string
}

// Validate walks the chain from genesis to tip and checks, for every block:
//  1. its stored hash matches a fresh recomputation from its own fields
//  2. its PrevHash matches the previous block's actual Hash
//  3. its hash satisfies the chain's proof-of-work difficulty
//  4. its height is exactly one more than the previous block's height
//  5. its timestamp is not earlier than the previous block's timestamp
//
// Genesis (height 0) is checked against the fixed GenesisPrevHash value
// instead of a predecessor. The first rule violation encountered stops the
// walk and is reported; later blocks are not inspected, matching FR-6's
// requirement to identify the *first* offending block.
func (c *Chain) Validate() ValidationResult {
	ledgerReplayer := ledger.New()
	for i, b := range c.Blocks {
		recomputed := block.CalculateHash(b)
		if recomputed != b.Hash {
			return ValidationResult{
				Valid:       false,
				FailedBlock: b.Height,
				Reason: fmt.Sprintf(
					"stored hash %s does not match recomputed hash %s (block contents were altered)",
					b.Hash, recomputed,
				),
			}
		}

		if !mining.MeetsDifficulty(b.Hash, c.Difficulty) {
			return ValidationResult{
				Valid:       false,
				FailedBlock: b.Height,
				Reason: fmt.Sprintf(
					"hash %s does not meet difficulty target of %d leading zero(s)",
					b.Hash, c.Difficulty,
				),
			}
		}

		for _, tx := range b.Transactions {
			if err := ledgerReplayer.ApplyTransaction(tx); err != nil {
				return ValidationResult{
					Valid:       false,
					FailedBlock: b.Height,
					Reason:      fmt.Sprintf("ledger replay failed at block %d: %v", b.Height, err),
				}
			}
		}

		if i == 0 {
			if b.PrevHash != block.GenesisPrevHash {
				return ValidationResult{
					Valid:       false,
					FailedBlock: b.Height,
					Reason:      "genesis block does not have the fixed genesis previous-hash",
				}
			}
			continue
		}

		prev := c.Blocks[i-1]

		if b.PrevHash != prev.Hash {
			return ValidationResult{
				Valid:       false,
				FailedBlock: b.Height,
				Reason: fmt.Sprintf(
					"prev-hash %s does not match previous block's actual hash %s (chain link broken)",
					b.PrevHash, prev.Hash,
				),
			}
		}

		if b.Height != prev.Height+1 {
			return ValidationResult{
				Valid:       false,
				FailedBlock: b.Height,
				Reason: fmt.Sprintf(
					"height %d is not exactly one more than previous block's height %d",
					b.Height, prev.Height,
				),
			}
		}

		if b.Timestamp < prev.Timestamp {
			return ValidationResult{
				Valid:       false,
				FailedBlock: b.Height,
				Reason:      "timestamp is earlier than previous block's timestamp",
			}
		}
	}

	for _, tx := range c.Pending {
		if err := ledgerReplayer.ApplyTransaction(tx); err != nil {
			return ValidationResult{
				Valid:       false,
				FailedBlock: -1,
				Reason:      fmt.Sprintf("pending transaction is invalid: %v", err),
			}
		}
	}

	return ValidationResult{Valid: true}
}

// Rebuild reconstructs a Chain's Ledger from scratch by replaying every
// transaction in every committed block, in order. This is used when loading
// a persisted chain from disk: rather than persisting ledger balances
// directly (which could drift from block history if edited by hand),
// balances are always derived fresh from the one source of truth — the
// blocks themselves.
func Rebuild(blocks []*block.Block, pending []transaction.Transaction, difficulty, maxBlockSize int) (*Chain, error) {
	c := &Chain{
		Blocks:       blocks,
		Ledger:       ledger.New(),
		Pending:      pending,
		Difficulty:   difficulty,
		MaxBlockSize: maxBlockSize,
	}

	for _, b := range blocks {
		for _, tx := range b.Transactions {
			if err := c.Ledger.ApplyTransaction(tx); err != nil {
				return nil, fmt.Errorf("replaying block %d: %w", b.Height, err)
			}
		}
	}

	for _, tx := range pending {
		if err := c.Ledger.ApplyTransaction(tx); err != nil {
			return nil, fmt.Errorf("replaying pending transaction: %w", err)
		}
	}

	return c, nil
}
