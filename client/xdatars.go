package client

import "net/http"

type XDataRS struct {
	baseURI    string
	httpClient *http.Client
}

var _ Client = (*XDataRS)(nil)

func NewXDataRS(httpClient *http.Client) *XDataRS {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &XDataRS{baseURI: "https://xdata.rs.ge", httpClient: httpClient}
}

func (c *XDataRS) Request(method, endpoint string, options *RequestOptions) (*Response, error) {
	return Execute(c.httpClient, c.baseURI, method, endpoint, options, nil, TypeJSON)
}
