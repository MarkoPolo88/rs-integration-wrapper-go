package service

import (
	"errors"

	"github.com/MarkoPolo88/rs-integration-wrapper-go/client"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/invoice"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/invoice/enum"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/exceptions"
)

type InvoiceService struct {
	client client.Client
}

func NewInvoiceService(c client.Client) *InvoiceService {
	return &InvoiceService{client: c}
}

func (s *InvoiceService) Check(username, password string, userID *int) *client.Response {
	return s.execute("chek", invoice.Check(username, password, userID))
}

func (s *InvoiceService) ChangeInvoiceStatus(username, password string, userID, invID int, status enum.InvoiceStatus) *client.Response {
	return s.execute("change_invoice_status", invoice.ChangeInvoiceStatus(username, password, userID, invID, status))
}

func (s *InvoiceService) execute(endpoint, payload string) *client.Response {
	resp, err := s.client.Request("POST", endpoint, &client.RequestOptions{Body: payload})
	if err != nil {
		var rsErr *exceptions.RSIntegrationError
		if errors.As(err, &rsErr) {
			return client.NewResponse(map[string]interface{}{"message": rsErr.Message}, rsErr.Code, nil)
		}
		return client.NewResponse(map[string]interface{}{"message": err.Error()}, 0, nil)
	}
	return resp
}
