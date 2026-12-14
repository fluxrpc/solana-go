package rpc

import (
	"errors"
	"net/http"
	"testing"
)

func TestClientSendBundle(t *testing.T) {
	client, ts := newTestClient(t)
	ts.result = "bundle-id"
	id, err := client.SendBundle(t.Context(), []string{"AQ==", "Ag==", "Aw==", "BA==", "BQ=="})
	if err != nil || id != "bundle-id" {
		t.Fatalf("SendBundle = %q, %v", id, err)
	}
	requireLastRequest(t, ts, "sendBundle", `[["AQ==","Ag==","Aw==","BA==","BQ=="],{"encoding":"base64"}]`)
}

func TestClientSendBundleInvalidSize(t *testing.T) {
	client, ts := newTestClient(t)
	for _, txs := range [][]string{nil, make([]string, 6)} {
		if _, err := client.SendBundle(t.Context(), txs); err == nil {
			t.Fatalf("SendBundle accepted %d transactions", len(txs))
		}
	}
	if ts.lastReq.Method != "" {
		t.Fatalf("unexpected RPC call to %s", ts.lastReq.Method)
	}
}

func TestClientSendBundleErrors(t *testing.T) {
	client, ts := newTestClient(t)
	txs := []string{"AQ=="}
	if id, err := client.SendBundle(t.Context(), txs); err == nil || id != "" {
		t.Fatalf("null result returned %q, %v", id, err)
	}

	ts.status = http.StatusBadRequest
	ts.rpcErr = &RPCError{Code: -32602, Message: "invalid bundle"}
	id, err := client.SendBundle(t.Context(), txs)
	var rpcErr *RPCError
	if id != "" || !errors.As(err, &rpcErr) || rpcErr.Code != -32602 {
		t.Fatalf("RPC rejection returned %q, %v", id, err)
	}
}
