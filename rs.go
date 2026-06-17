package rs

import (
	"errors"
	"fmt"

	"github.com/MarkoPolo88/rs-integration-wrapper-go/client"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/invoice"
	invoicesvc "github.com/MarkoPolo88/rs-integration-wrapper-go/client/invoice/service"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/waybill"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/waybill/enum"
	waybillsvc "github.com/MarkoPolo88/rs-integration-wrapper-go/client/waybill/service"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/exceptions"
)

type RS struct {
	eAPIClient     client.Client
	wayBillClient  client.Client
	publicRSClient client.Client
	invoiceClient  client.Client
}

func New(eAPIClient, wayBillClient, publicRSClient, invoiceClient client.Client) *RS {
	return &RS{
		eAPIClient:     eAPIClient,
		wayBillClient:  wayBillClient,
		publicRSClient: publicRSClient,
		invoiceClient:  invoiceClient,
	}
}

func Default() *RS {
	return New(
		client.NewEApiClient(nil),
		waybill.NewClient(nil),
		client.NewXDataRS(nil),
		invoice.NewClient(nil),
	)
}

func (r *RS) GetService(rsService enum.RSService) (interface{}, error) {
	switch rsService {
	case enum.ServiceWayBill:
		return waybillsvc.NewWayBillService(r.wayBillClient), nil
	case enum.ServiceInvoice:
		return invoicesvc.NewInvoiceService(r.invoiceClient), nil
	default:
		return nil, exceptions.NewRSIntegrationError(
			fmt.Sprintf("service %s not iplemented", string(rsService)), 0,
		)
	}
}

func (r *RS) WayBillService() *waybillsvc.WayBillService {
	return waybillsvc.NewWayBillService(r.wayBillClient)
}

func (r *RS) InvoiceService() *invoicesvc.InvoiceService {
	return invoicesvc.NewInvoiceService(r.invoiceClient)
}

func (r *RS) Authenticate(username, password string) *client.Response {
	return r.executeEApi("Users/Authenticate", "POST", map[string]interface{}{
		"USERNAME": username,
		"PASSWORD": password,
	}, nil)
}

func (r *RS) GetPublicInfo(identCode string) *client.Response {
	resp, err := r.publicRSClient.Request("post", "TaxPayer/RSPublicInfo", &client.RequestOptions{
		JSON:    map[string]interface{}{"IdentCode": identCode},
		Headers: map[string]string{"Content-Type": "application/json"},
	})
	if err != nil {
		return wrapError(err)
	}
	return resp
}

func (r *RS) UserInfo(rsUser, token string) *client.Response {
	return r.executeEApi("Org/GetOrgInfoByTin", "POST", map[string]interface{}{
		"Tin": rsUser,
	}, map[string]string{
		"Authorization": "Bearer " + token,
		"Content-Type":  "application/json",
	})
}

func (r *RS) executeEApi(endpoint, method string, payload map[string]interface{}, headers map[string]string) *client.Response {
	resp, err := r.eAPIClient.Request(method, endpoint, &client.RequestOptions{
		JSON:    payload,
		Headers: headers,
	})
	if err != nil {
		return wrapError(err)
	}
	return resp
}

func wrapError(err error) *client.Response {
	var rsErr *exceptions.RSIntegrationError
	if errors.As(err, &rsErr) {
		return client.NewResponse(map[string]interface{}{"message": rsErr.Message}, rsErr.Code, nil)
	}
	return client.NewResponse(map[string]interface{}{"message": err.Error()}, 0, nil)
}
