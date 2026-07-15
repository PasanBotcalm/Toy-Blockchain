// Package cli implements the command-line commands exposed to the user:
// adding transactions, mining, printing the chain, validating it, and
// checking balances (FR-7). It is a thin layer over the blockchain package
// — all real logic lives there, so it stays testable independent of any
// terminal.
package cli

import (
	"fmt"
	"strconv"

	"toyblockchain/blockchain"
	"toyblockchain/transaction"
)

// Usage is printed when no command, or an unrecognised command, is given.
const Usage = `Usage: toyblockchain [flags] <command> [args]

Run with no command to open the interactive menu.

Commands:
  addtx <sender> <recipient> <amount>   Add a transaction to the pending pool
  faucet <recipient> <amount>           Mint funds into an account (from FAUCET)
  mine                                  Mine a new block from pending transactions
  print                                 Print the full chain
  validate                              Validate the chain and report the result
  balances [account]                    Show one account's balance, or all balances

Flags (must come before the command):
  -data string         Path to the chain data file (default "chain.json")
  -difficulty int       Proof-of-work difficulty in leading hex zeros (default 3)
  -maxtx int            Max transactions per mined block (default 5)
`

// Run dispatches a single CLI invocation against a chain, writing any
// user-facing output to out. It returns an error for genuine failures
// (bad arguments, rejected transactions, etc.) so main can decide how to
// report them; Run itself never calls os.Exit.
func Run(c *blockchain.Chain, args []string, out func(format string, a ...interface{})) error {
	if len(args) == 0 {
		out("%s", Usage)
		return nil
	}

	switch args[0] {
	case "addtx":
		return runAddTx(c, args[1:], out)
	case "faucet":
		return runFaucet(c, args[1:], out)
	case "mine":
		return runMine(c, out)
	case "print":
		return runPrint(c, out)
	case "validate":
		return runValidate(c, out)
	case "balances":
		return runBalances(c, args[1:], out)
	default:
		out("Unknown command: %s\n\n%s", args[0], Usage)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runAddTx(c *blockchain.Chain, args []string, out func(string, ...interface{})) error {
	if len(args) != 3 {
		return fmt.Errorf("usage: addtx <sender> <recipient> <amount>")
	}
	amount, err := strconv.ParseInt(args[2], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid amount %q: %w", args[2], err)
	}

	tx := transaction.New(args[0], args[1], amount)
	if err := tx.Validate(); err != nil {
		return fmt.Errorf("transaction rejected: %w", err)
	}
	if err := c.AddTransaction(tx); err != nil {
		return fmt.Errorf("transaction rejected: %w", err)
	}

	out("Added to pending pool: %s\n", tx.String())
	return nil
}

func runFaucet(c *blockchain.Chain, args []string, out func(string, ...interface{})) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: faucet <recipient> <amount>")
	}
	amount, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid amount %q: %w", args[1], err)
	}

	tx := transaction.New(transaction.FaucetSender, args[0], amount)
	if err := tx.Validate(); err != nil {
		return fmt.Errorf("faucet transaction rejected: %w", err)
	}
	if err := c.AddTransaction(tx); err != nil {
		return fmt.Errorf("faucet transaction rejected: %w", err)
	}

	out("Added to pending pool: %s\n", tx.String())
	return nil
}

func runMine(c *blockchain.Chain, out func(string, ...interface{})) error {
	newBlock, result, err := c.MineBlock()
	if err != nil {
		return err
	}

	out(
		"Mined block #%d in %s (nonce=%d, attempts=%d)\nHash: %s\n",
		newBlock.Height, result.Duration, newBlock.Nonce, result.Attempts, newBlock.Hash,
	)
	return nil
}

func runPrint(c *blockchain.Chain, out func(string, ...interface{})) error {
	for _, b := range c.Blocks {
		out("%s\n", b.String())
	}
	return nil
}

func runValidate(c *blockchain.Chain, out func(string, ...interface{})) error {
	result := c.Validate()
	if result.Valid {
		out("Chain is VALID (%d blocks)\n", len(c.Blocks))
		return nil
	}

	out("Chain is INVALID\nFirst bad block: #%d\nReason: %s\n", result.FailedBlock, result.Reason)
	return fmt.Errorf("chain validation failed at block %d: %s", result.FailedBlock, result.Reason)
}

func runBalances(c *blockchain.Chain, args []string, out func(string, ...interface{})) error {
	if len(args) == 1 {
		out("%s: %d\n", args[0], c.Ledger.Balance(args[0]))
		return nil
	}

	if len(c.Ledger.Balances) == 0 {
		out("No accounts yet.\n")
		return nil
	}
	for account, balance := range c.Ledger.Balances {
		out("%s: %d\n", account, balance)
	}
	return nil
}
