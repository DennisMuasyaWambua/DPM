package handlers

import (
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
)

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

func GetBanksHandler(c *gin.Context) {
	var banks []models.Bank
	initializers.DB.Order("bank_code asc").Find(&banks)

	c.JSON(200, gin.H{
		"banks": banks,
	})
}
