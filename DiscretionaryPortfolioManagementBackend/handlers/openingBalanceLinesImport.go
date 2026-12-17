package handlers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const openingBalanceLinesSheetName = "Opening Balance Lines"

var openingBalanceLinesTemplateHeaders = []string{
	"account_code", "holding_id", "currency", "debit", "credit", "description",
}

// DownloadOpeningBalanceLinesTemplateHandler returns a fillable .csv template
// for cutting over a portfolio's opening trial balance — one row per debit
// or credit leg, optionally tagged with a holding (e.g. a fixed deposit
// number) — used to record things like profit already earned on holdings
// (not yet received) and the portfolio's custody cash balance as of the
// cutover date.
// @Summary      Download opening balance lines template
// @Description  Returns a fillable .csv template for importing a portfolio's opening trial-balance lines (holdings profit, cash balance, payables, etc.)
// @Tags         opening-balances
// @Produce      text/csv
// @Security     ApiKeyAuth
// @Success      200  {file}  file
// @Router       /api/openingbalancelines/template [get]
func DownloadOpeningBalanceLinesTemplateHandler(c *gin.Context) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	_ = writer.Write(openingBalanceLinesTemplateHeaders)
	example := [][]string{
		{"1220", "FD-R-01", "USD", "132216.43", "", "Wakala deposit"},
		{"1310", "FD-R-01", "USD", "327.79", "", "Profit earned on deposits not yet received"},
		{"1140", "", "USD", "10710.53", "", "Bank balance"},
		{"2310", "", "USD", "", "10453.08", "Payables"},
		{"2140", "", "USD", "", "5000000.00", "Initial investment"},
	}
	for _, row := range example {
		_ = writer.Write(row)
	}
	writer.Flush()

	c.Header("Content-Disposition", `attachment; filename="opening_balance_lines_template.csv"`)
	c.Data(200, "text/csv", buf.Bytes())
}

// UploadOpeningBalanceLinesHandler posts a portfolio's opening trial-balance
// lines (e.g. profit already earned on holdings not yet received, custody
// cash balance, payables) as a single cutover journal entry. Every row is
// one debit or credit leg against a chart-of-accounts code; the whole file
// must balance (total debits == total credits) or nothing is posted.
// @Summary      Upload opening balance lines
// @Description  Posts a portfolio's opening trial-balance lines (profit earned on holdings, cash balance, etc.) as a single balanced cutover journal entry
// @Tags         opening-balances
// @Accept       multipart/form-data
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id           path      string  true   "Portfolio ID"
// @Param        file         formData  file    true   "Opening balance lines .csv or .xlsx file"
// @Param        as_of_date   formData  string  false  "Cutover's effective date, DD-MM-YYYY (defaults to today; set this to the trial balance's own date, e.g. prior year end, so earlier-period balance sheets pick it up)"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/portfolios/{id}/openingbalancelines [post]
func UploadOpeningBalanceLinesHandler(c *gin.Context) {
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

	// asOfDate is the cutover's own effective date — the day the trial
	// balance these lines represent was struck (e.g. the prior year end) —
	// not the day someone happens to run this upload. Defaulting to today
	// when omitted keeps old callers working, but means a late-filed cutover
	// imported after its effective date won't show up on a balance sheet run
	// for that earlier date; always pass as_of_date for a true historical
	// cutover.
	asOfDate := time.Now()
	if raw := strings.TrimSpace(c.PostForm("as_of_date")); raw != "" {
		parsed, err := time.Parse("02-01-2006", raw)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid as_of_date, expected DD-MM-YYYY"})
			return
		}
		asOfDate = parsed
	}

	rows, err := readRowsFromUpload(fileHeader, openingBalanceLinesSheetName)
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

	var lines []journalLineInput
	var errorMessages []string
	rowCount := 0

	for i, row := range rows {
		rowNum := i + 1
		if rowNum == 1 {
			continue // header
		}
		if isBlankRow(row) {
			continue
		}
		rowCount++

		line, err := parseOpeningBalanceLineRow(row)
		if err != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("row %d: %s", rowNum, err.Error()))
			continue
		}
		lines = append(lines, *line)
	}

	if len(errorMessages) > 0 {
		importBatch.RowCount = rowCount
		importBatch.FailureCount = len(errorMessages)
		importBatch.Errors = strings.Join(errorMessages, "\n")
		initializers.DB.Save(&importBatch)
		c.JSON(400, gin.H{"error": "Fix the following rows and re-upload; nothing was posted", "errors": errorMessages})
		return
	}

	if len(lines) == 0 {
		c.JSON(400, gin.H{"error": "No data rows found in the uploaded file"})
		return
	}

	entry, err := postJournalEntry(
		asOfDate,
		fmt.Sprintf("Opening balance cutover for portfolio %s", portfolio.PortfolioCode),
		"OPENING_BALANCE",
		&importBatch.ID,
		&portfolioID,
		"",
		lines,
	)
	if err != nil {
		importBatch.RowCount = rowCount
		importBatch.FailureCount = rowCount
		importBatch.Errors = err.Error()
		initializers.DB.Save(&importBatch)
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	importBatch.RowCount = rowCount
	importBatch.SuccessCount = rowCount
	initializers.DB.Save(&importBatch)

	c.JSON(201, gin.H{
		"message":       "Opening balance lines posted successfully",
		"import":        importBatch,
		"journal_entry": entry,
	})
}

