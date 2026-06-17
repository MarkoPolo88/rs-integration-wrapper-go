package invoice

import (
	"fmt"

	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/invoice/enum"
)

func Inject(body string) string {
	return `
        <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
            <soap:Body>
            ` + body + `
            </soap:Body>
        </soap:Envelope>
        `
}

func Check(username, password string, userID *int) string {
	userIDTag := ""
	if userID != nil {
		userIDTag = fmt.Sprintf("<user_id>%d</user_id>", *userID)
	}
	return Inject(fmt.Sprintf(`
            <chek xmlns="http://tempuri.org/">
                <su>%s</su>
                <sp>%s</sp>
                %s
            </chek>
        `, username, password, userIDTag))
}

func ChangeInvoiceStatus(username, password string, userID, invID int, status enum.InvoiceStatus) string {
	return Inject(fmt.Sprintf(`
            <change_invoice_status xmlns="http://tempuri.org/">
                <user_id>%d</user_id>
                <inv_id>%d</inv_id>
                <status>%d</status>
                <su>%s</su>
                <sp>%s</sp>
            </change_invoice_status>
        `, userID, invID, int(status), username, password))
}
