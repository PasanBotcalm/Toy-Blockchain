// Command toyblockchain is a command-line toy blockchain: an append-only
// chain of proof-of-work blocks carrying simple sender/recipient/amount
// transactions, backed by a ledger of account balances.
//
// Run `toyblockchain` with no command to open the interactive menu.
package main

import (
	"flag"
	"fmt"
	"os"

	"toyblockchain/blockchain"
	"toyblockchain/cli"
	"toyblockchain/storage"
)

func main() {
	dataPath := flag.String("data", "chain.json", "path to the chain data file")
	difficulty := flag.Int("difficulty", 3, "proof-of-work difficulty (leading hex zeros)")
	maxTx := flag.Int("maxtx", 5, "maximum transactions per mined block")
	flag.Parse()

	c, err := loadOrCreate(*dataPath, *difficulty, *maxTx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	printer := func(format string, a ...interface{}) {
		fmt.Printf(format, a...)
	}

	if len(flag.Args()) == 0 {
		saveChain := func() error {
			return storage.Save(c, *dataPath)
		}
		if err := cli.RunMenu(c, os.Stdin, os.Stdout, printer, saveChain); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			if saveErr := saveChain(); saveErr != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to save chain: %v\n", saveErr)
			}
			os.Exit(1)
		}

		if err := saveChain(); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to save chain: %v\n", err)
		}
		return
	}

	if err := cli.Run(c, flag.Args(), printer); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		// Even on a failed command we still persist: e.g. a rejected
		// transaction doesn't change state, but a "validate" run
		// detecting tampering shouldn't lose the (tampered) state either.
		if saveErr := storage.Save(c, *dataPath); saveErr != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to save chain: %v\n", saveErr)
		}
		os.Exit(1)
	}

	if err := storage.Save(c, *dataPath); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to save chain: %v\n", err)
	}
}

// loadOrCreate loads a persisted chain from path if one exists, otherwise
// creates a fresh chain with the given configuration. Note that difficulty
// and maxBlockSize flags only take effect when creating a brand-new chain;
// an existing saved chain keeps the configuration it was created with, so
// that changing the flag doesn't silently invalidate already-mined blocks.
func loadOrCreate(path string, difficulty, maxBlockSize int) (*blockchain.Chain, error) {
	c, err := storage.Load(path)
	if err == nil {
		return c, nil
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("loading %s: %w", path, err)
	}
	return blockchain.New(difficulty, maxBlockSize), nil
}
