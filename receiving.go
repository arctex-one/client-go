package publicapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	wire "github.com/arctex-one/client-go/generated"
)

// ReadReceivingAddress reads one generation, combining the rotation header
// with the generated response. Callers must verify the account, exact asset,
// status and reciprocal links against their saved mapping before display.
func ReadReceivingAddress(ctx context.Context, client *wire.Client, ref string) (*wire.ReceivingAddressChange, error) {
	if client == nil || ref == "" {
		return nil, errors.New("receiving address client and reference required")
	}
	// Capture only this call's header. Keep the generated client's signing,
	// redirect and response-size policies and leave shared clients unchanged.
	requestClient := *client
	httpClient := http.Client{}
	if client.HTTP != nil {
		httpClient = *client.HTTP
	}
	capture := &rotationTransport{RoundTripper: httpClient.Transport}
	if capture.RoundTripper == nil {
		capture.RoundTripper = http.DefaultTransport
	}
	httpClient.Transport = capture
	requestClient.HTTP = &httpClient
	address, err := requestClient.GetReceivingAddress(ctx, ref, nil)
	if err != nil {
		return nil, err
	}
	if address.ReceivingAddressRef != ref || capture.state == "" || strings.Contains(capture.state, ",") {
		return nil, errors.New("missing or inconsistent receiving address evidence")
	}
	return &wire.ReceivingAddressChange{ReceivingAddress: *address, RotationState: capture.state}, nil
}

type rotationTransport struct {
	http.RoundTripper
	state string
}

func (t *rotationTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	response, err := t.RoundTripper.RoundTrip(req)
	if err == nil && response != nil {
		if values := response.Header.Values(RotationStateHeader); len(values) == 1 {
			t.state = strings.TrimSpace(values[0])
		}
	}
	return response, err
}
