package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

type printAuditRequest struct {
	FarmerName string  `json:"farmer_name"`
	CropType   string  `json:"crop_type"`
	WeightKg   float64 `json:"weight_kg"`
	MandiRate  float64 `json:"mandi_rate"`
	PrinterIP  string  `json:"printer_ip"`
}

func printAuditBody(t *testing.T, request printAuditRequest) []byte {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal("cannot encode generated print fixture")
	}
	return body
}

func TestPrintAuditSuccessfulSendKeepsReceiptOutsideLogs(t *testing.T) {
	for _, fixture := range []struct {
		name     string
		request  printAuditRequest
		quantity string
		rate     string
	}{
		{
			name: "hostile multiline payload",
			request: printAuditRequest{
				FarmerName: "private-print-farmer\nforged-print-log" + strings.Repeat("x", 2048),
				CropType:   "private-print-crop\nforged-crop-log", WeightKg: 123.45, MandiRate: 2345.67, PrinterIP: "192.0.2.57",
			},
			quantity: "Quantity:  1.23 Quintals\n", rate: "MSP Rate:  Rs. 2345.67 / Qtl\n",
		},
		{
			name: "IPv6 and valid zero rate",
			request: printAuditRequest{
				FarmerName: "private-print-farmer-two", CropType: "private-print-crop-two", WeightKg: 250, MandiRate: 0, PrinterIP: "2001:db8::57",
			},
			quantity: "Quantity:  2.50 Quintals\n", rate: "MSP Rate:  Rs. 0.00 / Qtl\n",
		},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			standard := captureMediaAudit(t)
			hs := &HTTPServer{}
			var receipt []byte
			calls := 0
			sender := func(ip string, port int, data []byte) error {
				calls++
				if ip != fixture.request.PrinterIP || port != 9100 {
					t.Error("print audit changed selected printer or port")
				}
				receipt = bytes.Clone(data)
				return nil
			}
			response := httptest.NewRecorder()
			hs.handleIOTPrintGatepassWithSender(response, httptest.NewRequest(http.MethodPost, "/api/iot/print-gatepass", bytes.NewReader(printAuditBody(t, fixture.request))), sender)
			if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" || calls != 1 {
				t.Fatal("successful print lost its existing HTTP/provider contract")
			}
			for _, field := range []string{"Farmer:    " + fixture.request.FarmerName + "\n", "Produce:   " + fixture.request.CropType + "\n", fixture.quantity, fixture.rate, "TOTAL VAL: Rs. ", "Payment QR not configured"} {
				if !bytes.Contains(receipt, []byte(field)) {
					t.Error("audit projection removed or changed required receipt content")
				}
			}
			if !bytes.HasPrefix(receipt, []byte{0x1B, 0x40}) || !bytes.HasSuffix(receipt, []byte{0x1D, 0x56, 0x42, 0x00}) {
				t.Error("audit projection changed ESC/POS receipt framing")
			}
			var reply struct {
				Success  bool   `json:"success"`
				Bytes    int    `json:"bytes"`
				Gatepass string `json:"gatepass"`
			}
			var keys map[string]json.RawMessage
			if json.Unmarshal(response.Body.Bytes(), &reply) != nil || json.Unmarshal(response.Body.Bytes(), &keys) != nil || len(keys) != 3 || !reply.Success || reply.Bytes != len(receipt) || !regexp.MustCompile(`^GP-[0-9]{1,5}$`).MatchString(reply.Gatepass) {
				t.Error("successful print changed response fields, byte count or gatepass identifier")
			}
			if len(hs.logs) != 1 || !strings.HasSuffix(hs.logs[0], "[PRINT] Gate pass sent to configured printer.") || strings.ContainsAny(hs.logs[0], "\r\n") || len(hs.logs[0]) > 128 {
				t.Error("print audit must contain exactly one bounded static send outcome")
			}
			for _, log := range []string{strings.Join(hs.logs, "\n"), standard.String()} {
				for _, forbidden := range []string{"private-print-", "forged-print-log", "forged-crop-log", fixture.request.PrinterIP, "123.45", "2345.67", "1.23", "2.50"} {
					if strings.Contains(log, forbidden) {
						t.Error("receipt payload or printer address entered print diagnostics")
					}
				}
			}
		})
	}
}

