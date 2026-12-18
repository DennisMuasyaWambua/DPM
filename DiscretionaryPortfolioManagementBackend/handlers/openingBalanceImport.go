package handlers

import (
	"encoding/csv"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
)

const openingBalanceSheetName = "Opening Balances"
const openingBalanceExampleDepositNumber = "EXAMPLE-DELETE-THIS-ROW"

var openingBalanceTemplateHeaders = []string{
	"Bank Code",
	"Deposit Number",
	"Bank Reference",
	"Currency",
	"Principal Amount",
	"Profit Rate (%)",
	"Profit Basis (ACT_365/ACT_360/30_360)",
	"Profit Method (SIMPLE/COMPOUND/CONTRACTUAL)",
	"Placement Date (DD-MM-YYYY)",
	"Maturity Date (DD-MM-YYYY)",
	"Auto Renewal (TRUE/FALSE)",
	"Maturity Instruction",
	"Client Share (%)",
	"SIBK Share (%)",
	"Notes",
}

// DownloadOpeningBalanceTemplateHandler returns a fillable .xlsx template for
// bulk-uploading a portfolio's historical fixed deposit opening balances.
// DownloadOpeningBalanceTemplateHandler returns a fillable .xlsx template.
// @Summary      Download opening balances template
// @Description  Returns a fillable .xlsx template for bulk-uploading a portfolio's historical fixed deposits
// @Tags         opening-balances
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Security     ApiKeyAuth
// @Success      200  {file}  file
// @Router       /api/openingbalances/template [get]
func DownloadOpeningBalanceTemplateHandler(c *gin.Context) {
	f := excelize.NewFile()
	defer f.Close()

	f.SetSheetName("Sheet1", openingBalanceSheetName)

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"2F5597"}, Pattern: 1},
	})
	exampleStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Italic: true, Color: "808080"},
	})

	for col, header := range openingBalanceTemplateHeaders {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		f.SetCellValue(openingBalanceSheetName, cell, header)
	}
	f.SetCellStyle(openingBalanceSheetName, "A1", fmt.Sprintf("%s1", columnLetter(len(openingBalanceTemplateHeaders))), headerStyle)

	example := []any{
		"KCB001", openingBalanceExampleDepositNumber, "BANKREF001", "USD", 500000, 4.25,
		"ACT_365", "SIMPLE", "01-06-2026", "01-12-2026", "FALSE", "PAY_TO_CASH",
		100, 0,
		"Delete this row before uploading",
	}
	for col, val := range example {
		cell, _ := excelize.CoordinatesToCellName(col+1, 2)
		f.SetCellValue(openingBalanceSheetName, cell, val)
	}
	f.SetCellStyle(openingBalanceSheetName, "A2", fmt.Sprintf("%s2", columnLetter(len(openingBalanceTemplateHeaders))), exampleStyle)

	for col := range openingBalanceTemplateHeaders {
		letter := columnLetter(col + 1)
		f.SetColWidth(openingBalanceSheetName, letter, letter, 22)
	}

	f.NewSheet("Instructions")
	instructions := [][]string{
		{"Column", "Notes"},
		{"Bank Code", "Must match an existing bank's code (see GET /api/getbanks). Case-sensitive."},
		{"Deposit Number", "Must be unique across all fixed deposits. Required."},
		{"Bank Reference", "Optional, free text."},
		{"Currency", "3-letter code, e.g. USD, KES. Defaults to USD if left blank."},
		{"Principal Amount", "Numeric, no currency symbol. Required."},
		{"Profit Rate (%)", "Annual rate as a percentage, e.g. 4.25 for 4.25%. Required."},
		{"Profit Basis", "ACT_365, ACT_360, or 30_360. Defaults to ACT_365 if left blank."},
		{"Profit Method", "SIMPLE, COMPOUND, or CONTRACTUAL. Defaults to SIMPLE if left blank."},
		{"Placement Date", "Format DD-MM-YYYY. The date this deposit was originally placed. Required."},
		{"Maturity Date", "Format DD-MM-YYYY. Must be after Placement Date. Required."},
		{"Auto Renewal", "TRUE or FALSE. Defaults to FALSE if left blank."},
		{"Maturity Instruction", "PAY_TO_CASH, RENEW_PRINCIPAL, or RENEW_PRINCIPAL_AND_PROFIT. Defaults to PAY_TO_CASH."},
		{"Client Share (%)", "Client's share of profit, e.g. 90 for 90%. Must sum with SIBK Share to 100. Defaults to the portfolio's configured split if both are left blank."},
		{"SIBK Share (%)", "SIBK's share of profit, e.g. 10 for 10%. Must sum with Client Share to 100. Defaults to the portfolio's configured split if both are left blank."},
		{"Notes", "Not imported; for your own reference only."},
		{"", ""},
		{"Important", "Delete the example row (row 2) on the 'Opening Balances' sheet before uploading, or it will be skipped automatically."},
		{"Important", "Accrual is automatically backfilled from the Placement Date up to today (or Maturity Date, whichever is earlier) after each row is imported."},
	}
	for rowIdx, row := range instructions {
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+1)
			f.SetCellValue("Instructions", cell, val)
		}
	}
	f.SetColWidth("Instructions", "A", "A", 18)
	f.SetColWidth("Instructions", "B", "B", 70)
	f.SetCellStyle("Instructions", "A1", "B1", headerStyle)

	f.SetActiveSheet(0)

	buf, err := f.WriteToBuffer()
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to generate template: " + err.Error()})
		return
	}

	c.Header("Content-Disposition", `attachment; filename="opening_balances_template.xlsx"`)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

