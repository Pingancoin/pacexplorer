package web

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Pingancoin/pacexplorer/internal/pacdata"
)

//go:embed templates/*.html static/*
var assets embed.FS

type Server struct {
	client    *pacdata.Client
	templates *template.Template
	mux       *http.ServeMux
}

type ViewData struct {
	Title     string
	ActiveNav string
	Now       time.Time
	Status    pacdata.Status
	Content   any
	Error     string
}

type HomePage struct {
	RecentBlocks []BlockListItem
	RichList     []RichListItem
	BlockPager   Pager
}

type BlockPage struct {
	Block      BlockListItem
	PrevLink   string
	NextLink   string
	TxIDs      []string
	IsTip      bool
	ConfirmTip uint32
}

type TxPage struct {
	Tx       TxView
	Inputs   []InputView
	Outputs  []OutputView
	NetValue int64
}

type AddressPage struct {
	Address      AddressHeader
	UTXOs        []UTXOView
	History      []HistoryView
	UTXOPager    Pager
	HistoryPager Pager
}

type BlockListItem struct {
	Height        uint32
	Hash          string
	PrevHash      string
	Time          time.Time
	TxCount       int
	Difficulty    string
	Subsidy       string
	Confirmations uint32
}

type RichListItem struct {
	Rank     int
	Address  string
	Balance  string
	Received string
	TxCount  int
}

type TxView struct {
	Hash          string
	Height        uint32
	BlockHash     string
	Time          time.Time
	Coinbase      bool
	InputCount    int
	OutputCount   int
	TotalOutput   string
	Confirmations uint32
}

type InputView struct {
	Hash   string
	Index  uint32
	IsNull bool
}

type OutputView struct {
	Index    uint32
	Address  string
	Value    string
	PkScript string
}

type AddressHeader struct {
	Address      string
	Balance      string
	Received     string
	Sent         string
	TxCount      int
	UTXOCount    int
	HistoryCount int
}

type UTXOView struct {
	TxHash   string
	Vout     uint32
	Value    string
	Height   uint32
	Coinbase bool
}

type HistoryView struct {
	TxHash    string
	Height    uint32
	BlockHash string
	Time      time.Time
	Coinbase  bool
	Received  string
	Sent      string
	Net       string
}

type Pager struct {
	Page       int
	TotalPages int
	PrevLink   string
	NextLink   string
}

func New(client *pacdata.Client) (*Server, error) {
	funcs := template.FuncMap{
		"shortHash": shortHash,
	}
	templates, err := template.New("").Funcs(funcs).ParseFS(assets, "templates/*.html")
	if err != nil {
		return nil, err
	}
	s := &Server{
		client:    client,
		templates: templates,
		mux:       http.NewServeMux(),
	}
	s.routes()
	return s, nil
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	staticFS, err := fs.Sub(assets, "static")
	if err != nil {
		panic(err)
	}
	s.mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	s.mux.HandleFunc("/", s.handleHome)
	s.mux.HandleFunc("/block/", s.handleBlock)
	s.mux.HandleFunc("/tx/", s.handleTx)
	s.mux.HandleFunc("/address/", s.handleAddress)
	s.mux.HandleFunc("/search", s.handleSearch)
	s.mux.HandleFunc("/healthz", s.handleHealth)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		s.renderError(w, r, http.StatusNotFound, "Page not found")
		return
	}
	status, err := s.client.Status(r.Context())
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	blockPage := queryInt(r, "page", 1)
	blocks, pager, err := s.loadRecentBlocks(r.Context(), status, blockPage, 12)
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	richlist, err := s.client.RichListPage(r.Context(), 1, 10)
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	items := make([]RichListItem, 0, len(richlist.Entries))
	for i, entry := range richlist.Entries {
		items = append(items, RichListItem{
			Rank:     i + 1,
			Address:  entry.Address,
			Balance:  pacdata.FormatPAC(entry.Balance),
			Received: pacdata.FormatPAC(entry.Received),
			TxCount:  entry.TxCount,
		})
	}
	s.render(w, "home", http.StatusOK, ViewData{
		Title:     "Pingancoin Explorer",
		ActiveNav: "home",
		Now:       time.Now(),
		Status:    status,
		Content: HomePage{
			RecentBlocks: blocks,
			RichList:     items,
			BlockPager:   pager,
		},
	})
}

