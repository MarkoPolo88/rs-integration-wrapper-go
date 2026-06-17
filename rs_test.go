package rs_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"testing"

	rs "github.com/MarkoPolo88/rs-integration-wrapper-go"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/client"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/waybill"
)

type mockTransport struct {
	responses []*http.Response
	idx       int
}

func (m *mockTransport) RoundTrip(*http.Request) (*http.Response, error) {
	resp := m.responses[m.idx]
	m.idx++
	return resp, nil
}

func newResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"X-Foo": []string{"Bar"}},
		Body:       io.NopCloser(bytes.NewBufferString(body)),
	}
}

func mustJSON(v map[string]interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func authSuccessMock() map[string]interface{} {
	return map[string]interface{}{
		"DATA": map[string]interface{}{
			"ACCESS_TOKEN":  "fafo",
			"EXPIRES_IN":    2400,
			"MASKED_MOBILE": "",
		},
		"STATUS": map[string]interface{}{
			"ID":   0,
			"TEXT": "წარმატებით დასრულდა",
		},
	}
}

func rsInfoSuccessMock() map[string]interface{} {
	return map[string]interface{}{
		"DATA": map[string]interface{}{
			"Tin":        "000000000",
			"Address":    "xxxxx / xxxx ",
			"IsVatPayer": false,
			"IsDiplomat": false,
			"UnID":       0,
			"Name":       "LTD FOO",
		},
		"STATUS": map[string]interface{}{
			"ID":   0,
			"TEXT": "ended",
		},
	}
}

func eApiMock() client.Client {
	transport := &mockTransport{responses: []*http.Response{
		newResponse(200, mustJSON(authSuccessMock())),
		newResponse(401, mustJSON(authSuccessMock())),
		newResponse(500, ""),
		newResponse(200, mustJSON(rsInfoSuccessMock())),
		newResponse(401, mustJSON(rsInfoSuccessMock())),
	}}
	return client.NewEApiClient(&http.Client{Transport: transport})
}

func wayBillMock() client.Client {
	transport := &mockTransport{responses: []*http.Response{
		newResponse(200, ""),
	}}
	return waybill.NewClient(&http.Client{Transport: transport})
}

func jsonRoundTrip(v map[string]interface{}) map[string]interface{} {
	var out map[string]interface{}
	b, _ := json.Marshal(v)
	_ = json.Unmarshal(b, &out)
	return out
}

func TestAuthentication(t *testing.T) {
	wb := wayBillMock()
	r := rs.New(eApiMock(), wb, wb, wb)

	resp := r.Authenticate("", "")
	if resp.GetStatusCode() != 200 {
		t.Fatalf("expected 200, got %d", resp.GetStatusCode())
	}
	if !reflect.DeepEqual(resp.GetResponse(), jsonRoundTrip(authSuccessMock())) {
		t.Fatalf("unexpected response body: %#v", resp.GetResponse())
	}

	if got := r.Authenticate("", "").GetStatusCode(); got != 401 {
		t.Fatalf("expected 401, got %d", got)
	}

	if got := r.Authenticate("", "").GetStatusCode(); got != 500 {
		t.Fatalf("expected 500, got %d", got)
	}
}

func TestUserInfo(t *testing.T) {
	wb := wayBillMock()
	r := rs.New(eApiMock(), wb, wb, wb)

	r.Authenticate("", "")
	r.Authenticate("", "")
	r.Authenticate("", "")

	resp := r.UserInfo("", "")
	if resp.GetStatusCode() != 200 {
		t.Fatalf("expected 200, got %d", resp.GetStatusCode())
	}
	if !reflect.DeepEqual(resp.GetResponse(), jsonRoundTrip(rsInfoSuccessMock())) {
		t.Fatalf("unexpected response body: %#v", resp.GetResponse())
	}

	if got := r.UserInfo("", "").GetStatusCode(); got != 401 {
		t.Fatalf("expected 401, got %d", got)
	}
}
