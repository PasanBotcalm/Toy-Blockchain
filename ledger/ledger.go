// Package ledger tracks account balances derived from applied transactions.
// The ledger is the single source of truth for "how much does account X
// have", and is what the chain replays from block history on load.
package ledger

import (
	"fmt"

	"toyblockchain/transaction"
)

// Ledger holds the current balance of every known account.
type Ledger struct {
	Balances map[string]float64
}

// New returns an empty ledger with no accounts.
func New() *Ledger {
	return &Ledger{Balances: make(map[string]float64)}
}

// Balance returns the current balance of an account. Unknown accounts have
// a balance of zero.
func (l *Ledger) Balance(account string) float64 {
	return l.Balances[account]
}

// ApplyTransaction validates tx and, if valid, mutates the ledger to reflect
// it: the sender's balance is decremented and the recipient's balance is
// incremented. Faucet transactions (see transaction.FaucetSender) mint funds
// and skip the sender balance check.
//
// If the transaction is invalid or would overdraw the sender's account, the
// ledger is left unchanged and an error is returned.
func (l *Ledger) ApplyTransaction(tx transaction.Transaction) error {
	if err := tx.Validate(); err != nil {
		return err
	}

	if tx.Sender != transaction.FaucetSender {
		balance := l.Balances[tx.Sender]
		if balance < tx.Amount {
			return fmt.Errorf(
				"insufficient funds: %s has %.2f, tried to send %.2f",
				tx.Sender, balance, tx.Amount,
			)
		}
		l.Balances[tx.Sender] = balance - tx.Amount
	}

	l.Balances[tx.Recipient] += tx.Amount
	return nil
}

// Clone returns a deep copy of the ledger. This is used to "simulate"
// applying a batch of pending transactions (e.g. when accepting a new
// transaction into the pending pool) without mutating committed state until
// we are sure the whole batch is valid.
func (l *Ledger) Clone() *Ledger {
	cp := New()
	for k, v := range l.Balances {
		cp.Balances[k] = v
	}
	return cp
}