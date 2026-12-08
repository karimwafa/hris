package service

import (
	"bytes"
	"strings"
	"testing"

	"github.com/factory-payroll/backend/internal/repository"
	"github.com/google/uuid"
)

func TestGeneratePayslipPDFAndXLSX(t *testing.T) {
	slip := &repository.PayslipDetailDTO{
		ID:              uuid.New(),
		PayrollPeriodID: uuid.New(),
		PeriodCode:      "2026-12",
		PeriodName:      "Payroll Desember 2026",
		EmployeeID:      uuid.New(),
		EmployeeSnapshot: map[string]any{
			"employee_no": "EMP-001",
			"full_name":   "Budi Operator",
			"department":  "Produksi",
			"position":    "Operator",
			"ptkp_status": "TK/0",
			"bank_name":   "BCA",
		},
		AttendanceSnapshot: map[string]any{
			"present_days":     22,
			"late_minutes":     10,
			"absent_days":      0,
			"overtime_minutes": 120,
		},
		GrossEarnings:     d("5370000"),
		TotalDeductions:   d("250000"),
		BPJSEmployeeTotal: d("150000"),
		BPJSCompanyTotal:  d("350000"),
		PPh21SchemeUsed:   "EMPLOYEE_BORNE",
		PPh21Amount:       d("50000"),
		NetPay:            d("5120000"),
		Items: []repository.GeneratedPayslipItem{
			{ComponentCode: "BASIC_SALARY", ComponentName: "Gaji Pokok", Category: "EARNING", Amount: d("5190000")},
			{ComponentCode: "BPJS_KES_EMP", ComponentName: "BPJS Kesehatan", Category: "DEDUCTION", Amount: d("50000")},
		},
	}

	var pdfBuf bytes.Buffer
	if err := GeneratePayslipPDF(slip, &pdfBuf); err != nil {
		t.Fatalf("generate pdf: %v", err)
	}
	if !strings.HasPrefix(pdfBuf.String(), "%PDF-") {
		t.Fatalf("expected valid PDF header")
	}

	var xlsxBuf bytes.Buffer
	if err := GeneratePayrollXLSX([]repository.PayslipDetailDTO{*slip}, &xlsxBuf); err != nil {
		t.Fatalf("generate xlsx: %v", err)
	}
	if xlsxBuf.Len() < 100 {
		t.Fatalf("expected non-empty xlsx")
	}
}
