package publicapi

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	wire "github.com/arctex-one/client-go/generated"
)

func TestAsyncQuotationAdmissionsRecoverWithOriginalInputs(t *testing.T) {
	for _, bulk := range []bool{false, true} {
		name, path := "standalone", "/v1/quote-requests"
		if bulk {
			name, path = "bulk", path+"/batch"
		}
		t.Run(name, func(t *testing.T) {
			var first []byte
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer test-only" {
					t.Error("authorization changed")
				}
				if r.Method == http.MethodGet && r.URL.Path == "/v1/quote-requests/job-1" {
					_, _ = w.Write([]byte(`{"request_ref":"job-1","state":"COMPLETED","items":[{"idempotency_key":"row","state":"FAILED","error":{"code":"INVALID_REQUEST","message":"Invalid request","request_id":"quote-1"}}]}`))
					return
				}
				if r.Method != http.MethodPost || r.URL.Path != path || r.Header.Get("Idempotency-Key") != "retained-key" {
					t.Errorf("submission identity changed: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				raw, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if first == nil {
					first = raw
					w.WriteHeader(http.StatusServiceUnavailable)
					_, _ = w.Write([]byte(`{"code":"DEPENDENCY_UNAVAILABLE"}`))
					return
				}
				if !bytes.Equal(raw, first) {
					t.Error("replay changed request input")
				}
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte(`{"request_ref":"job-1"}`))
			}))
			defer server.Close()
			client := wire.Client{BaseURL: server.URL, Bearer: "test-only", HTTP: server.Client()}
			post := func() (*wire.QuoteRequestAcceptance, error) {
				if bulk {
					return client.SubmitQuoteBatchRequest(t.Context(), nil, "retained-key", wire.QuoteBatchRequest{})
				}
				return client.SubmitQuoteRequest(t.Context(), nil, "retained-key", wire.QuoteRequest{Amount: "1.00"})
			}
			_, err := post()
			var unavailable *wire.ResponseError
			if !errors.As(err, &unavailable) || unavailable.Status != http.StatusServiceUnavailable {
				t.Fatalf("uncertain response evidence lost: %v", err)
			}
			accepted, err := post()
			if err != nil || accepted.RequestRef != "job-1" {
				t.Fatalf("replayed admission = %v, %v", accepted, err)
			}
			result, err := client.GetQuoteRequest(t.Context(), accepted.RequestRef, nil)
			if err != nil || result.State != "COMPLETED" || len(result.Items) != 1 || result.Items[0].Error.Code != "INVALID_REQUEST" {
				t.Fatalf("status = %v, %v", result, err)
			}
		})
	}
}
