package handlers

import (
	"fmt"
	"strings"

	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// parseCustodyFeeBasis normalises a request's custody_fee_basis into
// models.CustodyFeeBasisPrincipal/Profit, defaulting to PRINCIPAL for an
// empty or unrecognised value — a half-typed basis must never silently
// bill on profit instead of principal, or vice versa.
func parseCustodyFeeBasis(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), models.CustodyFeeBasisProfit) {
		return models.CustodyFeeBasisProfit
	}
	return models.CustodyFeeBasisPrincipal
}

// CreateBankHandler registers a new bank.
// @Summary      Create bank
// @Description  Creates a new bank record, including its custody fee billing formula
// @Tags         banks
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object{bank_code=string,name=string,branch_name=string,swift_code=string,country_code=string,address=string,email=string,phone=string,custody_fee_basis=string,custody_fee_rate_pct=string,custody_fee_excise_duty_pct=string,custody_fee_vat_pct=string}  true  "Bank details. custody_fee_basis is PRINCIPAL (rate% / 12 of principal, every month held) or PROFIT (rate% of that month's own gross profit, e.g. BOA). custody_fee_rate_pct/excise_duty_pct/vat_pct default to 0 (no fee)."
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/createbank [post]
func CreateBankHandler(c *gin.Context) {
	var body struct {
		BankCode    string `json:"bank_code"`
		Name        string `json:"name"`
		BranchName  string `json:"branch_name"`
		SwiftCode   string `json:"swift_code"`
		CountryCode string `json:"country_code"`
		Address     string `json:"address"`
		Email       string `json:"email"`
		Phone       string `json:"phone"`

		CustodyFeeBasis         string `json:"custody_fee_basis"`
		CustodyFeeRatePct       string `json:"custody_fee_rate_pct"`
		CustodyFeeExciseDutyPct string `json:"custody_fee_excise_duty_pct"`
		CustodyFeeVATPct        string `json:"custody_fee_vat_pct"`
		WHTRatePct              string `json:"wht_rate_pct"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Failed to read request body: " + err.Error(),
		})
		return
	}

	if body.BankCode == "" || body.Name == "" {
		c.JSON(400, gin.H{
			"error": "bank_code and name are required",
		})
		return
	}

	parsePct := func(raw string, label string) (decimal.Decimal, error) {
		if strings.TrimSpace(raw) == "" {
			return decimal.Zero, nil
		}
		value, err := decimal.NewFromString(raw)
		if err != nil || value.IsNegative() {
			return decimal.Zero, fmt.Errorf("%s must be a non-negative number", label)
		}
		return value, nil
	}
	custodyRate, err := parsePct(body.CustodyFeeRatePct, "custody_fee_rate_pct")
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	custodyExcise, err := parsePct(body.CustodyFeeExciseDutyPct, "custody_fee_excise_duty_pct")
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	custodyVAT, err := parsePct(body.CustodyFeeVATPct, "custody_fee_vat_pct")
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	whtRate, err := parsePct(body.WHTRatePct, "wht_rate_pct")
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	bank := models.Bank{
		BankCode:   body.BankCode,
		Name:       body.Name,
		BranchName: body.BranchName,
		SwiftCode:  body.SwiftCode,
		Address:    body.Address,
		Email:      body.Email,
		Phone:      body.Phone,

		CustodyFeeBasis:         parseCustodyFeeBasis(body.CustodyFeeBasis),
		CustodyFeeRatePct:       custodyRate,
		CustodyFeeExciseDutyPct: custodyExcise,
		CustodyFeeVATPct:        custodyVAT,
		WHTRatePct:              whtRate,
	}

	if body.CountryCode != "" {
		bank.CountryCode = body.CountryCode
	}

	result := initializers.DB.Create(&bank)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to create bank: " + result.Error.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "Bank created successfully",
		"bank":    bank,
	})
}

// UpdateBankHandler updates an existing bank's reference details.
// @Summary      Update bank
// @Description  Updates one or more fields on an existing bank
// @Tags         banks
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Bank ID"
// @Param        body  body      object{name=string,branch_name=string,swift_code=string,country_code=string,address=string,email=string,phone=string,status=string}  true  "Fields to update"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/updatebank/{id} [put]
func UpdateBankHandler(c *gin.Context) {
	bankID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid bank id"})
		return
	}

	var bank models.Bank
	initializers.DB.First(&bank, "id = ?", bankID)
	if bank.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Bank not found"})
		return
	}

	var body struct {
		Name        string `json:"name"`
		BranchName  string `json:"branch_name"`
		SwiftCode   string `json:"swift_code"`
		CountryCode string `json:"country_code"`
		Address     string `json:"address"`
		Email       string `json:"email"`
		Phone       string `json:"phone"`
		Status      string `json:"status"`

		CustodyFeeBasis         string `json:"custody_fee_basis"`
		CustodyFeeRatePct       string `json:"custody_fee_rate_pct"`
		CustodyFeeExciseDutyPct string `json:"custody_fee_excise_duty_pct"`
		CustodyFeeVATPct        string `json:"custody_fee_vat_pct"`
		WHTRatePct              string `json:"wht_rate_pct"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Failed to read request body: " + err.Error()})
		return
	}

	updates := map[string]any{}
	if body.Name != "" {
		updates["name"] = body.Name
	}
	if body.BranchName != "" {
		updates["branch_name"] = body.BranchName
	}
	if body.SwiftCode != "" {
		updates["swift_code"] = body.SwiftCode
	}
	if body.CountryCode != "" {
		updates["country_code"] = body.CountryCode
	}
	if body.Address != "" {
		updates["address"] = body.Address
	}
	if body.Email != "" {
		updates["email"] = body.Email
	}
	if body.Phone != "" {
		updates["phone"] = body.Phone
	}
	if body.Status != "" {
		updates["status"] = body.Status
	}
	if body.CustodyFeeBasis != "" {
		updates["custody_fee_basis"] = parseCustodyFeeBasis(body.CustodyFeeBasis)
	}
	parsePct := func(raw string) (decimal.Decimal, bool, error) {
		if strings.TrimSpace(raw) == "" {
			return decimal.Zero, false, nil
		}
		value, err := decimal.NewFromString(raw)
		if err != nil || value.IsNegative() {
			return decimal.Zero, false, fmt.Errorf("custody fee percentages must be non-negative numbers")
		}
		return value, true, nil
	}
	if value, present, err := parsePct(body.CustodyFeeRatePct); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	} else if present {
		updates["custody_fee_rate_pct"] = value
	}
	if value, present, err := parsePct(body.CustodyFeeExciseDutyPct); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	} else if present {
		updates["custody_fee_excise_duty_pct"] = value
	}
	if value, present, err := parsePct(body.CustodyFeeVATPct); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	} else if present {
		updates["custody_fee_vat_pct"] = value
	}
	if value, present, err := parsePct(body.WHTRatePct); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	} else if present {
		updates["wht_rate_pct"] = value
	}

	if len(updates) == 0 {
		c.JSON(400, gin.H{"error": "No fields provided to update"})
		return
	}

	if err := initializers.DB.Model(&bank).Updates(updates).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update bank: " + err.Error()})
		return
	}

	initializers.DB.First(&bank, "id = ?", bankID)

	c.JSON(200, gin.H{
		"message": "Bank updated successfully",
		"bank":    bank,
	})
}

// GetBanksHandler lists all banks.
// @Summary      List banks
// @Description  Returns all banks ordered by bank code
// @Tags         banks
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/getbanks [get]
func GetBanksHandler(c *gin.Context) {
	var banks []models.Bank
	initializers.DB.Order("bank_code asc").Find(&banks)

	c.JSON(200, gin.H{
		"banks": banks,
	})
}
