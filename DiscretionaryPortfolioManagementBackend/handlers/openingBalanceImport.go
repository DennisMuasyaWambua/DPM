package handlers

import (
	"fmt"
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
	"Notes",
}

// DownloadOpeningBalanceTemplateHandler returns a fillable .xlsx template for
// bulk-uploading a portfolio's historical fixed deposit opening balances.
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

// UploadOpeningBalancesHandler bulk-creates historical fixed deposit
// placements for a portfolio from an uploaded .xlsx (see
// DownloadOpeningBalanceTemplateHandler for the expected layout), then
// backfills accrual for each one from its placement date up to today.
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

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(400, gin.H{"error": "Failed to open uploaded file: " + err.Error()})
		return
	}
	defer file.Close()

	f, err := excelize.OpenReader(file)
	if err != nil {
		c.JSON(400, gin.H{"error": "Failed to parse xlsx file: " + err.Error()})
		return
	}
	defer f.Close()

	rows, err := f.GetRows(openingBalanceSheetName)
	if err != nil {
		c.JSON(400, gin.H{"error": fmt.Sprintf("Sheet '%s' not found in uploaded file", openingBalanceSheetName)})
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

		fixedDeposit, err := parseOpeningBalanceRow(row, portfolioID)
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

		if _, _, err := accrueRange(*fixedDeposit, fixedDeposit.PlacementDate, time.Now()); err != nil {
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

func parseOpeningBalanceRow(row []string, portfolioID uuid.UUID) (*models.FixedDeposit, error) {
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

	if bankCode == "" {
		return nil, fmt.Errorf("bank code is required")
	}
	if depositNumber == "" {
		return nil, fmt.Errorf("deposit number is required")
	}

	var bank models.Bank
	initializers.DB.First(&bank, "bank_code = ?", bankCode)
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
		Status:                 status,
		ApprovalStatus:         helpers.ApprovalApproved,
	}, nil
}
