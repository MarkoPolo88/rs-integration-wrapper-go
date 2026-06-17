package waybill

import "fmt"

func Inject(body string) string {
	return `
        <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
				<soap:Body>
				` + body + `
				</soap:Body>
		</soap:Envelope>
        `
}

func CheckServiceUser(username, password string) string {
	return Inject(fmt.Sprintf(`
            <chek_service_user xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
			</chek_service_user>
        `, username, password))
}

func GetServiceUsers(username, password string) string {
	return Inject(fmt.Sprintf(`
            <get_service_users xmlns="http://tempuri.org/">
				<user_name>%s</user_name>
				<user_password>%s</user_password>
			</get_service_users>
        `, username, password))
}

func UpdateServiceUser(username, password, ip, name, serviceUser, servicePsw string) string {
	if serviceUser == "" {
		serviceUser = username
	}
	if servicePsw == "" {
		servicePsw = password
	}
	return Inject(fmt.Sprintf(`
            <update_service_user xmlns="http://tempuri.org/">
                <user_name>%s</user_name>
                <user_password>%s</user_password>
                <ip>%s</ip>
                <name>%s</name>
				<su>%s</su>
				<sp>%s</sp>
			</update_service_user>
        `, serviceUser, servicePsw, ip, name, username, password))
}

func GetWayBill(username, password string, wayBillID int) string {
	return Inject(fmt.Sprintf(`
            <get_waybill xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
			</get_waybill>
        `, username, password, wayBillID))
}

func SendWaybill(username, password string, wayBillID int) string {
	return Inject(fmt.Sprintf(`
            <send_waybill xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
			</send_waybill>
        `, username, password, wayBillID))
}

func ConfirmWaybill(username, password string, wayBillID int) string {
	return Inject(fmt.Sprintf(`
            <confirm_waybill xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
			</confirm_waybill>
        `, username, password, wayBillID))
}

func ConfirmWaybillByDate(username, password string, wayBillID int, beginDate string) string {
	return Inject(fmt.Sprintf(`
            <send_waybill_vd xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
				<begin_date>%s</begin_date>
			</send_waybill_vd>
        `, username, password, wayBillID, beginDate))
}

func CloseWayBill(username, password string, wayBillID int) string {
	return Inject(fmt.Sprintf(`
            <close_waybill xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
			</close_waybill>
        `, username, password, wayBillID))
}

func CloseWaybillByDate(username, password string, wayBillID int, beginDate string) string {
	return Inject(fmt.Sprintf(`
            <close_waybill_vd xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
				<begin_date>%s</begin_date>
			</close_waybill_vd>
        `, username, password, wayBillID, beginDate))
}

func DeleteWayBill(username, password string, wayBillID int) string {
	return Inject(fmt.Sprintf(`
            <del_waybill xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
			</del_waybill>
        `, username, password, wayBillID))
}

func RefuseWayBill(username, password string, wayBillID int) string {
	return Inject(fmt.Sprintf(`
            <ref_waybill xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
			</ref_waybill>
        `, username, password, wayBillID))
}

func SaveWayBillTransporter(
	username, password string,
	wayBillID int,
	carNumber, driverTin string,
	checkDriverTin int,
	driverName string,
	transID int,
	transTxt, receptionInfo, receiverInfo string,
) string {
	return Inject(fmt.Sprintf(`
            <save_waybill_transporter xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
				<car_number>%s</car_number>
				<driver_tin>%s</driver_tin>
				<chek_driver_tin>%d</chek_driver_tin>
				<driver_name>%s</driver_name>
				<trans_id>%d</trans_id>
				<trans_txt>%s</trans_txt>
				<reception_info>%s</reception_info>
				<receiver_inf>%s</receiver_inf>
			</save_waybill_transporter>
        `, username, password, wayBillID, carNumber, driverTin, checkDriverTin,
		driverName, transID, transTxt, receptionInfo, receiverInfo))
}

func SendWayBillTransporter(username, password string, wayBillID int, beginDate, wayBillNumber string) string {
	return Inject(fmt.Sprintf(`
            <send_waybill_transporter xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
				<begin_date>%s</begin_date>
				<waybill_number>%s</waybill_number>
			</send_waybill_transporter>
        `, username, password, wayBillID, beginDate, wayBillNumber))
}

func RejectWayBillFromBuyer(username, password string, wayBillID int) string {
	return Inject(fmt.Sprintf(`
            <reject_waybill xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
			</reject_waybill>
        `, username, password, wayBillID))
}

func CloseTransporterWayBill(username, password string, wayBillID int, receptionInfo, receiverInfo, deliveryDate string) string {
	return Inject(fmt.Sprintf(`
            <close_waybill_transporter xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
				<reception_info>%s</reception_info>
				<receiver_info>%s</receiver_info>
				<delivery_date>%s</delivery_date>
			</close_waybill_transporter>
        `, username, password, wayBillID, receptionInfo, receiverInfo, deliveryDate))
}

func SaveInvoice(username, password string, wayBillID, inInvID int) string {
	return Inject(fmt.Sprintf(`
            <save_invoice xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
				<waybill_id>%d</waybill_id>
				<in_inv_id>%d</in_inv_id>
			</save_invoice>
        `, username, password, wayBillID, inInvID))
}

func WithCredentials(method, username, password string) string {
	return Inject(fmt.Sprintf(`
            <%s xmlns="http://tempuri.org/">
				<su>%s</su>
				<sp>%s</sp>
			</%s>
        `, method, username, password, method))
}
