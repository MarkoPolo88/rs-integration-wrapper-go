package models

import (
	"fmt"
	"strings"

	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/waybill/enum"
)

type Transferable interface {
	Transfer() string
}

type Good struct {
	ID          int
	WName       string
	UnitID      int
	UnitTXT     string
	Quantity    float64
	Price       float64
	Status      int
	Amount      float64
	BarCode     string
	AID         int
	VatType     int
	QuantityExt string
	WoodLabel   string
	WID         int
}

var _ Transferable = (*Good)(nil)

func (g *Good) Transfer() string {
	return fmt.Sprintf(`
            <GOODS>
                <ID>%s</ID>
                <W_NAME>%s</W_NAME>
                <UNIT_ID>%d</UNIT_ID>
                <UNIT_TXT>%s</UNIT_TXT>
                <QUANTITY>%s</QUANTITY>
                <PRICE>%s</PRICE>
                <STATUS>%d</STATUS>
                <AMOUNT>%s</AMOUNT>
                <BAR_CODE>%s</BAR_CODE>
                <A_ID>%d</A_ID>
                <VAT_TYPE>%d</VAT_TYPE>
                <QUANTITY_EXT>%s</QUANTITY_EXT>
                <WOOD_LABEL>%s</WOOD_LABEL>
                <W_ID>%d</W_ID>
            </GOODS>
        `,
		formatInt(g.ID), g.WName, g.UnitID, g.UnitTXT,
		formatFloat(g.Quantity), formatFloat(g.Price), g.Status,
		formatFloat(g.Amount), g.BarCode, g.AID, g.VatType,
		g.QuantityExt, g.WoodLabel, g.WID,
	)
}

type WoodDocument struct {
	ID          int
	Document    string
	Date        string
	Description string
	Status      int
}

var _ Transferable = (*WoodDocument)(nil)

func (w *WoodDocument) Transfer() string {
	return fmt.Sprintf(`
        <WOODDOCUMENT>
            <ID>%d</ID>
            <DOC_N>%s</DOC_N>
            <DOC_DATE>%s</DOC_DATE>
            <DOC_DESC>%s</DOC_DESC>
            <STATUS>%d</STATUS>
        </WOODDOCUMENT>
        `, w.ID, w.Document, w.Date, w.Description, w.Status)
}

type WayBill struct {
	SubWayBill    []*WayBill
	GoodList      []*Good
	WoodDocuments []*WoodDocument

	ID             int
	Type           enum.WayBillTypes
	BuyerTin       *string
	CheckBuyerTin  *int
	BuyerName      *string
	StartAddress   string
	EndAddress     string
	DriverTin      *string
	CheckDriverTin *enum.CitizenType
	DriverName     *string
	TransportCoast *float64
	ReceptionInfo  *string
	ReceiverInfo   *string
	DeliveryDate   *string
	Status         enum.WayBillStatuses
	SellerUniqueID int
	ParID          *int
	FullAmount     float64
	CarNumber      *string
	WayBillNumber  *string
	SUserID        string
	BeginDate      string
	TranCostPayer  enum.TransportCostTypes
	TransID        enum.WaybillTransportTypes
	TransTxt       *string
	Comment        *string
	Category       int
	IsMed          int
}

var _ Transferable = (*WayBill)(nil)

func (w *WayBill) Transfer() string {
	var subWayBills, goods, woods strings.Builder
	for _, sub := range w.SubWayBill {
		subWayBills.WriteString(sub.Transfer())
	}
	for _, g := range w.GoodList {
		goods.WriteString(g.Transfer())
	}
	for _, d := range w.WoodDocuments {
		woods.WriteString(d.Transfer())
	}

	return fmt.Sprintf(`
            <WAYBILL>
                <SUB_WAYBILLS>%s</SUB_WAYBILLS>
                <GOODS_LIST>
                    %s
                </GOODS_LIST>
                <WOOD_DOCS_LIST>
                    %s
                </WOOD_DOCS_LIST>
                <ID>%d</ID>
                <TYPE>%d</TYPE>
                <BUYER_TIN>%s</BUYER_TIN>
                <CHEK_BUYER_TIN>%s</CHEK_BUYER_TIN>
                <BUYER_NAME>%s</BUYER_NAME>
                <START_ADDRESS>%s</START_ADDRESS>
                <END_ADDRESS>%s</END_ADDRESS>
                <DRIVER_TIN>%s</DRIVER_TIN>
                <CHEK_DRIVER_TIN>%s</CHEK_DRIVER_TIN>
                <DRIVER_NAME>%s</DRIVER_NAME>
                <TRANSPORT_COAST>%s</TRANSPORT_COAST>
                <RECEPTION_INFO>%s</RECEPTION_INFO>
                <RECEIVER_INFO>%s</RECEIVER_INFO>
                <DELIVERY_DATE>%s</DELIVERY_DATE>
                <STATUS>%d</STATUS>
                <SELER_UN_ID>%d</SELER_UN_ID>
                <PAR_ID>%s</PAR_ID>
                <FULL_AMOUNT>%s</FULL_AMOUNT>
                <CAR_NUMBER>%s</CAR_NUMBER>
                <WAYBILL_NUMBER>%s</WAYBILL_NUMBER>
                <S_USER_ID>%s</S_USER_ID>
                <BEGIN_DATE>%s</BEGIN_DATE>
                <TRAN_COST_PAYER>%d</TRAN_COST_PAYER>
                <TRANS_ID>%d</TRANS_ID>
                <TRANS_TXT>%s</TRANS_TXT>
                <COMMENT>%s</COMMENT>
                <CATEGORY>%d</CATEGORY>
                <IS_MED>%d</IS_MED>
            </WAYBILL>
        `,
		subWayBills.String(), goods.String(), woods.String(),
		w.ID, int(w.Type),
		strPtr(w.BuyerTin), intPtr(w.CheckBuyerTin), strPtr(w.BuyerName),
		w.StartAddress, w.EndAddress,
		strPtr(w.DriverTin), citizenPtr(w.CheckDriverTin), strPtr(w.DriverName),
		floatPtr(w.TransportCoast), strPtr(w.ReceptionInfo), strPtr(w.ReceiverInfo),
		strPtr(w.DeliveryDate), int(w.Status), w.SellerUniqueID,
		intPtr(w.ParID), formatFloat(w.FullAmount), strPtr(w.CarNumber),
		strPtr(w.WayBillNumber), w.SUserID, w.BeginDate,
		int(w.TranCostPayer), int(w.TransID), strPtr(w.TransTxt),
		strPtr(w.Comment), w.Category, w.IsMed,
	)
}

func strPtr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func intPtr(p *int) string {
	if p == nil {
		return ""
	}
	return fmt.Sprintf("%d", *p)
}

func floatPtr(p *float64) string {
	if p == nil {
		return ""
	}
	return formatFloat(*p)
}

func citizenPtr(p *enum.CitizenType) string {
	if p == nil {
		return ""
	}
	return fmt.Sprintf("%d", int(*p))
}

func formatInt(v int) string {
	return fmt.Sprintf("%d", v)
}

func formatFloat(v float64) string {
	return strings.TrimSuffix(fmt.Sprintf("%v", v), ".0")
}
