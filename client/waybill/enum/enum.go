package enum

type WaybillTransportTypes int

const (
	TransportAutomobile                 WaybillTransportTypes = 1
	TransportRailway                    WaybillTransportTypes = 2
	TransportAviation                   WaybillTransportTypes = 3
	TransportOther                      WaybillTransportTypes = 4
	TransportAutomobileDifferentCountry WaybillTransportTypes = 6
	TransportCarrier                    WaybillTransportTypes = 7
	TransportMoped                      WaybillTransportTypes = 8
)

type TransportCostTypes int

const (
	PayingBuyer  TransportCostTypes = 1
	PayingSeller TransportCostTypes = 2
)

type CitizenType int

const (
	Citizen    CitizenType = 1
	NotCitizen CitizenType = 0
)

type WayBillTypes int

const (
	WayBillDistribution          WayBillTypes = 4
	WayBillSubWayBill            WayBillTypes = 6
	WayBillWithTransportation    WayBillTypes = 2
	WayBillWithoutTransportation WayBillTypes = 3
	WayBillReturn                WayBillTypes = 5
	WayBillDomesticShipping      WayBillTypes = 1
)

type WayBillStatuses int

const (
	StatusActive   WayBillStatuses = 1
	StatusSaved    WayBillStatuses = 0
	StatusFinished WayBillStatuses = 2
)

type RSService string

const (
	ServiceWayBill RSService = "waybill"
	ServiceInvoice RSService = "invoice"
)
