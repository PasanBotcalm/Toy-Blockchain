package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"toyblockchain/blockchain"
)

const menuText = `
Choose an operation:
  1) Add transaction
  2) Faucet
  3) Mine
  4) Print chain
  5) Validate chain
  6) Balances
  7) Exit
`

// RunMenu launches an interactive menu so users can select operations
// without needing to provide CLI arguments. The save callback is invoked
// after each action so the chain is persisted immediately.
func RunMenu(c *blockchain.Chain, in io.Reader, outWriter io.Writer, out func(format string, a ...interface{}), save func() error) error {
	reader := bufio.NewReader(in)

	for {
		fmt.Fprint(outWriter, menuText)
		fmt.Fprint(outWriter, "Select option (1-7): ")
		choice, err := readLine(reader)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		switch choice {
		case "1":
			sender, err := prompt(reader, outWriter, "Sender: ")
			if err != nil {
				return err
			}
			recipient, err := prompt(reader, outWriter, "Recipient: ")
			if err != nil {
				return err
			}
			amount, err := prompt(reader, outWriter, "Amount: ")
			if err != nil {
				return err
			}
			out("\nResult:\n")
			if err := Run(c, []string{"addtx", sender, recipient, amount}, out); err != nil {
				out("Error: %v\n", err)
			} else if save != nil {
				if err := save(); err != nil {
					out("Save failed: %v\n", err)
				}
			}
		case "2":
			recipient, err := prompt(reader, outWriter, "Recipient: ")
			if err != nil {
				return err
			}
			amount, err := prompt(reader, outWriter, "Amount: ")
			if err != nil {
				return err
			}
			out("\nResult:\n")
			if err := Run(c, []string{"faucet", recipient, amount}, out); err != nil {
				out("Error: %v\n", err)
			} else if save != nil {
				if err := save(); err != nil {
					out("Save failed: %v\n", err)
				}
			}
		case "3":
			out("\nResult:\n")
			if err := Run(c, []string{"mine"}, out); err != nil {
				out("Error: %v\n", err)
			} else if save != nil {
				if err := save(); err != nil {
					out("Save failed: %v\n", err)
				}
			}
		case "4":
			out("\nResult:\n")
			if err := Run(c, []string{"print"}, out); err != nil {
				out("Error: %v\n", err)
			} else if save != nil {
				if err := save(); err != nil {
					out("Save failed: %v\n", err)
				}
			}
		case "5":
			out("\nResult:\n")
			if err := Run(c, []string{"validate"}, out); err != nil {
				out("Error: %v\n", err)
			} else if save != nil {
				if err := save(); err != nil {
					out("Save failed: %v\n", err)
				}
			}
		case "6":
			account, err := prompt(reader, outWriter, "Account (leave empty for all): ")
			if err != nil {
				return err
			}
			out("\nResult:\n")
			if account == "" {
				if err := Run(c, []string{"balances"}, out); err != nil {
					out("Error: %v\n", err)
				} else if save != nil {
					if err := save(); err != nil {
						out("Save failed: %v\n", err)
					}
				}
			} else {
				if err := Run(c, []string{"balances", account}, out); err != nil {
					out("Error: %v\n", err)
				} else if save != nil {
					if err := save(); err != nil {
						out("Save failed: %v\n", err)
					}
				}
			}
		case "7":
			out("Exiting menu.\n")
			return nil
		default:
			out("Invalid selection. Please choose 1-7.\n")
		}

		out("\n")
	}
}

func prompt(reader *bufio.Reader, outWriter io.Writer, label string) (string, error) {
	fmt.Fprint(outWriter, label)
	return readLine(reader)
}

func readLine(reader *bufio.Reader) (string, error) {
	text, err := reader.ReadString('\n')
	if err != nil {
		if err == io.EOF {
			trimmed := strings.TrimSpace(text)
			if trimmed != "" {
				return trimmed, nil
			}
		}
		return "", err
	}
	return strings.TrimSpace(text), nil
}
