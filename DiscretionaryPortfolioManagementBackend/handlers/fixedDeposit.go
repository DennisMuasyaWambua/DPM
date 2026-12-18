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

// CreateFixedDepositHandler places a new fixed deposit under a portfolio.
// @Summary      Create fixed deposit
// @Description  Places a new fixed deposit, with an optional per-deposit client/SIBK profit-split
// @Tags         fixed-deposits
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object{portfolio_id=string,bank_id=string,deposit_number=string,bank_reference=string,currency=string,principal_amount=string,profit_rate=string,profit_basis=string,profit_method=string,product_structure=string,shariah_approval_ref=string,placement_date=string,maturity_date=string,auto_renewal=bool,maturity_instruction=string,client_share_percentage=string,sibk_share_percentage=string}  true  "Fixed deposit details"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/createfixeddeposit [post]
func CreateFixedDepositHandler(c *gin.Context) {
	var body struct {
		PortfolioID        string `json:"portfolio_id"`
		BankID             string `json:"bank_id"`
		DepositNumber      string `json:"deposit_number"`
		BankReference      string `json:"bank_reference"`
		Currency           string `json:"currency"`
		PrincipalAmount    string `json:"principal_amount"`
		ProfitRate         string `json:"profit_rate"`
		ProfitBasis        string `json:"profit_basis"`
		ProfitMethod       string `json:"profit_method"`
		ProductStructure   string `json:"product_structure"`
		ShariahApprovalRef string `json:"shariah_approval_ref"`
		PlacementDate      string `json:"placement_date"`
		MaturityDate       string `json:"maturity_date"`
		AutoRenewal        bool   `json:"auto_renewal"`
		MaturityInstruction string `json:"maturity_instruction"`
		// Profit-split percentages (0-100, must sum to 100). Defaults to the
		// portfolio's configured split when both are omitted.
		ClientSharePercentage string `json:"client_share_percentage"`
		SIBKSharePercentage   string `json:"sibk_share_percentage"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Failed to read request body: " + err.Error(),
		})
		return
	}

	portfolioID, err := uuid.Parse(body.PortfolioID)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid portfolio_id",
		})
		return
	}

	var portfolio models.Portfolio
	initializers.DB.Preload("Client").Preload("CustodianBank").First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{
			"error": "Portfolio not found",
		})
		return
	}

	bankID, err := uuid.Parse(body.BankID)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid bank_id",
		})
		return
	}

	var bank models.Bank
	initializers.DB.First(&bank, "id = ?", bankID)
	if bank.ID == uuid.Nil {
		c.JSON(404, gin.H{
			"error": "Bank not found",
		})
		return
	}

	if body.DepositNumber == "" {
		c.JSON(400, gin.H{
			"error": "deposit_number is required",
		})
		return
	}

	principalAmount, err := decimal.NewFromString(body.PrincipalAmount)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid principal_amount",
		})
		return
	}

	// profit_rate is entered as a percentage (e.g. "4.25" for 4.25%), stored as a fraction
	profitRatePercent, err := decimal.NewFromString(body.ProfitRate)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid profit_rate",
		})
		return
	}
	profitRate := profitRatePercent.Div(decimal.NewFromInt(100))

	placementDate, err := time.Parse("2006-01-02", body.PlacementDate)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid placement_date, expected format YYYY-MM-DD",
		})
		return
	}

	maturityDate, err := time.Parse("2006-01-02", body.MaturityDate)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid maturity_date, expected format YYYY-MM-DD",
		})
		return
	}

	if !maturityDate.After(placementDate) {
		c.JSON(400, gin.H{
			"error": "maturity_date must be after placement_date",
		})
		return
	}

	profitBasis := body.ProfitBasis
	if profitBasis == "" {
		profitBasis = "ACT_365"
	}

	profitMethod := body.ProfitMethod
	if profitMethod == "" {
		profitMethod = "SIMPLE"
	}

	dayCountDivisor := helpers.DayCountDivisor(profitBasis)

	days := decimal.NewFromInt(int64(maturityDate.Sub(placementDate).Hours() / 24))

	// simple interest: profit = principal * rate * days / basis
	expectedProfit := principalAmount.Mul(profitRate).Mul(days).Div(dayCountDivisor)
	expectedMaturityAmount := principalAmount.Add(expectedProfit)

	currency := body.Currency
	if currency == "" {
		currency = "USD"
	}

	maturityInstruction := body.MaturityInstruction
	if maturityInstruction == "" {
		maturityInstruction = "PAY_TO_CASH"
	}

	// Default to the portfolio's configured split when the request omits both.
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

	fixedDeposit := models.FixedDeposit{
		PortfolioID:            portfolioID,
		BankID:                 bankID,
		DepositNumber:          body.DepositNumber,
		BankReference:          body.BankReference,
		Currency:               currency,
		PrincipalAmount:        principalAmount,
		ProfitRate:             profitRate,
		ProfitBasis:            profitBasis,
		ProfitMethod:           profitMethod,
		ProductStructure:       body.ProductStructure,
		ShariahApprovalRef:     body.ShariahApprovalRef,
		PlacementDate:          placementDate,
		MaturityDate:           maturityDate,
		ExpectedProfit:         expectedProfit,
		ExpectedMaturityAmount: expectedMaturityAmount,
		AutoRenewal:            body.AutoRenewal,
		MaturityInstruction:    maturityInstruction,
		ClientSharePercentage:  clientShare,
		SIBKSharePercentage:    sibkShare,
		Status:                 helpers.StatusPending,
		ApprovalStatus:         helpers.ApprovalPending,
		Portfolio: 		        portfolio,
		Bank:                   bank,

	}

	result := initializers.DB.Create(&fixedDeposit)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to create fixed deposit: " + result.Error.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message":       "Fixed deposit placement created successfully",
		"fixed_deposit": fixedDeposit,
	})
}

// GetFixedDepositsHandler lists all fixed deposit placements.
// @Summary      List fixed deposits
// @Description  Returns every fixed deposit placement with its portfolio and bank
// @Tags         fixed-deposits
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/getfixeddeposits [get]
func GetFixedDepositsHandler(c *gin.Context) {
	var fixedDeposits []models.FixedDeposit
	initializers.DB.Preload("Portfolio.Client").Preload("Portfolio.CustodianBank").Preload("Bank").
		Order("placement_date desc").Find(&fixedDeposits)

	c.JSON(200, gin.H{
		"fixed_deposits": fixedDeposits,
	})
}

// GetFixedDepositHandler returns a single fixed deposit placement by id.
// @Summary      Get fixed deposit
// @Description  Returns a single fixed deposit placement with its portfolio and bank
// @Tags         fixed-deposits
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Fixed Deposit ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/getfixeddeposit/{id} [get]
func GetFixedDepositHandler(c *gin.Context) {
	fixedDepositID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid fixed deposit id"})
		return
	}

	var fixedDeposit models.FixedDeposit
	initializers.DB.Preload("Portfolio.Client").Preload("Portfolio.CustodianBank").Preload("Bank").
		First(&fixedDeposit, "id = ?", fixedDepositID)
	if fixedDeposit.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Fixed deposit not found"})
		return
	}

	c.JSON(200, gin.H{
		"fixed_deposit": fixedDeposit,
	})
}
