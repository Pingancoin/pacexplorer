package pacdata

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const atomsPerCoin = 100_000_000

type Client struct {
	baseURL string
	http    *http.Client
}

type Status struct {
	Network       string    `json:"network"`
	IndexedHeight uint32    `json:"indexed_height"`
	IndexedHash   string    `json:"indexed_hash"`
	IndexedAt     time.Time `json:"indexed_at"`
	BlockCount    int       `json:"blocks"`
	TxCount       int       `json:"transactions"`
	AddressCount  int       `json:"addresses"`
}

type Block struct {
	Height     uint32   `json:"height"`
	Hash       string   `json:"hash"`
	PrevHash   string   `json:"prevhash"`
	Bits       string   `json:"bits"`
	Nonce      uint32   `json:"nonce"`
	Time       int64    `json:"time"`
	Difficulty string   `json:"difficulty,omitempty"`
	Subsidy    int64    `json:"subsidy,omitempty"`
	TxIDs      []string `json:"txids"`
}

type Tx struct {
	Hash      string  `json:"hash"`
	Height    uint32  `json:"height"`
	BlockHash string  `json:"block_hash"`
	Time      int64   `json:"time"`
	Coinbase  bool    `json:"coinbase"`
	Vin       []TxIn  `json:"vin"`
	Vout      []TxOut `json:"vout"`
}

type TxIn struct {
	Hash  string `json:"hash"`
	Index uint32 `json:"index"`
}

type TxOut struct {
	N        uint32 `json:"n"`
	Value    int64  `json:"value"`
	PkScript string `json:"pkscript"`
	Address  string `json:"address,omitempty"`
}

type Address struct {
	Address  string           `json:"address"`
	Balance  int64            `json:"balance"`
	Received int64            `json:"received"`
	Sent     int64            `json:"sent"`
	TxCount  int              `json:"tx_count"`
	UTXOs    []AddressUTXO    `json:"utxos"`
	History  []AddressHistory `json:"history"`
}

type AddressUTXO struct {
	TxHash   string `json:"tx_hash"`
	Vout     uint32 `json:"vout"`
	Value    int64  `json:"value"`
	Height   uint32 `json:"height"`
	Coinbase bool   `json:"coinbase"`
}

type AddressHistory struct {
	TxHash    string `json:"tx_hash"`
	Height    uint32 `json:"height"`
	BlockHash string `json:"block_hash"`
	Time      int64  `json:"time"`
	Coinbase  bool   `json:"coinbase"`
	Received  int64  `json:"received"`
	Sent      int64  `json:"sent"`
	Net       int64  `json:"net"`
}

type AddressSummary struct {
	Address  string `json:"address"`
	Balance  int64  `json:"balance"`
	Received int64  `json:"received"`
	Sent     int64  `json:"sent"`
	TxCount  int    `json:"tx_count"`
}

type RichListResponse struct {
	Limit   int              `json:"limit"`
	Entries []AddressSummary `json:"entries"`
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) Status(ctx context.Context) (Status, error) {
	var status Status
	err := c.get(ctx, "/status", &status)
	return status, err
}

func (c *Client) Block(ctx context.Context, id string) (Block, error) {
	var block Block
	err := c.get(ctx, "/blocks/"+url.PathEscape(id), &block)
	return block, err
}

func (c *Client) Tx(ctx context.Context, txid string) (Tx, error) {
	var tx Tx
	err := c.get(ctx, "/tx/"+url.PathEscape(txid), &tx)
	return tx, err
}

func (c *Client) Address(ctx context.Context, address string) (Address, error) {
	var result Address
	err := c.get(ctx, "/address/"+url.PathEscape(address), &result)
	return result, err
}

func (c *Client) RichList(ctx context.Context, limit int) (RichListResponse, error) {
	var list RichListResponse
	path := fmt.Sprintf("/richlist?limit=%d", limit)
	err := c.get(ctx, path, &list)
	return list, err
}

func (c *Client) get(ctx context.Context, path string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("pacdata %s returned %s", path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}

func FormatPAC(value int64) string {
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}
	return fmt.Sprintf("%s%d.%08d", sign, value/atomsPerCoin, value%atomsPerCoin)
}