func (s *Server) handleBlock(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/block/")
	if id == "" {
		s.renderError(w, r, http.StatusNotFound, "Block not found")
		return
	}
	status, err := s.client.Status(r.Context())
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	block, err := s.client.Block(r.Context(), id)
	if err != nil {
		if errors.Is(err, pacdata.ErrNotFound) {
			s.renderError(w, r, http.StatusNotFound, "Block not found")
			return
		}
		s.renderUpstreamError(w, r, err)
		return
	}
	prevLink := ""
	nextLink := ""
	if block.Height > 1 {
		prevLink = fmt.Sprintf("/block/%d", block.Height-1)
	}
	if block.Height < status.IndexedHeight {
		nextLink = fmt.Sprintf("/block/%d", block.Height+1)
	}
	s.render(w, "block", http.StatusOK, ViewData{
		Title:     fmt.Sprintf("Block %d", block.Height),
		ActiveNav: "block",
		Now:       time.Now(),
		Status:    status,
		Content: BlockPage{
			Block: BlockListItem{
				Height:        block.Height,
				Hash:          block.Hash,
				PrevHash:      block.PrevHash,
				Time:          time.Unix(block.Time, 0).UTC(),
				TxCount:       len(block.TxIDs),
				Difficulty:    block.Difficulty,
				Subsidy:       pacdata.FormatPAC(block.Subsidy),
				Confirmations: status.IndexedHeight - block.Height + 1,
			},
			PrevLink:   prevLink,
			NextLink:   nextLink,
			TxIDs:      block.TxIDs,
			IsTip:      block.Height == status.IndexedHeight,
			ConfirmTip: status.IndexedHeight,
		},
	})
}

func (s *Server) handleTx(w http.ResponseWriter, r *http.Request) {
	txid := strings.TrimPrefix(r.URL.Path, "/tx/")
	if txid == "" {
		s.renderError(w, r, http.StatusNotFound, "Transaction not found")
		return
	}
	status, err := s.client.Status(r.Context())
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	tx, err := s.client.Tx(r.Context(), txid)
	if err != nil {
		if errors.Is(err, pacdata.ErrNotFound) {
			s.renderError(w, r, http.StatusNotFound, "Transaction not found")
			return
		}
		s.renderUpstreamError(w, r, err)
		return
	}
	inputs := make([]InputView, 0, len(tx.Vin))
	for _, vin := range tx.Vin {
		inputs = append(inputs, InputView{
			Hash:   vin.Hash,
			Index:  vin.Index,
			IsNull: vin.Hash == strings.Repeat("0", 64),
		})
	}
	outputs := make([]OutputView, 0, len(tx.Vout))
	var total int64
	for _, vout := range tx.Vout {
		total += vout.Value
		outputs = append(outputs, OutputView{
			Index:    vout.N,
			Address:  vout.Address,
			Value:    pacdata.FormatPAC(vout.Value),
			PkScript: vout.PkScript,
		})
	}
	s.render(w, "tx", http.StatusOK, ViewData{
		Title:     "Transaction " + shortHash(tx.Hash),
		ActiveNav: "tx",
		Now:       time.Now(),
		Status:    status,
		Content: TxPage{
			Tx: TxView{
				Hash:          tx.Hash,
				Height:        tx.Height,
				BlockHash:     tx.BlockHash,
				Time:          time.Unix(tx.Time, 0).UTC(),
				Coinbase:      tx.Coinbase,
				InputCount:    len(tx.Vin),
				OutputCount:   len(tx.Vout),
				TotalOutput:   pacdata.FormatPAC(total),
				Confirmations: status.IndexedHeight - tx.Height + 1,
			},
			Inputs:   inputs,
			Outputs:  outputs,
			NetValue: total,
		},
	})
}

