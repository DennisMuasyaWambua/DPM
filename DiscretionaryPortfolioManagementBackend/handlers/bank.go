package handlers

import (
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateBankHandler registers a new bank.
// @Summary      Create bank
// @Description  Creates a new bank record
// @Tags         banks
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object{bank_code=string,name=string,branch_name=string,swift_code=string,country_code=string,address=string,email=string,phone=string}  true  "Bank details"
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

	bank := models.Bank{
		BankCode:   body.BankCode,
		Name:       body.Name,
		BranchName: body.BranchName,
		SwiftCode:  body.SwiftCode,
		Address:    body.Address,
		Email:      body.Email,
		Phone:      body.Phone,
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
