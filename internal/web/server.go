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
	"sync"
	"time"

	"github.com/Pingancoin/pacexplorer/internal/pacdata"
)

//go:embed templates/*.html static/*
var assets embed.FS

type Server struct {
	client    *pacdata.Client
	templates *template.Template
	mux       *http.ServeMux
	cacheTTL  time.Duration
	labels    map[string]string
	cacheMu   sync.Mutex
	cache     map[string]cacheEntry
}

type Options struct {
	CacheTTL time.Duration
	Labels   map[string]string
}

type cacheEntry struct {
	expiresAt time.Time
	value     any
}

type ViewData struct {
	Title     string
	ActiveNav string
	Now       time.Time
	Lang      string
	Languages []LanguageOption
	Status    pacdata.Status
	Content   any
	Error     string
}

type LanguageOption struct {
	Code  string
	Label string
}

type HomePage struct {
	RecentBlocks []BlockListItem
	RichList     []RichListItem
	BlockPager   Pager
	Summary      HomeSummary
}

type HomeSummary struct {
	AverageBlockGap string
	AverageTxPerBlk string
	TipAge          string
	IndexAge        string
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
	Label    string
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
	Label    string
	Value    string
	PkScript string
}

type AddressHeader struct {
	Address      string
	Label        string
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

func New(client *pacdata.Client, opts Options) (*Server, error) {
	funcs := template.FuncMap{
		"shortHash":           shortHash,
		"humanDuration":       humanDuration,
		"humanDurationSigned": humanDurationSigned,
		"t":                   translate,
	}
	templates, err := template.New("").Funcs(funcs).ParseFS(assets, "templates/*.html")
	if err != nil {
		return nil, err
	}
	s := &Server{
		client:    client,
		templates: templates,
		mux:       http.NewServeMux(),
		cacheTTL:  opts.CacheTTL,
		labels:    cloneLabels(opts.Labels),
		cache:     map[string]cacheEntry{},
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
	status, err := s.client.Status(r.Context())
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"ok":false,"upstream":"unreachable"}` + "\n"))
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, `{"ok":true,"network":%q,"indexed_height":%d,"indexed_at":%q}`+"\n", status.Network, status.IndexedHeight, status.IndexedAt.UTC().Format(time.RFC3339))
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		s.renderError(w, r, http.StatusNotFound, "Page not found")
		return
	}
	status, err := s.status(r.Context())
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
	richlist, err := s.richListPage(r.Context(), 1, 10)
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	items := make([]RichListItem, 0, len(richlist.Entries))
	for i, entry := range richlist.Entries {
		items = append(items, RichListItem{
			Rank:     i + 1,
			Address:  entry.Address,
			Label:    s.labelFor(entry.Address),
			Balance:  pacdata.FormatPAC(entry.Balance),
			Received: pacdata.FormatPAC(entry.Received),
			TxCount:  entry.TxCount,
		})
	}
	s.render(w, r, "home", http.StatusOK, ViewData{
		Title:     "Pingancoin Explorer",
		ActiveNav: "home",
		Now:       time.Now(),
		Status:    status,
		Content: HomePage{
			RecentBlocks: blocks,
			RichList:     items,
			BlockPager:   pager,
			Summary:      summarizeHome(status, blocks, time.Now().UTC()),
		},
	})
}

func (s *Server) handleBlock(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/block/")
	if id == "" {
		s.renderError(w, r, http.StatusNotFound, "Block not found")
		return
	}
	status, err := s.status(r.Context())
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	block, err := s.block(r.Context(), id)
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
	s.render(w, r, "block", http.StatusOK, ViewData{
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
	status, err := s.status(r.Context())
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	tx, err := s.tx(r.Context(), txid)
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
			Label:    s.labelFor(vout.Address),
			Value:    pacdata.FormatPAC(vout.Value),
			PkScript: vout.PkScript,
		})
	}
	s.render(w, r, "tx", http.StatusOK, ViewData{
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
	status, err := s.status(r.Context())
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	record, err := s.address(r.Context(), address)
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
	utxoList, err := s.addressUTXOs(r.Context(), address, utxoPage, 10)
	if err != nil {
		s.renderUpstreamError(w, r, err)
		return
	}
	historyList, err := s.addressHistory(r.Context(), address, historyPage, 10)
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
	s.render(w, r, "address", http.StatusOK, ViewData{
		Title:     "Address " + shortHash(record.Address),
		ActiveNav: "address",
		Now:       time.Now(),
		Status:    status,
		Content: AddressPage{
			Address: AddressHeader{
				Address:      record.Address,
				Label:        s.labelFor(record.Address),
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
		if _, err := s.block(ctx, query); err == nil {
			http.Redirect(w, r, "/block/"+query, http.StatusSeeOther)
			return
		}
	}
	if isHexHash(query) {
		if _, err := s.block(ctx, query); err == nil {
			http.Redirect(w, r, "/block/"+query, http.StatusSeeOther)
			return
		}
		if _, err := s.tx(ctx, query); err == nil {
			http.Redirect(w, r, "/tx/"+query, http.StatusSeeOther)
			return
		}
	}
	if _, err := s.address(ctx, query); err == nil {
		http.Redirect(w, r, "/address/"+query, http.StatusSeeOther)
		return
	}
	if address, ok := s.findAddressByLabel(query); ok {
		http.Redirect(w, r, "/address/"+address, http.StatusSeeOther)
		return
	}
	s.renderError(w, r, http.StatusNotFound, "No block, transaction, or address matched that search")
}

func (s *Server) loadRecentBlocks(ctx context.Context, status pacdata.Status, page int, count int) ([]BlockListItem, Pager, error) {
	if count <= 0 {
		return nil, Pager{}, nil
	}
	list, err := s.blocks(ctx, page, count)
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

func (s *Server) render(w http.ResponseWriter, r *http.Request, name string, statusCode int, data ViewData) {
	lang := requestLang(r)
	if r.URL.Query().Get("lang") != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     "pacexplorer_lang",
			Value:    lang,
			Path:     "/",
			MaxAge:   60 * 60 * 24 * 365,
			SameSite: http.SameSiteLaxMode,
		})
	}
	data.Lang = lang
	data.Languages = languageOptions()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(statusCode)
	_ = s.templates.ExecuteTemplate(w, name, data)
}

func (s *Server) renderError(w http.ResponseWriter, r *http.Request, statusCode int, message string) {
	status, _ := s.status(context.Background())
	s.render(w, r, "error", statusCode, ViewData{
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

func requestLang(r *http.Request) string {
	if lang := normalizeLang(r.URL.Query().Get("lang")); lang != "" {
		return lang
	}
	if cookie, err := r.Cookie("pacexplorer_lang"); err == nil {
		if lang := normalizeLang(cookie.Value); lang != "" {
			return lang
		}
	}
	for _, part := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		if lang := normalizeLang(strings.TrimSpace(strings.Split(part, ";")[0])); lang != "" {
			return lang
		}
	}
	return "en"
}

func normalizeLang(lang string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	switch {
	case lang == "en" || strings.HasPrefix(lang, "en-"):
		return "en"
	case lang == "zh" || lang == "zh-cn" || lang == "zh-hans" || strings.HasPrefix(lang, "zh-hans-"):
		return "zh-CN"
	case lang == "ja" || strings.HasPrefix(lang, "ja-"):
		return "ja"
	case lang == "ko" || strings.HasPrefix(lang, "ko-"):
		return "ko"
	default:
		return ""
	}
}

func languageOptions() []LanguageOption {
	return []LanguageOption{
		{Code: "en", Label: "English"},
		{Code: "zh-CN", Label: "简体中文"},
		{Code: "ja", Label: "日本語"},
		{Code: "ko", Label: "한국어"},
	}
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

func (s *Server) status(ctx context.Context) (pacdata.Status, error) {
	return cachedFetch(s, "status", func() (pacdata.Status, error) {
		return s.client.Status(ctx)
	})
}

func (s *Server) block(ctx context.Context, id string) (pacdata.Block, error) {
	return cachedFetch(s, "block:"+id, func() (pacdata.Block, error) {
		return s.client.Block(ctx, id)
	})
}

func (s *Server) blocks(ctx context.Context, page int, limit int) (pacdata.BlockListResponse, error) {
	key := fmt.Sprintf("blocks:%d:%d", page, limit)
	return cachedFetch(s, key, func() (pacdata.BlockListResponse, error) {
		return s.client.Blocks(ctx, page, limit)
	})
}

func (s *Server) tx(ctx context.Context, txid string) (pacdata.Tx, error) {
	return cachedFetch(s, "tx:"+txid, func() (pacdata.Tx, error) {
		return s.client.Tx(ctx, txid)
	})
}

func (s *Server) address(ctx context.Context, address string) (pacdata.Address, error) {
	return cachedFetch(s, "address:"+address, func() (pacdata.Address, error) {
		return s.client.Address(ctx, address)
	})
}

func (s *Server) richListPage(ctx context.Context, page int, limit int) (pacdata.RichListResponse, error) {
	key := fmt.Sprintf("richlist:%d:%d", page, limit)
	return cachedFetch(s, key, func() (pacdata.RichListResponse, error) {
		return s.client.RichListPage(ctx, page, limit)
	})
}

func (s *Server) addressUTXOs(ctx context.Context, address string, page int, limit int) (pacdata.AddressUTXOListResponse, error) {
	key := fmt.Sprintf("utxos:%s:%d:%d", address, page, limit)
	return cachedFetch(s, key, func() (pacdata.AddressUTXOListResponse, error) {
		return s.client.AddressUTXOs(ctx, address, page, limit)
	})
}

func (s *Server) addressHistory(ctx context.Context, address string, page int, limit int) (pacdata.AddressHistoryListResponse, error) {
	key := fmt.Sprintf("history:%s:%d:%d", address, page, limit)
	return cachedFetch(s, key, func() (pacdata.AddressHistoryListResponse, error) {
		return s.client.AddressHistory(ctx, address, page, limit)
	})
}

func cachedFetch[T any](s *Server, key string, fetch func() (T, error)) (T, error) {
	var zero T
	if s.cacheTTL <= 0 {
		return fetch()
	}
	now := time.Now()
	s.cacheMu.Lock()
	if entry, ok := s.cache[key]; ok && now.Before(entry.expiresAt) {
		if typed, ok := entry.value.(T); ok {
			s.cacheMu.Unlock()
			return typed, nil
		}
		delete(s.cache, key)
	}
	s.cacheMu.Unlock()

	value, err := fetch()
	if err != nil {
		return zero, err
	}

	s.cacheMu.Lock()
	s.cache[key] = cacheEntry{
		expiresAt: now.Add(s.cacheTTL),
		value:     value,
	}
	s.cacheMu.Unlock()
	return value, nil
}

func (s *Server) labelFor(address string) string {
	if address == "" {
		return ""
	}
	return s.labels[address]
}

func (s *Server) findAddressByLabel(query string) (string, bool) {
	query = strings.TrimSpace(strings.ToLower(query))
	if query == "" {
		return "", false
	}
	for address, label := range s.labels {
		if strings.ToLower(strings.TrimSpace(label)) == query {
			return address, true
		}
	}
	return "", false
}

func cloneLabels(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k == "" || v == "" {
			continue
		}
		out[k] = v
	}
	return out
}

func summarizeHome(status pacdata.Status, blocks []BlockListItem, now time.Time) HomeSummary {
	summary := HomeSummary{
		TipAge:   "n/a",
		IndexAge: humanDuration(now.Sub(status.IndexedAt)),
	}
	if len(blocks) > 0 {
		summary.TipAge = humanDuration(now.Sub(blocks[0].Time))
		var txTotal int
		for _, block := range blocks {
			txTotal += block.TxCount
		}
		summary.AverageTxPerBlk = fmt.Sprintf("%.2f", float64(txTotal)/float64(len(blocks)))
	}
	if len(blocks) > 1 {
		var totalGap time.Duration
		for i := 0; i < len(blocks)-1; i++ {
			gap := blocks[i].Time.Sub(blocks[i+1].Time)
			if gap < 0 {
				gap = -gap
			}
			totalGap += gap
		}
		summary.AverageBlockGap = humanDuration(totalGap / time.Duration(len(blocks)-1))
	}
	if summary.AverageBlockGap == "" {
		summary.AverageBlockGap = "n/a"
	}
	if summary.AverageTxPerBlk == "" {
		summary.AverageTxPerBlk = "n/a"
	}
	if status.IndexedAt.IsZero() {
		summary.IndexAge = "n/a"
	}
	return summary
}

func humanDuration(d time.Duration) string {
	if d < 0 {
		d = -d
	}
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
	default:
		return fmt.Sprintf("%dd %dh", int(d.Hours()/24), int(d.Hours())%24)
	}
}

func humanDurationSigned(d time.Duration) string {
	if d == 0 {
		return "0s"
	}
	if d < 0 {
		return "-" + humanDuration(-d)
	}
	return humanDuration(d)
}
