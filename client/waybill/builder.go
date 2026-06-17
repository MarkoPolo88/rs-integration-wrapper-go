package waybill

import (
	"fmt"
	"strings"
	"time"

	"github.com/MarkoPolo88/rs-integration-wrapper-go/client"
)

type Builder struct {
	query strings.Builder
}

var _ client.QueryBuilder = (*Builder)(nil)

func NewBuilder(username, password string) *Builder {
	b := &Builder{}
	b.query.WriteString(prepend("su", username))
	b.query.WriteString(prepend("sp", password))
	return b
}

func (b *Builder) Status(statuses []int) *Builder {
	b.query.WriteString(prepend("statuses", joinComma(statuses)))
	return b
}

func (b *Builder) CarNumber(carNumber string) *Builder {
	b.query.WriteString(prepend("car_number", carNumber))
	return b
}

func (b *Builder) SellerTin(sellerTin string) *Builder {
	b.query.WriteString(prepend("seller_tin", sellerTin))
	return b
}

func (b *Builder) BuyerTin(buyerTin string) *Builder {
	b.query.WriteString(prepend("buyer_tin", buyerTin))
	return b
}

func (b *Builder) IsConfirmed(isConfirmed int) *Builder {
	b.query.WriteString(prepend("is_confirmed", fmt.Sprintf("%d", isConfirmed)))
	return b
}

func (b *Builder) BeginDateStart(date string) *Builder {
	b.query.WriteString(prepend("begin_date_s", maskDate(date)))
	return b
}

func (b *Builder) BeginDateEnd(date string) *Builder {
	b.query.WriteString(prepend("begin_date_e", maskDate(date)))
	return b
}

func (b *Builder) CreatedDateStart(date string) *Builder {
	b.query.WriteString(prepend("create_date_s", maskDate(date)))
	return b
}

func (b *Builder) CreatedDateEnd(date string) *Builder {
	b.query.WriteString(prepend("create_date_e", maskDate(date)))
	return b
}

func (b *Builder) DriverTin(driverTin string) *Builder {
	b.query.WriteString(prepend("driver_tin", driverTin))
	return b
}

func (b *Builder) DeliveryDateStart(date string) *Builder {
	b.query.WriteString(prepend("delivery_date_s", maskDate(date)))
	return b
}

func (b *Builder) DeliveryDateEnd(date string) *Builder {
	b.query.WriteString(prepend("delivery_date_e", maskDate(date)))
	return b
}

func (b *Builder) FullAmount(amount float64) *Builder {
	b.query.WriteString(prepend("full_amount", strings.TrimSuffix(fmt.Sprintf("%v", amount), ".0")))
	return b
}

func (b *Builder) WayBillNumber(wayBillNumber string) *Builder {
	b.query.WriteString(prepend("waybill_number", wayBillNumber))
	return b
}

func (b *Builder) CloseDateStart(date string) *Builder {
	b.query.WriteString(prepend("close_date_s", maskDate(date)))
	return b
}

func (b *Builder) CloseDateEnd(date string) *Builder {
	b.query.WriteString(prepend("close_date_e", maskDate(date)))
	return b
}

func (b *Builder) UserIds(userIDs []int) *Builder {
	b.query.WriteString(prepend("s_user_ids", joinComma(userIDs)))
	return b
}

func (b *Builder) Comment(comment string) *Builder {
	b.query.WriteString(prepend("comment", comment))
	return b
}

func (b *Builder) WayBillTypes(types []int) *Builder {
	b.query.WriteString(prepend("itypes", joinComma(types)))
	return b
}

func (b *Builder) GetQuery() string {
	return b.query.String()
}

func maskDate(date string) string {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, date); err == nil {
			return t.Format("2006-01-02T15:04:05Z")
		}
	}
	return date
}

func prepend(key, value string) string {
	return fmt.Sprintf("\n<%s>%s</%s>", key, value, key)
}

func joinComma(values []int) string {
	var sb strings.Builder
	for _, v := range values {
		sb.WriteString(fmt.Sprintf("%d,", v))
	}
	return sb.String()
}
