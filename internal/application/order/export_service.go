package order

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"

	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
)

type ExportService struct{}

func NewExportService() *ExportService {
	return &ExportService{}
}

// ExportToExcel exports orders to Excel format
func (s *ExportService) ExportToExcel(orders []OrderResponse) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Orders"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to create sheet: %w", err)
	}

	// Set headers with styling
	headers := []string{"Order ID", "Order Code", "Customer Name", "Total Items", "Created At"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, header)

		// Bold header
		style, _ := f.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true},
		})
		f.SetCellStyle(sheetName, cell, cell, style)
	}

	// Add data
	for i, order := range orders {
		row := i + 2
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), order.OrderID)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), order.OrderCode)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), order.CustomerName)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), order.TotalItems)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), order.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	// Auto-fit columns
	f.SetColWidth(sheetName, "A", "A", 10)
	f.SetColWidth(sheetName, "B", "B", 15)
	f.SetColWidth(sheetName, "C", "C", 25)
	f.SetColWidth(sheetName, "D", "D", 12)
	f.SetColWidth(sheetName, "E", "E", 20)

	// Set active sheet
	f.SetActiveSheet(index)

	// Write to buffer
	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, fmt.Errorf("failed to write excel: %w", err)
	}

	return buf, nil
}

// ExportToCSV exports orders to CSV format
func (s *ExportService) ExportToCSV(orders []OrderResponse) (*bytes.Buffer, error) {
	buf := new(bytes.Buffer)
	writer := csv.NewWriter(buf)

	// Write headers
	headers := []string{"Order ID", "Order Code", "Customer Name", "Total Items", "Created At"}
	if err := writer.Write(headers); err != nil {
		return nil, fmt.Errorf("failed to write CSV header: %w", err)
	}

	// Write data
	for _, order := range orders {
		record := []string{
			strconv.Itoa(order.OrderID),
			order.OrderCode,
			order.CustomerName,
			strconv.Itoa(order.TotalItems),
			order.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		if err := writer.Write(record); err != nil {
			return nil, fmt.Errorf("failed to write CSV record: %w", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("CSV writer error: %w", err)
	}

	return buf, nil
}

// ExportToPDF exports orders to PDF format
func (s *ExportService) ExportToPDF(orders []OrderResponse) (*bytes.Buffer, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Title
	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(190, 10, "Orders Report", "0", 1, "C", false, 0, "")
	pdf.Ln(5)

	// Table header
	pdf.SetFont("Arial", "B", 10)
	pdf.SetFillColor(200, 200, 200)

	// Column widths
	colWidths := []float64{20, 40, 60, 30, 40}
	headers := []string{"Order ID", "Order Code", "Customer", "Items", "Created At"}

	for i, header := range headers {
		pdf.CellFormat(colWidths[i], 7, header, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Table data
	pdf.SetFont("Arial", "", 9)
	for _, order := range orders {
		pdf.CellFormat(colWidths[0], 6, strconv.Itoa(order.OrderID), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colWidths[1], 6, order.OrderCode, "1", 0, "L", false, 0, "")

		// Truncate long customer name
		customerName := order.CustomerName
		if len(customerName) > 25 {
			customerName = customerName[:22] + "..."
		}
		pdf.CellFormat(colWidths[2], 6, customerName, "1", 0, "L", false, 0, "")

		pdf.CellFormat(colWidths[3], 6, strconv.Itoa(order.TotalItems), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colWidths[4], 6, order.CreatedAt.Format("2006-01-02 15:04"), "1", 0, "C", false, 0, "")
		pdf.Ln(-1)
	}

	// Footer
	pdf.Ln(5)
	pdf.SetFont("Arial", "I", 8)
	pdf.CellFormat(190, 5, fmt.Sprintf("Total Orders: %d", len(orders)), "0", 1, "R", false, 0, "")

	// Write to buffer
	buf := new(bytes.Buffer)
	if err := pdf.Output(buf); err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	return buf, nil
}
