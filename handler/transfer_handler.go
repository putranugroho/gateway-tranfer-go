package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"gateway-transfer-go/database"
	"gateway-transfer-go/service"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func methodGuardPOST(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]any{
			"code":    "405",
			"status":  "error",
			"message": "Method not allowed",
			"data":    nil,
		})
		return false
	}
	return true
}

func badRequest(w http.ResponseWriter, data any) {
	w.WriteHeader(http.StatusBadRequest)
	writeJSON(w, map[string]any{
		"code":    "001",
		"status":  "Bad Request",
		"message": "Bad Request",
		"data":    data,
	})
}

func serverError(w http.ResponseWriter, err error) {
	writeJSON(w, map[string]any{
		"code":    "E99",
		"status":  "error",
		"message": err.Error(),
		"data":    nil,
	})
}

func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

func isBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}

func validationItem(field, msg string) map[string]any {
	return map[string]any{
		"field":   field,
		"message": msg,
	}
}

func apiKeyFromHeader(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get("api-key"))
}

func validateInquiry(req service.InquiryRequest) []map[string]any {
	var errs []map[string]any

	if isBlank(req.NoRek) {
		errs = append(errs, validationItem("no_rek", "no_rek is required"))
	}
	if isBlank(req.BprID) {
		errs = append(errs, validationItem("bpr_id", "bpr_id is required"))
	}
	if isBlank(req.TglTrans) {
		errs = append(errs, validationItem("tgl_trans", "tgl_trans is required"))
	}
	if isBlank(req.RRN) {
		errs = append(errs, validationItem("rrn", "rrn is required"))
	}

	return errs
}

func validateTransfer(req service.TransferRequest) []map[string]any {
	var errs []map[string]any

	if isBlank(req.NoHP) {
		errs = append(errs, validationItem("no_hp", "no_hp is required"))
	}
	if isBlank(req.BprID) {
		errs = append(errs, validationItem("bpr_id", "bpr_id is required"))
	}
	if isBlank(req.NoRek) {
		errs = append(errs, validationItem("no_rek", "no_rek is required"))
	}
	if isBlank(req.NamaRek) {
		errs = append(errs, validationItem("nama_rek", "nama_rek is required"))
	}
	if isBlank(req.BankTujuan) {
		errs = append(errs, validationItem("bank_tujuan", "bank_tujuan is required"))
	}
	if isBlank(req.NamaBankTujuan) {
		errs = append(errs, validationItem("nama_bank_tujuan", "nama_bank_tujuan is required"))
	}
	if isBlank(req.RekTujuan) {
		errs = append(errs, validationItem("rek_tujuan", "rek_tujuan is required"))
	}
	if isBlank(req.NamaTujuan) {
		errs = append(errs, validationItem("nama_tujuan", "nama_tujuan is required"))
	}
	if req.Amount == 0 {
		errs = append(errs, validationItem("amount", "amount is required"))
	}
	if req.ByLayanan < 0 {
		errs = append(errs, validationItem("by_layanan", "by_layanan is invalid"))
	}
	if req.FeeBPR < 0 {
		errs = append(errs, validationItem("fee_bpr", "fee_bpr is invalid"))
	}
	if isBlank(req.TrxCode) {
		errs = append(errs, validationItem("trx_code", "trx_code is required"))
	}
	if isBlank(req.TrxType) {
		errs = append(errs, validationItem("trx_type", "trx_type is required"))
	}
	if isBlank(req.Keterangan) {
		errs = append(errs, validationItem("keterangan", "keterangan is required"))
	}
	if isBlank(req.TglTrans) {
		errs = append(errs, validationItem("tgl_trans", "tgl_trans is required"))
	}
	if isBlank(req.TglTransmis) {
		errs = append(errs, validationItem("tgl_transmis", "tgl_transmis is required"))
	}
	if isBlank(req.RRN) {
		errs = append(errs, validationItem("rrn", "rrn is required"))
	}

	return errs
}

