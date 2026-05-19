package web_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Pingancoin/pacexplorer/internal/pacdata"
	"github.com/Pingancoin/pacexplorer/internal/web"
)

func TestExplorerPages(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/status":
			_, _ = w.Write([]byte(`{"network":"simnet","indexed_height":2,"indexed_hash":"block2","indexed_at":"2026-05-17T04:30:48Z","blocks":2,"transactions":2,"addresses":1}`))
		case "/blocks":
			_, _ = w.Write([]byte(`{"page":1,"limit":12,"total":2,"total_pages":1,"has_prev":false,"has_next":false,"entries":[{"height":2,"hash":"block2","prevhash":"block1","bits":"207fffff","nonce":0,"time":1780272300,"difficulty":"1.0000","subsidy":1692065961,"txids":["tx2"]},{"height":1,"hash":"block1","prevhash":"genesis","bits":"207fffff","nonce":0,"time":1780272150,"difficulty":"1.0000","subsidy":1692065961,"txids":["tx1"]}]}`))
		case "/blocks/2":
			_, _ = w.Write([]byte(`{"height":2,"hash":"block2","prevhash":"block1","bits":"207fffff","nonce":0,"time":1780272300,"difficulty":"1.0000","subsidy":1692065961,"txids":["tx2"]}`))
		case "/blocks/1":
			_, _ = w.Write([]byte(`{"height":1,"hash":"block1","prevhash":"genesis","bits":"207fffff","nonce":0,"time":1780272150,"difficulty":"1.0000","subsidy":1692065961,"txids":["tx1"]}`))
		case "/tx/tx2":
			_, _ = w.Write([]byte(`{"hash":"tx2","height":2,"block_hash":"block2","time":1780272300,"coinbase":true,"vin":[{"hash":"0000000000000000000000000000000000000000000000000000000000000000","index":4294967295}],"vout":[{"n":0,"value":1607462662,"address":"Paddr","pkscript":"script"}]}`))
		case "/address/Paddr":
			_, _ = w.Write([]byte(`{"address":"Paddr","balance":1607462662,"received":1607462662,"sent":0,"tx_count":1,"utxos":[{"tx_hash":"tx2","vout":0,"value":1607462662,"height":2,"coinbase":true}],"history":[{"tx_hash":"tx2","height":2,"block_hash":"block2","time":1780272300,"coinbase":true,"received":1607462662,"sent":0,"net":1607462662}]}`))
		case "/address/Paddr/utxos":
			_, _ = w.Write([]byte(`{"address":"Paddr","page":1,"limit":10,"total":1,"total_pages":1,"has_prev":false,"has_next":false,"entries":[{"tx_hash":"tx2","vout":0,"value":1607462662,"height":2,"coinbase":true}]}`))
		case "/address/Paddr/history":
			_, _ = w.Write([]byte(`{"address":"Paddr","page":1,"limit":10,"total":1,"total_pages":1,"has_prev":false,"has_next":false,"entries":[{"tx_hash":"tx2","height":2,"block_hash":"block2","time":1780272300,"coinbase":true,"received":1607462662,"sent":0,"net":1607462662}]}`))
		case "/richlist":
			_, _ = w.Write([]byte(`{"page":1,"limit":10,"total":1,"total_pages":1,"has_prev":false,"has_next":false,"entries":[{"address":"Paddr","balance":1607462662,"received":1607462662,"sent":0,"tx_count":1}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	server, err := web.New(pacdata.New(upstream.URL), web.Options{
		CacheTTL: 30 * time.Second,
		Labels: map[string]string{
			"Paddr": "Treasury",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	app := httptest.NewServer(server.Handler())
	defer app.Close()

	for _, path := range []string{"/", "/block/2", "/tx/tx2", "/address/Paddr"} {
		resp, err := http.Get(app.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s returned %s", path, resp.Status)
		}
		body := mustReadBody(t, resp)
		if path == "/" && !strings.Contains(body, "Treasury") {
			t.Fatalf("home page missing label: %s", body)
		}
		if path == "/address/Paddr" && !strings.Contains(body, "Treasury") {
			t.Fatalf("address page missing label: %s", body)
		}
	}
}

func TestSearchRedirects(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/blocks":
			http.NotFound(w, r)
		case "/blocks/2":
			_, _ = w.Write([]byte(`{"height":2,"hash":"block2","prevhash":"block1","bits":"207fffff","nonce":0,"time":1780272300,"difficulty":"1.0000","subsidy":1692065961,"txids":["tx2"]}`))
		case "/blocks/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa":
			http.NotFound(w, r)
		case "/tx/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa":
			_, _ = w.Write([]byte(`{"hash":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","height":2,"block_hash":"block2","time":1780272300,"coinbase":false,"vin":[],"vout":[]}`))
		case "/address/Paddr":
			_, _ = w.Write([]byte(`{"address":"Paddr","balance":1,"received":1,"sent":0,"tx_count":1,"utxos":[],"history":[]}`))
		case "/address/Paddr/utxos":
			_, _ = w.Write([]byte(`{"address":"Paddr","page":1,"limit":10,"total":0,"total_pages":0,"has_prev":false,"has_next":false,"entries":[]}`))
		case "/address/Paddr/history":
			_, _ = w.Write([]byte(`{"address":"Paddr","page":1,"limit":10,"total":0,"total_pages":0,"has_prev":false,"has_next":false,"entries":[]}`))
		case "/status":
			_, _ = w.Write([]byte(fmt.Sprintf(`{"network":"simnet","indexed_height":2,"indexed_hash":"block2","indexed_at":"%s","blocks":2,"transactions":2,"addresses":1}`, time.Now().UTC().Format(time.RFC3339))))
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	server, err := web.New(pacdata.New(upstream.URL), web.Options{
		Labels: map[string]string{
			"Paddr": "Treasury",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	app := httptest.NewServer(server.Handler())
	defer app.Close()

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	checkRedirect := func(query string, target string) {
		t.Helper()
		resp, err := client.Get(app.URL + "/search?q=" + query)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("search %q returned %s", query, resp.Status)
		}
		if got := resp.Header.Get("Location"); got != target {
			t.Fatalf("search %q redirected to %q, want %q", query, got, target)
		}
	}

	checkRedirect("2", "/block/2")
	checkRedirect(strings.Repeat("a", 64), "/tx/"+strings.Repeat("a", 64))
	checkRedirect("Paddr", "/address/Paddr")
	checkRedirect("Treasury", "/address/Paddr")
}

func TestHelpers(t *testing.T) {
	_ = context.Background()
	if got := pacdata.FormatPAC(123456789); got != "1.23456789" {
		t.Fatalf("FormatPAC = %s", got)
	}
}

func TestHealthEndpoint(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/status" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"network":"simnet","indexed_height":2,"indexed_hash":"block2","indexed_at":"2026-05-17T04:30:48Z","blocks":2,"transactions":2,"addresses":1}`))
	}))
	defer upstream.Close()

	server, err := web.New(pacdata.New(upstream.URL), web.Options{})
	if err != nil {
		t.Fatal(err)
	}
	app := httptest.NewServer(server.Handler())
	defer app.Close()

	resp, err := http.Get(app.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health returned %s", resp.Status)
	}
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload["ok"] != true {
		t.Fatalf("health payload = %#v", payload)
	}
}

func TestHomeCaching(t *testing.T) {
	var statusHits atomic.Int32
	var blocksHits atomic.Int32
	var richHits atomic.Int32

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/status":
			statusHits.Add(1)
			_, _ = w.Write([]byte(`{"network":"simnet","indexed_height":2,"indexed_hash":"block2","indexed_at":"2026-05-17T04:30:48Z","blocks":2,"transactions":2,"addresses":1}`))
		case "/blocks":
			blocksHits.Add(1)
			_, _ = w.Write([]byte(`{"page":1,"limit":12,"total":2,"total_pages":1,"has_prev":false,"has_next":false,"entries":[{"height":2,"hash":"block2","prevhash":"block1","bits":"207fffff","nonce":0,"time":1780272300,"difficulty":"1.0000","subsidy":1692065961,"txids":["tx2"]},{"height":1,"hash":"block1","prevhash":"genesis","bits":"207fffff","nonce":0,"time":1780272150,"difficulty":"1.0000","subsidy":1692065961,"txids":["tx1"]}]}`))
		case "/richlist":
			richHits.Add(1)
			_, _ = w.Write([]byte(`{"page":1,"limit":10,"total":1,"total_pages":1,"has_prev":false,"has_next":false,"entries":[{"address":"Paddr","balance":1607462662,"received":1607462662,"sent":0,"tx_count":1}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	server, err := web.New(pacdata.New(upstream.URL), web.Options{CacheTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	app := httptest.NewServer(server.Handler())
	defer app.Close()

	for i := 0; i < 2; i++ {
		resp, err := http.Get(app.URL + "/")
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("home returned %s", resp.Status)
		}
		resp.Body.Close()
	}

	if got := statusHits.Load(); got != 1 {
		t.Fatalf("status hits = %d, want 1", got)
	}
	if got := blocksHits.Load(); got != 1 {
		t.Fatalf("blocks hits = %d, want 1", got)
	}
	if got := richHits.Load(); got != 1 {
		t.Fatalf("richlist hits = %d, want 1", got)
	}
}

func mustReadBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
