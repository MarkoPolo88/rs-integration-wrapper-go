package waybill

import (
	"net/http"

	"github.com/MarkoPolo88/rs-integration-wrapper-go/client"
)

type Client struct {
	baseURI    string
	httpClient *http.Client
}

var _ client.Client = (*Client)(nil)

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &Client{
		baseURI:    "https://services.rs.ge/WayBillService/WayBillService.asmx",
		httpClient: httpClient,
	}
}

func (c *Client) Request(method, endpoint string, options *client.RequestOptions) (*client.Response, error) {
	headers := map[string]string{"Content-Type": "text/xml; charset=UTF-8"}
	return client.Execute(c.httpClient, c.baseURI, method, "?op="+endpoint, options, headers, client.TypeWayBill)
}
