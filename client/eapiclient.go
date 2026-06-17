package client

import "net/http"

type EApiClient struct {
	baseURI    string
	httpClient *http.Client
}

var _ Client = (*EApiClient)(nil)

func NewEApiClient(httpClient *http.Client) *EApiClient {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &EApiClient{baseURI: "https://eapi.rs.ge/", httpClient: httpClient}
}

func (c *EApiClient) Request(method, endpoint string, options *RequestOptions) (*Response, error) {
	return Execute(c.httpClient, c.baseURI, method, endpoint, options, nil, TypeJSON)
}
