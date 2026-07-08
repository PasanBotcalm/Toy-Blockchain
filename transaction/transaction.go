// Package transaction defines the transaction model used by the ledger and
// the blockchain. A transaction is intentionally minimal: it only moves a
// positive amount of value from a sender account to a recipient account.
package transaction

import "fmt"

// FaucetSender is the reserved sender name used to mint new funds into an
// account (a "coinbase" style mechanism). Transactions from this sender skip
// the sender-balance check, since the faucet is treated as an infinite
// source of funds for demo/bootstrap purposes.
const FaucetSender = "FAUCET"

// Transaction represents a single transfer of value between two accounts.
type Transaction struct {
	Sender    string  `json:"sender"`
	Recipient string  `json:"recipient"`
	Amount    float64 `json:"amount"`
}

// New creates a Transaction. It does not validate the transaction; callers
// should call Validate (or rely on Ledger.ApplyTransaction, which validates
// internally) before trusting the transaction.
func New(sender, recipient string, amount float64) Transaction {
	return Transaction{Sender: sender, Recipient: recipient, Amount: amount}
}

// Validate checks that a transaction is well-formed:
//   - the amount must be strictly positive
//   - sender and recipient must be non-empty
//   - a transaction cannot send funds to itself
//
// It does NOT check account balances; that is the ledger's responsibility,
// since it requires knowledge of chain state.
func (t Transaction) Validate() error {
	if t.Sender == "" {
		return fmt.Errorf("transaction has empty sender")
	}
	if t.Recipient == "" {
		return fmt.Errorf("transaction has empty recipient")
	}
	if t.Sender == t.Recipient {
		return fmt.Errorf("sender and recipient must differ (%s)", t.Sender)
	}
	if t.Amount <= 0 {
		return fmt.Errorf("transaction amount must be positive, got %.2f", t.Amount)
	}
	return nil
}

// String renders a transaction in a compact, human-readable form used by the
// CLI's "print chain" command.
func (t Transaction) String() string {
	return fmt.Sprintf("%s -> %s : %.2f", t.Sender, t.Recipient, t.Amount)
}