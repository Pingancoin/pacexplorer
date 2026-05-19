# pacexplorer

Pingancoin block explorer powered by `pacdata`.

## What it does

- Serves a read-only web explorer for Pingancoin chain data.
- Reads indexed data from a running `pacdata` instance.
- Provides homepage, block, transaction, address, and search flows.
- Supports paginated block lists plus paginated address UTXO and history views.
- Uses server-rendered Go templates, so it runs without a frontend toolchain.
- Supports optional short-TTL in-memory caching for pacdata-backed reads.
- Supports optional address labels for explorer pages and label-based search.

## Run

Start `pacd`, then `pacdata`, then run:

```bash
go run ./cmd/pacexplorer \
  --pacdata http://127.0.0.1:9609 \
  --listen 127.0.0.1:9709

go run ./cmd/pacexplorer \
  --pacdata http://127.0.0.1:9609 \
  --listen 127.0.0.1:9709 \
  --cachettl 5s \
  --labels ./config/labels.example.json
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

## Flags

- `--listen` HTTP listen address
- `--pacdata` upstream pacdata base URL
- `--cachettl` short in-memory cache TTL for status, block, tx, address, and rich list reads
- `--labels` optional JSON file mapping addresses to labels

## Label file format

```json
{
  "PexampleTreasuryAddress": "Treasury 3-of-5",
  "PexamplePoolFeeAddress": "Official Pool Fee"
}
```

Starter example:
- [config/labels.example.json](/Users/fanye/Documents/pacexplorer/config/labels.example.json)

## Development

```bash
go test ./...
go build ./...
```