func columnLetter(colNum int) string {
	letter, _ := excelize.ColumnNumberToName(colNum)
	return letter
}

// readRowsFromUpload reads an uploaded file into rows, supporting either
// .xlsx (read from xlsxSheetName) or a plain .csv file using the same
// column order, header row included.
func readRowsFromUpload(fileHeader *multipart.FileHeader, xlsxSheetName string) ([][]string, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer file.Close()

	switch strings.ToLower(filepath.Ext(fileHeader.Filename)) {
	case ".csv":
		reader := csv.NewReader(file)
		reader.FieldsPerRecord = -1
		rows, err := reader.ReadAll()
		if err != nil {
			return nil, fmt.Errorf("failed to parse csv file: %w", err)
		}
		return rows, nil
	case ".xlsx":
		f, err := excelize.OpenReader(file)
		if err != nil {
			return nil, fmt.Errorf("failed to parse xlsx file: %w", err)
		}
		defer f.Close()

		rows, err := f.GetRows(xlsxSheetName)
		if err != nil {
			return nil, fmt.Errorf("sheet '%s' not found in uploaded file", xlsxSheetName)
		}
		return rows, nil
	default:
		return nil, fmt.Errorf("unsupported file type '%s': upload a .xlsx or .csv file", filepath.Ext(fileHeader.Filename))
	}
}

// readOpeningBalanceRows reads the uploaded fixed-deposit opening-balances
// file into rows (see DownloadOpeningBalanceTemplateHandler's layout).
func readOpeningBalanceRows(fileHeader *multipart.FileHeader) ([][]string, error) {
	return readRowsFromUpload(fileHeader, openingBalanceSheetName)
}

// UploadOpeningBalancesHandler bulk-creates historical fixed deposit
// placements for a portfolio from an uploaded .xlsx or .csv file (see
// DownloadOpeningBalanceTemplateHandler for the expected layout), then
// backfills accrual for each one from its placement date up to today.
// @Summary      Upload opening balances
// @Description  Bulk-creates historical fixed deposit placements for a portfolio from an uploaded .xlsx file, then backfills accrual for each
// @Tags         opening-balances
// @Accept       multipart/form-data
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Portfolio ID"
// @Param        file  formData  file    true  "Opening balances .xlsx file"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/portfolios/{id}/openingbalances [post]
func UploadOpeningBalancesHandler(c *gin.Context) {
	portfolioID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid portfolio id"})
		return
	}

	var portfolio models.Portfolio
	initializers.DB.First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Portfolio not found"})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": "Missing file upload (expected form field 'file')"})
		return
	}

	rows, err := readOpeningBalanceRows(fileHeader)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	importBatch := models.OpeningBalanceImport{
		PortfolioID: portfolioID,
		FileName:    fileHeader.Filename,
	}
	if err := initializers.DB.Create(&importBatch).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create import batch: " + err.Error()})
		return
	}

	var createdDeposits []models.FixedDeposit
	var errorMessages []string
	rowCount := 0
	successCount := 0
	failureCount := 0

	for i, row := range rows {
		rowNum := i + 1
		if rowNum == 1 {
			continue // header
		}
		if isBlankRow(row) {
			continue
		}

		depositNumber := cellAt(row, 1)
		if strings.EqualFold(depositNumber, openingBalanceExampleDepositNumber) {
			continue // template's example row
		}

		rowCount++

		fixedDeposit, err := parseOpeningBalanceRow(row, portfolioID, portfolio)
		if err != nil {
			failureCount++
			errorMessages = append(errorMessages, fmt.Sprintf("row %d: %s", rowNum, err.Error()))
			continue
		}

		fixedDeposit.IsOpeningBalance = true
		fixedDeposit.OpeningBalanceImportID = &importBatch.ID

		if err := initializers.DB.Create(fixedDeposit).Error; err != nil {
			failureCount++
			errorMessages = append(errorMessages, fmt.Sprintf("row %d: failed to create deposit: %s", rowNum, err.Error()))
			continue
		}

		successCount++
		createdDeposits = append(createdDeposits, *fixedDeposit)

		if _, err := AccrueFixedDepositSchedule(*fixedDeposit, time.Now()); err != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("row %d: deposit %s created but accrual catch-up failed: %s", rowNum, fixedDeposit.DepositNumber, err.Error()))
		}
	}

	importBatch.RowCount = rowCount
	importBatch.SuccessCount = successCount
	importBatch.FailureCount = failureCount
	importBatch.Errors = strings.Join(errorMessages, "\n")
	initializers.DB.Save(&importBatch)

	c.JSON(201, gin.H{
		"message":          "Opening balances import complete",
		"import":           importBatch,
		"created_deposits": createdDeposits,
		"errors":           errorMessages,
	})
}

