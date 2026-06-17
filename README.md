# rs-integration-wrapper-go

A Go client library for integrating with the Georgian Revenue Service (rs.ge).

It gives Go applications a typed, ready-to-use way to talk to the rs.ge
services: authenticating against the eAPI, looking up public taxpayer
information, and managing waybills and invoices (creating, sending, confirming,
closing, deleting them, plus the supporting lookups like units, transport types,
barcodes and car numbers). The library handles the request building, the SOAP
envelopes, response parsing and error wrapping so you only deal with plain Go
types and method calls.

> Under development.

If you need the same functionality in PHP / Laravel, use
[`j3dyy/rs-integration-wrapper`](https://github.com/j3dyy/rs-integration-wrapper) —
this project is its Go counterpart and follows the same structure one-to-one:

| PHP (`j3dyy/rs-integration-wrapper`)       | Go (`MarkoPolo88/rs-integration-wrapper-go`)      |
| ------------------------------------------ | ------------------------------------------------- |
| `RS`                                       | `rs.RS`                                           |
| `Exceptions\RSIntegrationException`        | `exceptions.RSIntegrationError`                   |
| `Client\IClient`                           | `client.Client`                                   |
| `Client\IRSResponse` / `RSResponse`        | `client.RSResponse` / `client.Response`           |
| `Client\QueryBuilder`                      | `client.QueryBuilder`                             |
| `Client\EApiClient`                        | `client.EApiClient`                               |
| `Client\XDataRS`                           | `client.XDataRS`                                  |
| `Client\WayBill\WayBillClient`             | `waybill.Client`                                  |
| `Client\WayBill\WayBillBuilder`            | `waybill.Builder`                                 |
| `Client\WayBill\Translator`                | `waybill` package functions                       |
| `Client\WayBill\Service\WayBillService`    | `waybill/service.WayBillService`                  |
| `Client\WayBill\Models\*`                  | `waybill/models.*`                                |
| `Client\WayBill\Enum\*`                    | `waybill/enum.*`                                  |
| `Client\Invoice\InvoiceClient`             | `invoice.Client`                                  |
| `Client\Invoice\InvoiceTranslator`         | `invoice` package functions                       |
| `Client\Invoice\Service\InvoiceService`    | `invoice/service.InvoiceService`                  |
| `Client\Invoice\Enum\InvoiceStatus`        | `invoice/enum.InvoiceStatus`                      |

## Install

```sh
go get github.com/MarkoPolo88/rs-integration-wrapper-go
```

## Usage

```go
package main

import (
	"fmt"

	rs "github.com/MarkoPolo88/rs-integration-wrapper-go"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/waybill"
)

func main() {
	client := rs.Default()

	// Authenticate against the eAPI.
	resp := client.Authenticate("username", "password")
	fmt.Println(resp.GetStatusCode(), resp.Get("DATA"))

	// Public taxpayer info.
	info := client.GetPublicInfo("123456789")
	fmt.Println(info.GetResponse())

	// WayBill service.
	wb := client.WayBillService()
	users := wb.CheckServiceUser("username", "password")
	fmt.Println(users.GetResponse())

	// Build a waybill listing query.
	query := waybill.NewBuilder("username", "password").
		BuyerTin("123456789").
		Status([]int{1, 2})
	list := wb.ListSubscribedSellerWaybills(query)
	fmt.Println(list.GetResponse())

	// Invoice service.
	inv := client.InvoiceService()
	fmt.Println(inv.Check("username", "password", nil).GetResponse())
}
```

## Design notes

- Transport-level failures are returned as Go `error` values from
  `client.Client.Request`. The `RS` facade and the services follow the PHP
  behaviour of catching those and wrapping them into an error `Response`, so they
  return `*client.Response` carrying the message and status code.
- SOAP/XML responses are converted to a generic `map[string]interface{}`.
- Any 4xx/5xx response becomes an `RSIntegrationError` carrying the status code.
- Optional fields are modelled as Go pointers; a nil pointer renders as an empty
  XML element.
- A custom `*http.Client` (e.g. with a stubbed `Transport`) can be injected into
  every client constructor for testing — see `rs_test.go`.

## Test

```sh
go test ./...
```
