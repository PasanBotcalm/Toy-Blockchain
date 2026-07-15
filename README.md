# Toy Blockchain

A small toy blockchain implemented in Go with:

- a proof-of-work block chain
- a simple ledger for account balances
- a pending transaction pool
- a CLI that supports one-shot commands and an interactive menu

## Build and run

From the project root:

```bash
go run .
```

## CLI commands

```bash
go run . addtx <sender> <recipient> <amount>
go run . faucet <recipient> <amount>
go run . mine
go run . print
go run . validate
go run . balances [account]
```

## Design notes

- The genesis block is deterministic and uses a fixed timestamp and nonce.
- Amounts are stored as signed 64-bit integers to avoid floating-point and NaN issues.
- The chain validates both committed blocks and the pending transaction pool.
- The project uses a simple, package-based structure: `block`, `blockchain`, `ledger`, `mining`, `storage`, `transaction`, and `cli`.

## Testing

```bash
go test ./...
```