func TestPrintAuditFailedSendKeepsExistingErrorAndNoSuccessLog(t *testing.T) {
	standard := captureMediaAudit(t)
	hs := &HTTPServer{logs: []string{"existing unrelated audit entry"}}
	request := printAuditRequest{FarmerName: "private-print-farmer", CropType: "private-print-crop", WeightKg: 123.45, MandiRate: 2345.67, PrinterIP: "192.0.2.57"}
	providerErr := errors.New("private-printer-error\nforged-printer-error")
	calls := 0
	response := httptest.NewRecorder()
	hs.handleIOTPrintGatepassWithSender(response, httptest.NewRequest(http.MethodPost, "/api/iot/print-gatepass", bytes.NewReader(printAuditBody(t, request))), func(ip string, port int, receipt []byte) error {
		calls++
		if ip != request.PrinterIP || port != 9100 || !bytes.Contains(receipt, []byte(request.FarmerName)) || !bytes.Contains(receipt, []byte(request.CropType)) {
			t.Error("failed send lost selected printer or receipt payload")
		}
		return providerErr
	})
	if calls != 1 || response.Code != http.StatusBadGateway || response.Body.String() != "Printer connection failed: "+providerErr.Error()+"\n" {
		t.Error("audit projection changed existing sender failure response")
	}
	if len(hs.logs) != 1 || hs.logs[0] != "existing unrelated audit entry" || standard.Len() != 0 {
		t.Error("failed print announced success or logged provider/receipt data")
	}
}

func TestPrintAuditValidationAndMethodErrorsDoNotSendOrLog(t *testing.T) {
	valid := printAuditRequest{FarmerName: "private-print-farmer", CropType: "private-print-crop", WeightKg: 123.45, MandiRate: 2345.67, PrinterIP: "192.0.2.57"}
	for _, scenario := range []string{"method", "malformed", "invalid IP", "hostname", "empty farmer", "empty crop", "zero weight", "negative weight", "negative rate", "overflow number"} {
		t.Run(scenario, func(t *testing.T) {
			standard := captureMediaAudit(t)
			hs := &HTTPServer{}
			request, method, wantStatus := valid, http.MethodPost, http.StatusBadRequest
			switch scenario {
			case "method":
				method, wantStatus = http.MethodGet, http.StatusMethodNotAllowed
			case "invalid IP":
				request.PrinterIP = "not-a-printer-address"
			case "hostname":
				request.PrinterIP = "localhost"
			case "empty farmer":
				request.FarmerName = " \n\t"
			case "empty crop":
				request.CropType = " \n\t"
			case "zero weight":
				request.WeightKg = 0
			case "negative weight":
				request.WeightKg = -1
			case "negative rate":
				request.MandiRate = -1
			}
			body := printAuditBody(t, request)
			if scenario == "malformed" {
				body = []byte("{")
			}
			if scenario == "overflow number" {
				body = []byte(`{"farmer_name":"private-print-farmer","crop_type":"private-print-crop","printer_ip":"192.0.2.57","weight_kg":1e999,"mandi_rate":1}`)
			}
			calls := 0
			response := httptest.NewRecorder()
			hs.handleIOTPrintGatepassWithSender(response, httptest.NewRequest(method, "/api/iot/print-gatepass", bytes.NewReader(body)), func(string, int, []byte) error { calls++; return nil })
			if response.Code != wantStatus || calls != 0 || len(hs.logs) != 0 || standard.Len() != 0 {
				t.Error("invalid print reached sender or success diagnostics")
			}
			if scenario == "method" && response.Header().Get("Allow") != http.MethodPost {
				t.Error("method rejection changed Allow header")
			}
		})
	}
}
