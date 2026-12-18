package handlers

import (
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// CreateSukukHandler books a new Sukuk holding under a portfolio. Issuer,
// ISIN and every other term are free-form fields on the request — nothing
// about a country or issuer is hardcoded, so a holding from any new issuer
// is just another row, exactly like placing a fixed deposit with a new
// bank.
// @Summary      Create Sukuk holding
// @Description  Books a new Sukuk holding, with an optional per-holding client/SIBK profit-split
// @Tags         sukuk
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object{portfolio_id=string,bank_id=string,sukuk_number=string,issuer=string,isin=string,currency=string,face_value=string,clean_price_pct=string,accrued_profit_bought=string,coupon_rate=string,coupon_frequency=string,day_count_basis=string,settlement_date=string,maturity_date=string,wht_rate_pct=string,client_share_percentage=string,sibk_share_percentage=string}  true  "Sukuk details"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/createsukuk [post]
func CreateSukukHandler(c *gin.Context) {
	var body struct {
		PortfolioID         string `json:"portfolio_id"`
		BankID              string `json:"bank_id"`
		SukukNumber         string `json:"sukuk_number"`
		Issuer              string `json:"issuer"`
		ISIN                string `json:"isin"`
		Currency            string `json:"currency"`
		FaceValue           string `json:"face_value"`
		CleanPricePct       string `json:"clean_price_pct"`
		AccruedProfitBought string `json:"accrued_profit_bought"`
		CouponRate          string `json:"coupon_rate"`
		CouponFrequency     string `json:"coupon_frequency"`
		DayCountBasis       string `json:"day_count_basis"`
		SettlementDate      string `json:"settlement_date"`
		MaturityDate        string `json:"maturity_date"`
		WHTRatePct          string `json:"wht_rate_pct"`
		// Profit-split percentages (0-100, must sum to 100). Defaults to the
		// portfolio's configured split when both are omitted.
		ClientSharePercentage string `json:"client_share_percentage"`
		SIBKSharePercentage   string `json:"sibk_share_percentage"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Failed to read request body: " + err.Error()})
		return
	}

	portfolioID, err := uuid.Parse(body.PortfolioID)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid portfolio_id"})
		return
	}
	var portfolio models.Portfolio
	initializers.DB.Preload("Client").Preload("CustodianBank").First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Portfolio not found"})
		return
	}

	bankID, err := uuid.Parse(body.BankID)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid bank_id"})
		return
	}
	var bank models.Bank
	initializers.DB.First(&bank, "id = ?", bankID)
	if bank.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Bank not found"})
		return
	}

	if body.SukukNumber == "" {
		c.JSON(400, gin.H{"error": "sukuk_number is required"})
		return
	}
	if body.Issuer == "" {
		c.JSON(400, gin.H{"error": "issuer is required"})
		return
	}

	faceValue, err := decimal.NewFromString(body.FaceValue)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid face_value"})
		return
	}

	cleanPricePct := decimal.NewFromInt(100)
	if body.CleanPricePct != "" {
		cleanPricePct, err = decimal.NewFromString(body.CleanPricePct)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid clean_price_pct"})
			return
		}
	}
	cleanCost := faceValue.Mul(cleanPricePct).Div(decimal.NewFromInt(100))

	accruedProfitBought := decimal.Zero
	if body.AccruedProfitBought != "" {
		accruedProfitBought, err = decimal.NewFromString(body.AccruedProfitBought)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid accrued_profit_bought"})
			return
		}
	}
	settlementAmount := cleanCost.Add(accruedProfitBought)

	// coupon_rate is entered as a percentage (e.g. "6.375" for 6.375%), stored as a fraction
	couponRatePercent, err := decimal.NewFromString(body.CouponRate)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid coupon_rate"})
		return
	}
	couponRate := couponRatePercent.Div(decimal.NewFromInt(100))

	settlementDate, err := time.Parse("2006-01-02", body.SettlementDate)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid settlement_date, expected format YYYY-MM-DD"})
		return
	}
	maturityDate, err := time.Parse("2006-01-02", body.MaturityDate)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid maturity_date, expected format YYYY-MM-DD"})
		return
	}
	if !maturityDate.After(settlementDate) {
		c.JSON(400, gin.H{"error": "maturity_date must be after settlement_date"})
		return
	}

	currency := body.Currency
	if currency == "" {
		currency = "USD"
	}
	couponFrequency := body.CouponFrequency
	if couponFrequency == "" {
		couponFrequency = "SEMI_ANNUAL"
	}
	dayCountBasis := body.DayCountBasis
	if dayCountBasis == "" {
		dayCountBasis = "30_360"
	}

	whtRatePct := decimal.Zero
	if body.WHTRatePct != "" {
		whtRatePct, err = decimal.NewFromString(body.WHTRatePct)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid wht_rate_pct"})
			return
		}
	}

	clientShare := portfolio.ClientSharePercentage
	sibkShare := portfolio.SIBKSharePercentage
	if body.ClientSharePercentage != "" || body.SIBKSharePercentage != "" {
		clientShare, err = decimal.NewFromString(body.ClientSharePercentage)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid client_share_percentage"})
			return
		}
		sibkShare, err = decimal.NewFromString(body.SIBKSharePercentage)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid sibk_share_percentage"})
			return
		}
	}
	if !clientShare.Add(sibkShare).Equal(decimal.NewFromInt(100)) {
		c.JSON(400, gin.H{"error": "client_share_percentage and sibk_share_percentage must sum to 100"})
		return
	}

	sukuk := models.Sukuk{
		PortfolioID:           portfolioID,
		BankID:                bankID,
		SukukNumber:           body.SukukNumber,
		Issuer:                body.Issuer,
		ISIN:                  body.ISIN,
		Currency:              currency,
		FaceValue:             faceValue,
		CleanPricePct:         cleanPricePct,
		CleanCost:             cleanCost,
		AccruedProfitBought:   accruedProfitBought,
		SettlementAmount:      settlementAmount,
		CouponRate:            couponRate,
		CouponFrequency:       couponFrequency,
		DayCountBasis:         dayCountBasis,
		SettlementDate:        settlementDate,
		MaturityDate:          maturityDate,
		ClientSharePercentage: clientShare,
		SIBKSharePercentage:   sibkShare,
		WHTRatePct:            whtRatePct,
		Status:                helpers.StatusActive,
		ApprovalStatus:        helpers.ApprovalPending,
		Portfolio:             portfolio,
		Bank:                  bank,
	}

	if err := initializers.DB.Create(&sukuk).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create Sukuk holding: " + err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"message": "Sukuk holding booked successfully",
		"sukuk":   sukuk,
	})
}

// GetSukuksHandler lists every Sukuk holding.
// @Summary      List Sukuk holdings
// @Description  Returns every Sukuk holding with its portfolio and custodian bank
// @Tags         sukuk
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/getsukuks [get]
func GetSukuksHandler(c *gin.Context) {
	var sukuks []models.Sukuk
	initializers.DB.Preload("Portfolio.Client").Preload("Portfolio.CustodianBank").Preload("Bank").
		Order("settlement_date desc").Find(&sukuks)

	c.JSON(200, gin.H{"sukuks": sukuks})
}

// GetSukukHandler returns a single Sukuk holding by id.
// @Summary      Get Sukuk holding
// @Description  Returns a single Sukuk holding with its portfolio and custodian bank
// @Tags         sukuk
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Sukuk ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/getsukuk/{id} [get]
func GetSukukHandler(c *gin.Context) {
	sukukID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid sukuk id"})
		return
	}

	var sukuk models.Sukuk
	initializers.DB.Preload("Portfolio.Client").Preload("Portfolio.CustodianBank").Preload("Bank").
		First(&sukuk, "id = ?", sukukID)
	if sukuk.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Sukuk holding not found"})
		return
	}

	c.JSON(200, gin.H{"sukuk": sukuk})
}

// RunSukukAccrualHandler catches a single Sukuk holding's coupon accrual up
// to a date — the Sukuk equivalent of RunAccrualHandler.
// @Summary      Run accrual for a Sukuk holding
// @Description  Catches a Sukuk holding's coupon accrual up to a date, posting one journal entry per elapsed calendar month not yet recorded
// @Tags         sukuk
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  string  true   "Sukuk ID"
// @Param        body  body  object{accrual_date=string}  false  "Date in DD-MM-YYYY format"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/sukuks/{id}/accrue [post]
func RunSukukAccrualHandler(c *gin.Context) {
	sukukID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid sukuk id"})
		return
	}

	var body struct {
		AccrualDate string `json:"accrual_date"`
	}
	_ = c.ShouldBindJSON(&body)

	var sukuk models.Sukuk
	initializers.DB.Preload("Bank").First(&sukuk, "id = ?", sukukID)
	if sukuk.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Sukuk holding not found"})
		return
	}

	asOf := time.Now()
	if body.AccrualDate != "" {
		asOf, err = time.Parse("02-01-2006", body.AccrualDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid accrual_date, expected format DD-MM-YYYY"})
			return
		}
	}

	accruals, err := AccrueSukukSchedule(sukuk, asOf)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to run accrual: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message":  "Sukuk accrual run complete",
		"created":  len(accruals),
		"accruals": accruals,
	})
}

// GetSukukAccrualScheduleHandler returns a Sukuk holding's whole projected
// accrual schedule, merged with whatever has actually been posted — the
// Sukuk equivalent of GetFixedDepositAccrualScheduleHandler.
// @Summary      Sukuk accrual schedule
// @Description  Projects a Sukuk holding's whole monthly coupon/amortisation schedule, merged with what has actually been posted to the ledger
// @Tags         sukuk
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id     path   string  true   "Sukuk ID"
// @Param        as_of  query  string  false  "As-of date, DD-MM-YYYY (defaults to today)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/sukuks/{id}/schedule [get]
func GetSukukAccrualScheduleHandler(c *gin.Context) {
	sukukID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid sukuk id"})
		return
	}

	var sukuk models.Sukuk
	initializers.DB.Preload("Bank").First(&sukuk, "id = ?", sukukID)
	if sukuk.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Sukuk holding not found"})
		return
	}

	asOf := time.Now()
	if param := c.Query("as_of"); param != "" {
		parsed, err := time.Parse("02-01-2006", param)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid as_of, expected format DD-MM-YYYY"})
			return
		}
		asOf = parsed
	}

	schedule := BuildSukukAccrualSchedule(sukuk, asOf)

	var posted []models.SukukAccrual
	initializers.DB.Where("sukuk_id = ?", sukukID).Order("period_end asc").Find(&posted)
	postedByPeriodEnd := map[string]models.SukukAccrual{}
	for _, row := range posted {
		postedByPeriodEnd[row.PeriodEnd.Format("2006-01-02")] = row
	}

	type scheduleRow struct {
		SukukAccrualScheduleMonth
		Posted         bool       `json:"posted"`
		AccrualID      *uuid.UUID `json:"accrual_id,omitempty"`
		JournalEntryID *uuid.UUID `json:"journal_entry_id,omitempty"`
	}
	rows := make([]scheduleRow, 0, len(schedule))
	for _, month := range schedule {
		row := scheduleRow{SukukAccrualScheduleMonth: month}
		if match, ok := postedByPeriodEnd[month.PeriodEnd.Format("2006-01-02")]; ok {
			row.Posted = true
			row.AccrualID = &match.ID
			row.JournalEntryID = match.JournalEntryID
		}
		rows = append(rows, row)
	}

	c.JSON(200, gin.H{
		"sukuk_id":     sukukID,
		"sukuk_number": sukuk.SukukNumber,
		"as_of":        asOf.Format("2006-01-02"),
		"schedule":     rows,
	})
}

// GetSukukAccrualsHandler lists every accrual recorded for a single Sukuk
// holding, with its matching custody fee attached — the Sukuk equivalent of
// GetFixedDepositAccrualsHandler/attachCustodyFees.
// @Summary      List accruals for a Sukuk holding
// @Description  Returns every accrual recorded for a single Sukuk holding, most recent first, each with its matching custody fee attached
// @Tags         sukuk
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  string  true  "Sukuk ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/sukuks/{id}/accruals [get]
func GetSukukAccrualsHandler(c *gin.Context) {
	sukukID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid sukuk id"})
		return
	}

	var sukuk models.Sukuk
	initializers.DB.First(&sukuk, "id = ?", sukukID)
	if sukuk.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Sukuk holding not found"})
		return
	}

	var accruals []models.SukukAccrual
	initializers.DB.Where("sukuk_id = ?", sukukID).Order("period_end desc").Find(&accruals)

	var fees []models.SukukCustodyFee
	initializers.DB.Where("sukuk_id = ?", sukukID).Find(&fees)
	feeByPeriodEnd := map[string]models.SukukCustodyFee{}
	for _, fee := range fees {
		feeByPeriodEnd[fee.PeriodEnd.Format("2006-01-02")] = fee
	}

	type accrualWithCustodyFee struct {
		models.SukukAccrual
		CustodyFee       *decimal.Decimal `json:"custody_fee,omitempty"`
		CustodyFeeStatus string           `json:"custody_fee_status,omitempty"`
	}
	result := make([]accrualWithCustodyFee, 0, len(accruals))
	for _, accrual := range accruals {
		row := accrualWithCustodyFee{SukukAccrual: accrual}
		if fee, ok := feeByPeriodEnd[accrual.PeriodEnd.Format("2006-01-02")]; ok {
			amount := fee.TotalFee
			row.CustodyFee = &amount
			row.CustodyFeeStatus = fee.Status
		}
		result = append(result, row)
	}

	c.JSON(200, gin.H{"accruals": result})
}
