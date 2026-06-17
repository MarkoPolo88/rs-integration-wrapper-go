package service

import (
	"errors"
	"fmt"

	"github.com/MarkoPolo88/rs-integration-wrapper-go/client"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/waybill"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/client/waybill/models"
	"github.com/MarkoPolo88/rs-integration-wrapper-go/exceptions"
)

type WayBillService struct {
	client client.Client
}

func NewWayBillService(c client.Client) *WayBillService {
	return &WayBillService{client: c}
}

func (s *WayBillService) CheckServiceUser(username, password string) *client.Response {
	return s.execute("chek", waybill.CheckServiceUser(username, password))
}

func (s *WayBillService) GetServiceUsers(username, password string) *client.Response {
	return s.execute("get_service_user", waybill.GetServiceUsers(username, password))
}

func (s *WayBillService) GetAkcizCodes(username, password string) *client.Response {
	return s.execute("get_akciz_codes", waybill.WithCredentials("get_akciz_codes", username, password))
}

func (s *WayBillService) GetWayBillUnits(username, password string) *client.Response {
	return s.execute("get_waybill_units", waybill.WithCredentials("get_waybill_units", username, password))
}

func (s *WayBillService) GetWaybillID(username, password string, wayBillID int) *client.Response {
	return s.execute("get_waybill", waybill.GetWayBill(username, password, wayBillID))
}

func (s *WayBillService) SaveWayBill(username, password string, wayBill models.Transferable) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <save_waybill xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
                    <waybill> %s</waybill>
                </save_waybill>`, username, password, wayBill.Transfer()))
	return s.execute("save_waybill", body)
}

func (s *WayBillService) GetErrors(username, password string) *client.Response {
	return s.execute("get_error_codes", waybill.WithCredentials("get_error_codes", username, password))
}

func (s *WayBillService) SaveWayBillTemplate(username, password, vname string, wayBill models.Transferable) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <save_waybill_tamplate xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
				    <v_name>%s</v_name>
                    %s
                </save_waybill_tamplate>`, username, password, vname, wayBill.Transfer()))
	return s.execute("save_waybill_tamplate", body)
}

func (s *WayBillService) GetWayBillTemplates(username, password string) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <get_waybill_tamplates xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
                </get_waybill_tamplates>`, username, password))
	return s.execute("save_waybill_tamplate", body)
}

func (s *WayBillService) GetWayBillTemplate(username, password string, templateID int) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <get_waybill_tamplate xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
				    <id>%d</id>
                </get_waybill_tamplate>`, username, password, templateID))
	return s.execute("get_waybill_tamplates", body)
}

func (s *WayBillService) DeleteWayBillTemplate(username, password string, templateID int) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <delete_waybill_tamplate xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
				    <id>%d</id>
                </delete_waybill_tamplate>`, username, password, templateID))
	return s.execute("delete_waybill_tamplate", body)
}

func (s *WayBillService) SaveBarCode(username, password, barCode, goodsName string, unitID int, unitTxt string, aID int) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <save_bar_code xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
				    <bar_code>%s</bar_code>
				    <goods_name>%s</goods_name>
				    <unit_id>%d</unit_id>
				    <unit_txt>%s</unit_txt>
				    <a_id>%d</a_id>
                </save_bar_code>`, username, password, barCode, goodsName, unitID, unitTxt, aID))
	return s.execute("save_bar_code", body)
}

func (s *WayBillService) DeleteBarCode(username, password, barCode string) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <delete_bar_code xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
				    <bar_code>%s</bar_code>
                </delete_bar_code>`, username, password, barCode))
	return s.execute("delete_bar_code", body)
}

func (s *WayBillService) GetBarCodes(username, password, barCode string) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <get_bar_codes xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
				    <bar_code>%s</bar_code>
                </get_bar_codes>`, username, password, barCode))
	return s.execute("get_bar_codes", body)
}

func (s *WayBillService) SaveCarNumber(username, password, carNumber string) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <save_car_numbers xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
				    <car_number>%s</car_number>
                </save_car_numbers>`, username, password, carNumber))
	return s.execute("save_car_numbers", body)
}

func (s *WayBillService) DeleteCarNumber(username, password, carNumber string) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <delete_car_numbers xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
				    <car_number>%s</car_number>
                </delete_car_numbers>`, username, password, carNumber))
	return s.execute("delete_car_numbers", body)
}