// PreviewOpeningBalanceLinesHandler parses an uploaded opening-balance-lines
// file and returns what each row would post — without writing anything to
// the database — including whether the whole file balances, using the same
// parsing/validation as UploadOpeningBalanceLinesHandler.
// @Summary      Preview opening balance lines upload
// @Description  Parses an uploaded opening-balance-lines file and returns what each row would post, without persisting anything
// @Tags         opening-balances
// @Accept       multipart/form-data
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Portfolio ID"
// @Param        file  formData  file    true  "Opening balance lines .csv or .xlsx file"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Router       /api/portfolios/{id}/openingbalancelines/preview [post]
func PreviewOpeningBalanceLinesHandler(c *gin.Context) {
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

	rows, err := readRowsFromUpload(fileHeader, openingBalanceLinesSheetName)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	type previewRow struct {
		RowNumber   int             `json:"row_number"`
		Cells       []string        `json:"cells"`
		Valid       bool            `json:"valid"`
		Error       string          `json:"error,omitempty"`
		AccountName string          `json:"account_name,omitempty"`
		Debit       decimal.Decimal `json:"debit,omitempty"`
		Credit      decimal.Decimal `json:"credit,omitempty"`
	}

	var preview []previewRow
	validCount, invalidCount := 0, 0
	totalDebit, totalCredit := decimal.Zero, decimal.Zero

	for i, row := range rows {
		rowNum := i + 1
		if rowNum == 1 {
			continue // header
		}
		if isBlankRow(row) {
			continue
		}

		line, err := parseOpeningBalanceLineRow(row)
		if err != nil {
			invalidCount++
			preview = append(preview, previewRow{RowNumber: rowNum, Cells: row, Valid: false, Error: err.Error()})
			continue
		}

		var account models.ChartOfAccount
		initializers.DB.Where("account_code = ?", line.AccountCode).First(&account)
		if account.ID == uuid.Nil {
			invalidCount++
			preview = append(preview, previewRow{RowNumber: rowNum, Cells: row, Valid: false, Error: fmt.Sprintf("chart of account '%s' not found", line.AccountCode)})
			continue
		}

		validCount++
		totalDebit = totalDebit.Add(line.Debit)
		totalCredit = totalCredit.Add(line.Credit)
		preview = append(preview, previewRow{
			RowNumber:   rowNum,
			Cells:       row,
			Valid:       true,
			AccountName: account.AccountName,
			Debit:       line.Debit,
			Credit:      line.Credit,
		})
	}

	c.JSON(200, gin.H{
		"headers":       openingBalanceLinesTemplateHeaders,
		"rows":          preview,
		"row_count":     len(preview),
		"valid_count":   validCount,
		"invalid_count": invalidCount,
		"total_debit":   totalDebit,
		"total_credit":  totalCredit,
		"balances":      invalidCount == 0 && totalDebit.Equal(totalCredit),
	})
}

func parseOpeningBalanceLineRow(row []string) (*journalLineInput, error) {
	accountCode := cellAt(row, 0)
	holdingID := cellAt(row, 1)
	currency := cellAt(row, 2)
	debitStr := cellAt(row, 3)
	creditStr := cellAt(row, 4)
	description := cellAt(row, 5)

	if accountCode == "" {
		return nil, fmt.Errorf("account_code is required")
	}

	debit := decimal.Zero
	if debitStr != "" {
		parsed, err := decimal.NewFromString(debitStr)
		if err != nil {
			return nil, fmt.Errorf("invalid debit '%s'", debitStr)
		}
		debit = parsed
	}

	credit := decimal.Zero
	if creditStr != "" {
		parsed, err := decimal.NewFromString(creditStr)
		if err != nil {
			return nil, fmt.Errorf("invalid credit '%s'", creditStr)
		}
		credit = parsed
	}

	if debit.IsZero() && credit.IsZero() {
		return nil, fmt.Errorf("either debit or credit must be set")
	}
	if !debit.IsZero() && !credit.IsZero() {
		return nil, fmt.Errorf("only one of debit or credit may be set per row")
	}

	if description == "" {
		description = "Opening balance cutover"
	}
	if holdingID != "" {
		description = fmt.Sprintf("%s — %s", description, holdingID)
	}

	return &journalLineInput{
		AccountCode: accountCode,
		Description: description,
		Debit:       debit,
		Credit:      credit,
		Currency:    currency,
	}, nil
}