// PreviewOpeningBalancesHandler parses an uploaded opening-balances file and
// returns what each row would create — without writing anything to the
// database — using the exact same parsing/validation as
// UploadOpeningBalancesHandler, so the preview is a true dry run.
// @Summary      Preview opening balances upload
// @Description  Parses an uploaded opening-balances file and returns what each row would create, without persisting anything
// @Tags         opening-balances
// @Accept       multipart/form-data
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Portfolio ID"
// @Param        file  formData  file    true  "Opening balances .xlsx or .csv file"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Router       /api/portfolios/{id}/openingbalances/preview [post]
func PreviewOpeningBalancesHandler(c *gin.Context) {
	portfolioID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid portfolio id"})
		return
	}

	var portfolio models.Portfolio
	initializers.DB.First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Portfolio not found"})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": "Missing file upload (expected form field 'file')"})
		return
	}

	rows, err := readOpeningBalanceRows(fileHeader)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	type previewRow struct {
		RowNumber              int             `json:"row_number"`
		Cells                  []string        `json:"cells"`
		Valid                  bool            `json:"valid"`
		Error                  string          `json:"error,omitempty"`
		DepositNumber          string          `json:"deposit_number,omitempty"`
		ExpectedProfit         decimal.Decimal `json:"expected_profit,omitempty"`
		ExpectedMaturityAmount decimal.Decimal `json:"expected_maturity_amount,omitempty"`
	}

	var preview []previewRow
	validCount, invalidCount, skippedCount := 0, 0, 0

	for i, row := range rows {
		rowNum := i + 1
		if rowNum == 1 {
			continue // header
		}
		if isBlankRow(row) {
			continue
		}
		depositNumber := cellAt(row, 1)
		if strings.EqualFold(depositNumber, openingBalanceExampleDepositNumber) {
			skippedCount++
			continue
		}

		fixedDeposit, err := parseOpeningBalanceRow(row, portfolioID, portfolio)
		if err != nil {
			invalidCount++
			preview = append(preview, previewRow{RowNumber: rowNum, Cells: row, Valid: false, Error: err.Error()})
			continue
		}

		validCount++
		preview = append(preview, previewRow{
			RowNumber:              rowNum,
			Cells:                  row,
			Valid:                  true,
			DepositNumber:          fixedDeposit.DepositNumber,
			ExpectedProfit:         fixedDeposit.ExpectedProfit,
			ExpectedMaturityAmount: fixedDeposit.ExpectedMaturityAmount,
		})
	}

	c.JSON(200, gin.H{
		"headers":       openingBalanceTemplateHeaders,
		"rows":          preview,
		"row_count":     len(preview),
		"valid_count":   validCount,
		"invalid_count": invalidCount,
		"skipped_count": skippedCount,
	})
}

func isBlankRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func cellAt(row []string, index int) string {
	if index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}