func (s *WayBillService) GetCarNumbers(username, password string) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <get_car_numbers xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
                </get_car_numbers>`, username, password))
	return s.execute("get_car_numbers", body)
}

func (s *WayBillService) GetNameFromTin(username, password, tin string) *client.Response {
	body := waybill.Inject(fmt.Sprintf(`
                <get_name_from_tin xmlns="http://tempuri.org/">
                	<su>%s</su>
				    <sp>%s</sp>
				    <tin>%s</tin>
                </get_name_from_tin>`, username, password, tin))
	return s.execute("get_name_from_tin", body)
}

func (s *WayBillService) SendWayBill(username, password string, wayBillID int) *client.Response {
	return s.execute("send_waybill", waybill.SendWaybill(username, password, wayBillID))
}

func (s *WayBillService) ConfirmWaybill(username, password string, wayBillID int) *client.Response {
	return s.execute("confirm_waybill", waybill.ConfirmWaybill(username, password, wayBillID))
}

func (s *WayBillService) ConfirmByDateWayBill(username, password string, wayBillID int, beginDate string) *client.Response {
	return s.execute("send_waybill_vd", waybill.ConfirmWaybillByDate(username, password, wayBillID, beginDate))
}

func (s *WayBillService) CloseWayBill(username, password string, wayBillID int) *client.Response {
	return s.execute("close_waybill", waybill.CloseWayBill(username, password, wayBillID))
}

func (s *WayBillService) CloseByDateWayBill(username, password string, wayBillID int, beginDate string) *client.Response {
	return s.execute("close_waybill_vd", waybill.CloseWaybillByDate(username, password, wayBillID, beginDate))
}

func (s *WayBillService) DeleteWayBill(username, password string, wayBillID int) *client.Response {
	return s.execute("del_waybill", waybill.DeleteWayBill(username, password, wayBillID))
}

func (s *WayBillService) RefuseWayBill(username, password string, wayBillID int) *client.Response {
	return s.execute("ref_waybill", waybill.RefuseWayBill(username, password, wayBillID))
}

func (s *WayBillService) SaveWayBillTransporter(
	username, password string,
	wayBillID int,
	carNumber, driverTin string,
	checkDriverTin int,
	driverName string,
	transID int,
	transTxt, receptionInfo, receiverInfo string,
) *client.Response {
	return s.execute("save_waybill_transporter", waybill.SaveWayBillTransporter(
		username, password, wayBillID, carNumber, driverTin, checkDriverTin,
		driverName, transID, transTxt, receptionInfo, receiverInfo,
	))
}

func (s *WayBillService) SendWayBillTransporter(username, password string, wayBillID int, beginDate, wayBillNumber string) *client.Response {
	return s.execute("send_waybill_transporter", waybill.SendWayBillTransporter(username, password, wayBillID, beginDate, wayBillNumber))
}

func (s *WayBillService) RejectWayBillFromBuyer(username, password string, wayBillID int) *client.Response {
	return s.execute("reject_waybill", waybill.RejectWayBillFromBuyer(username, password, wayBillID))
}

func (s *WayBillService) CloseTransporterWayBill(username, password string, wayBillID int, receptionInfo, receiverInfo, deliveryDate string) *client.Response {
	return s.execute("close_waybill_transporter", waybill.CloseTransporterWayBill(username, password, wayBillID, receptionInfo, receiverInfo, deliveryDate))
}

func (s *WayBillService) ListSubscribedSellerWaybills(builder client.QueryBuilder) *client.Response {
	query := waybill.Inject(fmt.Sprintf("<get_waybills  xmlns='http://tempuri.org/'>%s\n</get_waybills>", builder.GetQuery()))
	return s.execute("get_waybills", query)
}

func (s *WayBillService) ListSubscribedSellerWaybillsEx(builder client.QueryBuilder) *client.Response {
	query := waybill.Inject(fmt.Sprintf("<get_waybills_ex  xmlns='http://tempuri.org/'>%s\n</get_waybills_ex>", builder.GetQuery()))
	return s.execute("get_waybills", query)
}

func (s *WayBillService) ListReceivedBuyerWaybills(builder client.QueryBuilder) *client.Response {
	query := waybill.Inject(fmt.Sprintf("<get_buyer_waybills  xmlns='http://tempuri.org/'>%s\n</get_buyer_waybills>", builder.GetQuery()))
	return s.execute("get_buyer_waybills", query)
}

func (s *WayBillService) ListReceivedBuyerWaybillsEx(builder client.QueryBuilder) *client.Response {
	query := waybill.Inject(fmt.Sprintf("<get_buyer_waybills_ex  xmlns='http://tempuri.org/'>%s\n</get_buyer_waybills_ex>", builder.GetQuery()))
	return s.execute("get_buyer_waybills_ex", query)
}

func (s *WayBillService) SaveInvoice(username, password string, wayBillID, inInvID int) *client.Response {
	return s.execute("save_invoice", waybill.SaveInvoice(username, password, wayBillID, inInvID))
}

func (s *WayBillService) GetTransportTypes(username, password string) *client.Response {
	return s.execute("get_trans_types", waybill.WithCredentials("get_trans_types", username, password))
}

func (s *WayBillService) GetWoodTypes(username, password string) *client.Response {
	return s.execute("get_wood_types", waybill.WithCredentials("get_wood_types", username, password))
}

func (s *WayBillService) GetWayBillTypes(username, password string) *client.Response {
	return s.execute("get_waybill_types", waybill.WithCredentials("get_waybill_types", username, password))
}

func (s *WayBillService) UpdateServiceUser(username, password, ip, name, serviceUser, servicePsw string) *client.Response {
	return s.execute("update_service_user", waybill.UpdateServiceUser(username, password, ip, name, serviceUser, servicePsw))
}

func (s *WayBillService) execute(endpoint, payload string) *client.Response {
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