func (s *Server) handleAddress(w http.ResponseWriter, r *http.Request) {
	address := strings.TrimPrefix(r.URL.Path, "/address/")
	if address == "" {
		s.renderError(w, r, http.StatusNotFound, "Address not found")
		return
	}
	status, err := s.client.Status(r.Context())
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	record, err := s.client.Address(r.Context(), address)
	if err != nil {
		if errors.Is(err, pacdata.ErrNotFound) {
			s.renderError(w, r, http.StatusNotFound, "Address not found")
			return
		}
		s.renderUpstreamError(w, r, err)
		return
	}
	utxoPage := queryInt(r, "utxo_page", 1)
	historyPage := queryInt(r, "history_page", 1)
	utxoList, err := s.client.AddressUTXOs(r.Context(), address, utxoPage, 10)
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	historyList, err := s.client.AddressHistory(r.Context(), address, historyPage, 10)
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	utxos := make([]UTXOView, 0, len(utxoList.Entries))
	for _, utxo := range utxoList.Entries {
		utxos = append(utxos, UTXOView{
			TxHash:   utxo.TxHash,
			Vout:     utxo.Vout,
			Value:    pacdata.FormatPAC(utxo.Value),
			Height:   utxo.Height,
			Coinbase: utxo.Coinbase,
		})
	}
	history := make([]HistoryView, 0, len(historyList.Entries))
	for _, item := range historyList.Entries {
		history = append(history, HistoryView{
			TxHash:    item.TxHash,
			Height:    item.Height,
			BlockHash: item.BlockHash,
			Time:      time.Unix(item.Time, 0).UTC(),
			Coinbase:  item.Coinbase,
			Received:  pacdata.FormatPAC(item.Received),
			Sent:      pacdata.FormatPAC(item.Sent),
			Net:       pacdata.FormatPAC(item.Net),
		})
	}
	s.render(w, "address", http.StatusOK, ViewData{
		Title:     "Address " + shortHash(record.Address),
		ActiveNav: "address",
		Now:       time.Now(),
		Status:    status,
		Content: AddressPage{
			Address: AddressHeader{
				Address:      record.Address,
				Balance:      pacdata.FormatPAC(record.Balance),
				Received:     pacdata.FormatPAC(record.Received),
				Sent:         pacdata.FormatPAC(record.Sent),
				TxCount:      record.TxCount,
				UTXOCount:    len(record.UTXOs),
				HistoryCount: len(record.History),
			},
			UTXOs:        utxos,
			History:      history,
			UTXOPager:    pagerForAddress(record.Address, "utxo_page", utxoList.PageInfo, historyPage),
			HistoryPager: pagerForAddress(record.Address, "history_page", historyList.PageInfo, utxoPage),
		},
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	ctx := r.Context()
	if isNumeric(query) {
		if _, err := s.client.Block(ctx, query); err == nil {
			http.Redirect(w, r, "/block/"+query, http.StatusSeeOther)
			return
		}
	}
	if isHexHash(query) {
		if _, err := s.client.Block(ctx, query); err == nil {
			http.Redirect(w, r, "/block/"+query, http.StatusSeeOther)
			return
		}
		if _, err := s.client.Tx(ctx, query); err == nil {
			http.Redirect(w, r, "/tx/"+query, http.StatusSeeOther)
			return
		}
	}
	if _, err := s.client.Address(ctx, query); err == nil {
		http.Redirect(w, r, "/address/"+query, http.StatusSeeOther)
		return
	}
	s.renderError(w, r, http.StatusNotFound, "No block, transaction, or address matched that search")
}

func (s *Server) loadRecentBlocks(ctx context.Context, status pacdata.Status, page int, count int) ([]BlockListItem, Pager, error) {
	if count <= 0 {
		return nil, Pager{}, nil
	}
	list, err := s.client.Blocks(ctx, page, count)
	if err != nil {
		return nil, Pager{}, err
	}
	items := make([]BlockListItem, 0, len(list.Entries))
	for _, block := range list.Entries {
		items = append(items, BlockListItem{
			Height:        block.Height,
			Hash:          block.Hash,
			PrevHash:      block.PrevHash,
			Time:          time.Unix(block.Time, 0).UTC(),
			TxCount:       len(block.TxIDs),
			Difficulty:    block.Difficulty,
			Subsidy:       pacdata.FormatPAC(block.Subsidy),
			Confirmations: status.IndexedHeight - block.Height + 1,
		})
	}
	return items, pagerFromPageInfo(list.PageInfo, "/"), nil
}

func (s *Server) render(w http.ResponseWriter, name string, statusCode int, data ViewData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = s.templates.ExecuteTemplate(w, name, data)
}

func (s *Server) renderError(w http.ResponseWriter, r *http.Request, statusCode int, message string) {
	status, _ := s.client.Status(context.Background())
	s.render(w, "error", statusCode, ViewData{
		Title:     "Explorer",
		ActiveNav: "error",
		Now:       time.Now(),
		Status:    status,
		Error:     message,
	})
}

func (s *Server) renderUpstreamError(w http.ResponseWriter, r *http.Request, err error) {
	s.renderError(w, r, http.StatusBadGateway, "Explorer could not reach pacdata right now.")
}

func isNumeric(input string) bool {
	if input == "" {
		return false
	}
	for _, r := range input {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func isHexHash(input string) bool {
	if len(input) != 64 {
		return false
	}
	for _, r := range input {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') {
			return false
		}
	}
	return true
}

func shortHash(input string) string {
	if len(input) <= 14 {
		return input
	}
	return input[:10] + "..." + input[len(input)-4:]
}

func queryInt(r *http.Request, key string, fallback int) int {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func pagerFromPageInfo(info pacdata.PageInfo, basePath string) Pager {
	pager := Pager{
		Page:       info.Page,
		TotalPages: info.TotalPages,
	}
	if info.HasPrev {
		pager.PrevLink = fmt.Sprintf("%s?page=%d", basePath, info.Page-1)
	}
	if info.HasNext {
		pager.NextLink = fmt.Sprintf("%s?page=%d", basePath, info.Page+1)
	}
	return pager
}

func pagerForAddress(address string, field string, info pacdata.PageInfo, otherPage int) Pager {
	pager := Pager{
		Page:       info.Page,
		TotalPages: info.TotalPages,
	}
	base := "/address/" + address
	if info.HasPrev {
		pager.PrevLink = fmt.Sprintf("%s?%s=%d&%s=%d", base, field, info.Page-1, otherField(field), otherPage)
	}
	if info.HasNext {
		pager.NextLink = fmt.Sprintf("%s?%s=%d&%s=%d", base, field, info.Page+1, otherField(field), otherPage)
	}
	return pager
}

func otherField(field string) string {
	if field == "utxo_page" {
		return "history_page"
	}
	return "utxo_page"
}