func parseOpeningBalanceRow(row []string, portfolioID uuid.UUID, portfolio models.Portfolio) (*models.FixedDeposit, error) {
	bankCode := cellAt(row, 0)
	depositNumber := cellAt(row, 1)
	bankReference := cellAt(row, 2)
	currency := cellAt(row, 3)
	principalStr := cellAt(row, 4)
	profitRateStr := cellAt(row, 5)
	profitBasis := cellAt(row, 6)
	profitMethod := cellAt(row, 7)
	placementDateStr := cellAt(row, 8)
	maturityDateStr := cellAt(row, 9)
	autoRenewalStr := cellAt(row, 10)
	maturityInstruction := cellAt(row, 11)
	clientShareStr := cellAt(row, 12)
	sibkShareStr := cellAt(row, 13)

	if bankCode == "" {
		return nil, fmt.Errorf("bank code is required")
	}
	if depositNumber == "" {
		return nil, fmt.Errorf("deposit number is required")
	}

	var bank models.Bank
	initializers.DB.First(&bank, "LOWER(bank_code) = LOWER(?)", bankCode)
	if bank.ID == uuid.Nil {
		return nil, fmt.Errorf("bank code '%s' not found", bankCode)
	}

	if principalStr == "" {
		return nil, fmt.Errorf("principal amount is required")
	}
	principalAmount, err := decimal.NewFromString(principalStr)
	if err != nil {
		return nil, fmt.Errorf("invalid principal amount '%s'", principalStr)
	}

	if profitRateStr == "" {
		return nil, fmt.Errorf("profit rate is required")
	}
	profitRatePercent, err := decimal.NewFromString(profitRateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid profit rate '%s'", profitRateStr)
	}
	profitRate := profitRatePercent.Div(decimal.NewFromInt(100))

	if placementDateStr == "" {
		return nil, fmt.Errorf("placement date is required")
	}
	placementDate, err := time.Parse("02-01-2006", placementDateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid placement date '%s', expected DD-MM-YYYY", placementDateStr)
	}

	if maturityDateStr == "" {
		return nil, fmt.Errorf("maturity date is required")
	}
	maturityDate, err := time.Parse("02-01-2006", maturityDateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid maturity date '%s', expected DD-MM-YYYY", maturityDateStr)
	}

	if !maturityDate.After(placementDate) {
		return nil, fmt.Errorf("maturity date must be after placement date")
	}

	if currency == "" {
		currency = "USD"
	}
	if profitBasis == "" {
		profitBasis = "ACT_365"
	}
	if profitMethod == "" {
		profitMethod = "SIMPLE"
	}
	if maturityInstruction == "" {
		maturityInstruction = "PAY_TO_CASH"
	}

	autoRenewal := false
	if autoRenewalStr != "" {
		parsed, err := strconv.ParseBool(strings.ToLower(autoRenewalStr))
		if err != nil {
			return nil, fmt.Errorf("invalid auto renewal value '%s', expected TRUE or FALSE", autoRenewalStr)
		}
		autoRenewal = parsed
	}

	clientShare := portfolio.ClientSharePercentage
	sibkShare := portfolio.SIBKSharePercentage
	if clientShareStr != "" || sibkShareStr != "" {
		parsedClientShare, err := decimal.NewFromString(clientShareStr)
		if err != nil {
			return nil, fmt.Errorf("invalid client share '%s'", clientShareStr)
		}
		parsedSIBKShare, err := decimal.NewFromString(sibkShareStr)
		if err != nil {
			return nil, fmt.Errorf("invalid SIBK share '%s'", sibkShareStr)
		}
		if !parsedClientShare.Add(parsedSIBKShare).Equal(decimal.NewFromInt(100)) {
			return nil, fmt.Errorf("client share and SIBK share must sum to 100")
		}
		clientShare = parsedClientShare
		sibkShare = parsedSIBKShare
	}

	dayCountDivisor := helpers.DayCountDivisor(profitBasis)
	days := decimal.NewFromInt(int64(maturityDate.Sub(placementDate).Hours() / 24))
	expectedProfit := principalAmount.Mul(profitRate).Mul(days).Div(dayCountDivisor)
	expectedMaturityAmount := principalAmount.Add(expectedProfit)

	status := helpers.StatusActive
	if maturityDate.Before(time.Now()) {
		status = helpers.StatusMatured
	}

	return &models.FixedDeposit{
		PortfolioID:            portfolioID,
		BankID:                 bank.ID,
		Bank:                   bank,
		DepositNumber:          depositNumber,
		BankReference:          bankReference,
		Currency:               currency,
		PrincipalAmount:        principalAmount,
		ProfitRate:             profitRate,
		ProfitBasis:            profitBasis,
		ProfitMethod:           profitMethod,
		PlacementDate:          placementDate,
		MaturityDate:           maturityDate,
		ExpectedProfit:         expectedProfit,
		ExpectedMaturityAmount: expectedMaturityAmount,
		AutoRenewal:            autoRenewal,
		MaturityInstruction:    maturityInstruction,
		ClientSharePercentage:  clientShare,
		SIBKSharePercentage:    sibkShare,
		Status:                 status,
		ApprovalStatus:         helpers.ApprovalApproved,
	}, nil
}
