package publicapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"testing"

	wire "github.com/arctex-one/client-go/generated"
)

func TestReceivingAddressLinksAndRecovery(t *testing.T) {
	const (
		original    = `{"receiving_address_ref":"old","account_ref":"pooled","address":"original","asset":{"network":"tron_mainnet","currency":"USDT","kind":"TOKEN_CONTRACT","contract_address":"token"},"version":"9007199254740993","status":"DISABLED","successor_ref":"new"}`
		replacement = `{"receiving_address_ref":"new","account_ref":"pooled","address":"replacement","memo":"new-memo","asset":{"network":"tron_mainnet","currency":"USDT","kind":"TOKEN_CONTRACT","contract_address":"token"},"version":"1","status":"ACTIVE","predecessor_ref":"old"}`
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer test-only" {
			t.Error("receiving read changed request authority")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.URL.Path {
		case "/v1/receiving-addresses/old":
			w.Header().Set(RotationStateHeader, RotationReplaced)
			_, _ = io.WriteString(w, original)
		case "/v1/receiving-addresses/new":
			w.Header().Set(RotationStateHeader, RotationNone)
			_, _ = io.WriteString(w, replacement)
		case "/v1/receiving-address-changes":
			if r.URL.Query().Get("account_ref") != "pooled" || r.URL.Query().Get("cursor") != "checkpoint+1" {
				t.Error("lost recovery scope or opaque cursor")
			}
			_, _ = io.WriteString(w, `{"items":[{"receiving_address":`+original+`,"rotation_state":"REPLACED"},{"receiving_address":`+replacement+`,"rotation_state":"NONE"}],"has_more":false,"next_cursor":"caught-up"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := &wire.Client{HTTP: server.Client(), BaseURL: server.URL, Bearer: "test-only"}
	transport := client.HTTP.Transport
	old, err := ReadReceivingAddress(t.Context(), client, "old")
	if err != nil || old.RotationState != RotationReplaced || old.ReceivingAddress.SuccessorRef == nil {
		t.Fatalf("missing successor: %v", err)
	}
	current, err := ReadReceivingAddress(t.Context(), client, *old.ReceivingAddress.SuccessorRef)
	if err != nil || current.RotationState != RotationNone || current.ReceivingAddress.PredecessorRef == nil ||
		*current.ReceivingAddress.PredecessorRef != old.ReceivingAddress.ReceivingAddressRef ||
		current.ReceivingAddress.Memo == nil || *current.ReceivingAddress.Memo != "new-memo" ||
		current.ReceivingAddress.SuccessorRef != nil || client.HTTP.Transport != transport {
		t.Fatalf("reciprocal detail read failed or changed the shared client: %v", err)
	}
	page, err := client.ListReceivingAddressChanges(t.Context(), url.Values{"account_ref": {"pooled"}, "cursor": {"checkpoint+1"}})
	if err != nil || len(page.Items) != 2 || page.Items[0].ReceivingAddress.Version != "9007199254740993" ||
		page.Items[0].RotationState != RotationReplaced || page.HasMore || page.NextCursor != "caught-up" {
		t.Fatalf("lost revision or final checkpoint: %v", err)
	}
	var event wire.ReceivingAddressEvent
	err = json.Unmarshal([]byte(`{"event_id":"stable","delivery_id":"attempt","occurred_at":"2026-12-25T01:00:00Z","type":"receiving_address.updated","data":{"receiving_address_ref":"old","version":"9007199254740993"}}`), &event)
	if err != nil || event.EventId != "stable" || event.DeliveryId != "attempt" ||
		event.Data.ReceivingAddressRef != old.ReceivingAddress.ReceivingAddressRef || event.Data.Version != old.ReceivingAddress.Version {
		t.Fatalf("lost address event evidence: %v", err)
	}
}

func TestReceivingAddressRejectsAmbiguousEvidence(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/receiving-addresses/duplicate":
			w.Header().Add(RotationStateHeader, RotationNone)
			w.Header().Add(RotationStateHeader, RotationPending)
		case "/v1/receiving-addresses/mismatch":
			w.Header().Set(RotationStateHeader, RotationNone)
			_, _ = io.WriteString(w, `{"receiving_address_ref":"other"}`)
			return
		case "/v1/receiving-addresses/error":
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(wire.ReceivingAddress{ReceivingAddressRef: path.Base(r.URL.Path)})
	}))
	defer server.Close()
	client := &wire.Client{BaseURL: server.URL, Bearer: "test-only"}
	for _, ref := range []string{"missing", "duplicate", "mismatch"} {
		if address, err := ReadReceivingAddress(t.Context(), client, ref); err == nil || address != nil {
			t.Errorf("accepted %s evidence", ref)
		}
	}
	_, err := ReadReceivingAddress(t.Context(), client, "error")
	var response *wire.ResponseError
	if !errors.As(err, &response) || response.Status != http.StatusServiceUnavailable {
		t.Fatalf("lost upstream error: %v", err)
	}
}
