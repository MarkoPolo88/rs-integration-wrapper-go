package client

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/MarkoPolo88/rs-integration-wrapper-go/exceptions"
)

func resolveURL(baseURI, endpoint string) (string, error) {
	base, err := url.Parse(baseURI)
	if err != nil {
		return "", err
	}
	ref, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	return base.ResolveReference(ref).String(), nil
}

func Execute(
	httpClient *http.Client,
	baseURI, method, endpoint string,
	opts *RequestOptions,
	baseHeaders map[string]string,
	respType string,
) (*Response, error) {
	if opts == nil {
		opts = &RequestOptions{}
	}

	var bodyReader io.Reader
	contentType := ""
	switch {
	case opts.JSON != nil:
		encoded, err := json.Marshal(opts.JSON)
		if err != nil {
			return nil, exceptions.NewRSIntegrationError(err.Error(), 0)
		}
		bodyReader = bytes.NewReader(encoded)
		contentType = "application/json"
	case opts.Body != "":
		bodyReader = bytes.NewReader([]byte(opts.Body))
	}

	fullURL, err := resolveURL(baseURI, endpoint)
	if err != nil {
		return nil, exceptions.NewRSIntegrationError(err.Error(), 0)
	}

	req, err := http.NewRequest(strings.ToUpper(method), fullURL, bodyReader)
	if err != nil {
		return nil, exceptions.NewRSIntegrationError(err.Error(), 0)
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range baseHeaders {
		req.Header.Set(k, v)
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, exceptions.NewRSIntegrationError(err.Error(), 0)
	}

	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, exceptions.NewRSIntegrationError(
			http.StatusText(resp.StatusCode),
			resp.StatusCode,
		)
	}

	return FromHTTPResponse(resp, respType)
}