func validateCheckStatus(req service.CheckStatusRequest) []map[string]any {
	var errs []map[string]any

	if isBlank(req.NoHP) {
		errs = append(errs, validationItem("no_hp", "no_hp is required"))
	}
	if isBlank(req.BprID) {
		errs = append(errs, validationItem("bpr_id", "bpr_id is required"))
	}
	if isBlank(req.NoRek) {
		errs = append(errs, validationItem("no_rek", "no_rek is required"))
	}
	if isBlank(req.TrxCode) {
		errs = append(errs, validationItem("trx_code", "trx_code is required"))
	}
	if isBlank(req.TrxType) {
		errs = append(errs, validationItem("trx_type", "trx_type is required"))
	}
	if isBlank(req.TglTrans) {
		errs = append(errs, validationItem("tgl_trans", "tgl_trans is required"))
	}
	if isBlank(req.RRN) {
		errs = append(errs, validationItem("rrn", "rrn is required"))
	}

	return errs
}

func validateReversal(req service.ReversalRequest) []map[string]any {
	var errs []map[string]any

	if isBlank(req.NoHP) {
		errs = append(errs, validationItem("no_hp", "no_hp is required"))
	}
	if isBlank(req.BprID) {
		errs = append(errs, validationItem("bpr_id", "bpr_id is required"))
	}
	if isBlank(req.NoRek) {
		errs = append(errs, validationItem("no_rek", "no_rek is required"))
	}
	if isBlank(req.BankTujuan) {
		errs = append(errs, validationItem("bank_tujuan", "bank_tujuan is required"))
	}
	if isBlank(req.RekTujuan) {
		errs = append(errs, validationItem("rek_tujuan", "rek_tujuan is required"))
	}
	if req.Amount == 0 {
		errs = append(errs, validationItem("amount", "amount is required"))
	}
	if req.ByLayanan < 0 {
		errs = append(errs, validationItem("by_layanan", "by_layanan is invalid"))
	}
	if isBlank(req.TrxCode) {
		errs = append(errs, validationItem("trx_code", "trx_code is required"))
	}
	if isBlank(req.TrxType) {
		errs = append(errs, validationItem("trx_type", "trx_type is required"))
	}
	if isBlank(req.TglTrans) {
		errs = append(errs, validationItem("tgl_trans", "tgl_trans is required"))
	}
	if isBlank(req.RRN) {
		errs = append(errs, validationItem("rrn", "rrn is required"))
	}

	return errs
}

func InquiryAccountHandler(w http.ResponseWriter, r *http.Request) {
	if !methodGuardPOST(w, r) {
		return
	}

	var req service.InquiryRequest
	if err := decodeJSON(r, &req); err != nil {
		badRequest(w, "Invalid request body")
		return
	}

	req.APIKey = apiKeyFromHeader(r)

	if errs := validateInquiry(req); len(errs) > 0 {
		badRequest(w, errs)
		return
	}

	res, err := service.InquiryAccount(database.DB, req)
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, res)
}

func TransferHandler(w http.ResponseWriter, r *http.Request) {
	if !methodGuardPOST(w, r) {
		return
	}

	var req service.TransferRequest
	if err := decodeJSON(r, &req); err != nil {
		badRequest(w, "Invalid request body")
		return
	}

	req.APIKey = apiKeyFromHeader(r)

	if errs := validateTransfer(req); len(errs) > 0 {
		badRequest(w, errs)
		return
	}

	res, err := service.Transfer(database.DB, req)
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, res)
}

func CheckStatusHandler(w http.ResponseWriter, r *http.Request) {
	if !methodGuardPOST(w, r) {
		return
	}

	var req service.CheckStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		badRequest(w, "Invalid request body")
		return
	}

	req.APIKey = apiKeyFromHeader(r)

	if errs := validateCheckStatus(req); len(errs) > 0 {
		badRequest(w, errs)
		return
	}

	res, err := service.CheckStatus(database.DB, req)
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, res)
}

func ReversalHandler(w http.ResponseWriter, r *http.Request) {
	if !methodGuardPOST(w, r) {
		return
	}

	var req service.ReversalRequest
	if err := decodeJSON(r, &req); err != nil {
		badRequest(w, "Invalid request body")
		return
	}

	req.APIKey = apiKeyFromHeader(r)

	if errs := validateReversal(req); len(errs) > 0 {
		badRequest(w, errs)
		return
	}

	res, err := service.Reversal(database.DB, req)
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, res)
}
