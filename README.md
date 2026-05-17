# pacexplorer

Minimal Pingancoin block explorer powered by `pacdata`.

## What it does

- Serves a read-only web explorer for Pingancoin chain data.
- Reads indexed data from a running `pacdata` instance.
- Provides homepage, block, transaction, address, and search flows.
- Supports paginated block lists plus paginated address UTXO and history views.
- Uses server-rendered Go templates, so it runs without a frontend toolchain.

## Run

Start `pacd`, then `pacdata`, then run:

```bash
go run ./cmd/pacexplorer \
  --pacdata http://127.0.0.1:9609 \
  --listen 127.0.0.1:9709
```

Open [http://127.0.0.1:9709](http://127.0.0.1:9709).

## Routes

- `/`
- `/?page=2`
- `/block/{height-or-hash}`
- `/tx/{txid}`
- `/address/{address}`
- `/address/{address}?utxo_page=2&history_page=2`
- `/search?q=...`
- `/healthz`

## Development

```bash
go test ./...
go build ./...
```
