package cli

import (
	"fmt"
	"strings"
	"testing"

	"toyblockchain/blockchain"
	"toyblockchain/transaction"
)

func TestRun_FaucetAndBalances(t *testing.T) {
	c := blockchain.New(1, 5)
	var out strings.Builder

	if err := Run(c, []string{"faucet", "alice", "10"}, func(format string, a ...interface{}) {
		_, _ = out.WriteString(strings.TrimSpace(fmt.Sprintf(format, a...)) + "\n")
	}); err != nil {
		t.Fatalf("faucet command failed: %v", err)
	}

	_, _, err := c.MineBlock()
	if err != nil {
		t.Fatalf("mine block failed: %v", err)
	}

	if err := Run(c, []string{"balances"}, func(format string, a ...interface{}) {
		_, _ = out.WriteString(strings.TrimSpace(fmt.Sprintf(format, a...)) + "\n")
	}); err != nil {
		t.Fatalf("balances command failed: %v", err)
	}

	if !strings.Contains(out.String(), "alice: 10") {
		t.Fatalf("balances output did not include faucet recipient balance: %q", out.String())
	}
}

func TestRun_AddTxRejectsFAUCETRecipient(t *testing.T) {
	c := blockchain.New(1, 5)
	var out strings.Builder

	err := Run(c, []string{"addtx", "alice", transaction.FaucetSender, "10"}, func(format string, a ...interface{}) {
		_, _ = out.WriteString(strings.TrimSpace(fmt.Sprintf(format, a...)) + "\n")
	})
	if err == nil {
		t.Fatal("expected addtx to reject FAUCET recipient")
	}
}
