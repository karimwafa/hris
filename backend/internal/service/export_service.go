package service

import (
	"fmt"
	"io"

	"github.com/factory-payroll/backend/internal/repository"
	"github.com/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"
)

// GeneratePayslipPDF renders a clean A4 Indonesian payslip PDF to w.
func GeneratePayslipPDF(slip *repository.PayslipDetailDTO, w io.Writer) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(190, 8, "SLIP GAJI KARYAWAN", "", 1, "C", false, 0, "")
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(190, 6, fmt.Sprintf("Periode: %s (%s)", slip.PeriodName, slip.PeriodCode), "", 1, "C", false, 0, "")
	pdf.Ln(4)

	str := func(m map[string]any, key string) string {
		if v, ok := m[key]; ok && v != nil {
			return fmt.Sprintf("%v", v)
		}
		return "-"
	}

	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(35, 6, "NIK / Nama")
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(155, 6, fmt.Sprintf(": %s - %s", str(slip.EmployeeSnapshot, "employee_no"), str(slip.EmployeeSnapshot, "full_name")), "", 1, "L", false, 0, "")

	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(35, 6, "Bagian / Jabatan")
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(155, 6, fmt.Sprintf(": %s / %s", str(slip.EmployeeSnapshot, "department"), str(slip.EmployeeSnapshot, "position")), "", 1, "L", false, 0, "")

	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(35, 6, "Kehadiran")
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(155, 6, fmt.Sprintf(": Hadir %s hari | Telat %s mnt | Alfa %s hari | Lembur %s mnt",
		str(slip.AttendanceSnapshot, "present_days"),
		str(slip.AttendanceSnapshot, "late_minutes"),
		str(slip.AttendanceSnapshot, "absent_days"),
		str(slip.AttendanceSnapshot, "overtime_minutes"),
	), "", 1, "L", false, 0, "")
	pdf.Ln(4)

	writeSection := func(title, cat string) {
		pdf.SetFont("Arial", "B", 10)
		pdf.SetFillColor(235, 240, 245)
		pdf.CellFormat(130, 7, title, "1", 0, "L", true, 0, "")
		pdf.CellFormat(60, 7, "Nominal (Rp)", "1", 1, "R", true, 0, "")
		pdf.SetFont("Arial", "", 10)
		for _, it := range slip.Items {
			if it.Category != cat {
				continue
			}
			pdf.CellFormat(130, 6, it.ComponentName, "1", 0, "L", false, 0, "")
			pdf.CellFormat(60, 6, it.Amount.StringFixed(0), "1", 1, "R", false, 0, "")
		}
	}

	writeSection("PENGHASILAN", "EARNING")
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(130, 7, "Total Penghasilan Bruto", "1", 0, "L", false, 0, "")
	pdf.CellFormat(60, 7, slip.GrossEarnings.StringFixed(0), "1", 1, "R", false, 0, "")
	pdf.Ln(3)

	writeSection("POTONGAN", "DEDUCTION")
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(130, 7, "Total Potongan", "1", 0, "L", false, 0, "")
	pdf.CellFormat(60, 7, slip.TotalDeductions.StringFixed(0), "1", 1, "R", false, 0, "")
	pdf.Ln(4)

	pdf.SetFont("Arial", "B", 12)
	pdf.SetFillColor(220, 240, 225)
	pdf.CellFormat(130, 9, "TAKE HOME PAY (GAJI BERSIH)", "1", 0, "L", true, 0, "")
	pdf.CellFormat(60, 9, "Rp "+slip.NetPay.StringFixed(0), "1", 1, "R", true, 0, "")
	pdf.Ln(3)

	pdf.SetFont("Arial", "I", 8)
	pdf.CellFormat(190, 5, fmt.Sprintf("Skema PPh 21: %s | Kontribusi BPJS Perusahaan: Rp %s (tidak memotong gaji bersih)",
		slip.PPh21SchemeUsed, slip.BPJSCompanyTotal.StringFixed(0)), "", 1, "L", false, 0, "")

	return pdf.Output(w)
}

// GeneratePayrollXLSX builds an Excel summary workbook for a payroll period.
func GeneratePayrollXLSX(slips []repository.PayslipDetailDTO, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	const sheet = "Rekap Payroll"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{
		"NIK", "Nama", "Departemen", "Jabatan", "PTKP",
		"Bruto", "Potongan", "BPJS Karyawan", "BPJS Perusahaan",
		"Skema PPh21", "Tunjangan PPh21", "PPh21", "Gaji Bersih", "Bank", "No Rekening",
	}
	for col, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}

	str := func(m map[string]any, key string) string {
		if v, ok := m[key]; ok && v != nil {
			return fmt.Sprintf("%v", v)
		}
		return ""
	}

	for idx, s := range slips {
		r := idx + 2
		vals := []any{
			str(s.EmployeeSnapshot, "employee_no"),
			str(s.EmployeeSnapshot, "full_name"),
			str(s.EmployeeSnapshot, "department"),
			str(s.EmployeeSnapshot, "position"),
			str(s.EmployeeSnapshot, "ptkp_status"),
			s.GrossEarnings.InexactFloat64(),
			s.TotalDeductions.InexactFloat64(),
			s.BPJSEmployeeTotal.InexactFloat64(),
			s.BPJSCompanyTotal.InexactFloat64(),
			s.PPh21SchemeUsed,
			s.PPh21AllowanceAmount.InexactFloat64(),
			s.PPh21Amount.InexactFloat64(),
			s.NetPay.InexactFloat64(),
			str(s.EmployeeSnapshot, "bank_name"),
			str(s.EmployeeSnapshot, "bank_account_number"),
		}
		for col, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(col+1, r)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}

	return f.Write(w)
}
