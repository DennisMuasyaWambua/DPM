package handlers

import (
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateClientHandler registers a new client.
// @Summary      Create client
// @Description  Creates a new client (Individual or Corporate)
// @Tags         clients
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object{name=string,email=string,phone=string,address=string,client_type=string}  true  "Client details"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/createclient [post]
func CreateClientHandler(c *gin.Context) {
	var body struct{
		Name    string `json:"name"`
		Email   string `json:"email"`
		Phone   string `json:"phone"`
		Address string `json:"address"`
		ClientType string `json:"client_type"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Failed to read request body: " + err.Error(),
		})
		return																																		
	}

	if body.ClientType != "Individual" && body.ClientType != "Corporate"{
		c.JSON(400, gin.H{
			"error": "Invalid client type. Must be 'Individual' or 'Corporate'",
		})
		return
	}

	client := models.Client{
		Name: body.Name,
		Email: body.Email,
		Phone: body.Phone,
		Address: body.Address,
		ClientType: models.ClientType(body.ClientType),
	}

	result := initializers.DB.Create(&client)
	if result.Error != nil{
		c.JSON(500, gin.H{
			"error": "Failed to create client: " + result.Error.Error(),
		})
		return
	}
	c.JSON(201, gin.H{
		"message": "Client created successfully",
		"client": client,
	})
}

// GetClientsHandler lists all clients.
// @Summary      List clients
// @Description  Returns every client with its mandates and portfolios
// @Tags         clients
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/getclients [get]
func GetClientsHandler(c *gin.Context) {
	var clients []models.Client
	initializers.DB.Preload("Mandates").Preload("Portfolios").Find(&clients)

	c.JSON(200, gin.H{
		"clients": clients,
	})
}

// GetClientHandler returns a single client by id.
// @Summary      Get client
// @Description  Returns a single client with its mandates and portfolios
// @Tags         clients
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Client ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/getclient/{id} [get]
func GetClientHandler(c *gin.Context) {
	clientID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid client id",
		})
		return
	}

	var client models.Client
	initializers.DB.Preload("Mandates").Preload("Portfolios").First(&client, "client_id = ?", clientID)
	if client.ClientID == uuid.Nil {
		c.JSON(404, gin.H{
			"error": "Client not found",
		})
		return
	}

	c.JSON(200, gin.H{
		"client": client,
	})
}

// UpdateClientHandler updates an existing client.
// @Summary      Update client
// @Description  Updates one or more fields on an existing client
// @Tags         clients
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Client ID"
// @Param        body  body      object{name=string,email=string,phone=string,address=string,client_type=string,trading_name=string,registration_number=string,tax_pin=string,country=string,status=string}  true  "Fields to update"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/updateclient/{id} [put]
func UpdateClientHandler(c *gin.Context) {
	clientID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid client id",
		})
		return
	}

	var client models.Client
	initializers.DB.First(&client, "client_id = ?", clientID)
	if client.ClientID == uuid.Nil {
		c.JSON(404, gin.H{
			"error": "Client not found",
		})
		return
	}

	var body struct {
		Name               string `json:"name"`
		Email              string `json:"email"`
		Phone              string `json:"phone"`
		Address            string `json:"address"`
		ClientType         string `json:"client_type"`
		TradingName        string `json:"trading_name"`
		RegistrationNumber string `json:"registration_number"`
		TaxPin             string `json:"tax_pin"`
		Country            string `json:"country"`
		Status             string `json:"status"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Failed to read request body: " + err.Error(),
		})
		return
	}

	updates := map[string]any{}
	if body.Name != "" {
		updates["name"] = body.Name
	}
	if body.Email != "" {
		updates["email"] = body.Email
	}
	if body.Phone != "" {
		updates["phone"] = body.Phone
	}
	if body.Address != "" {
		updates["address"] = body.Address
	}
	if body.ClientType != "" {
		if body.ClientType != "Individual" && body.ClientType != "Corporate" {
			c.JSON(400, gin.H{
				"error": "Invalid client type. Must be 'Individual' or 'Corporate'",
			})
			return
		}
		updates["client_type"] = body.ClientType
	}
	if body.TradingName != "" {
		updates["trading_name"] = body.TradingName
	}
	if body.RegistrationNumber != "" {
		updates["registration_number"] = body.RegistrationNumber
	}
	if body.TaxPin != "" {
		updates["tax_pin"] = body.TaxPin
	}
	if body.Country != "" {
		updates["country"] = body.Country
	}
	if body.Status != "" {
		updates["status"] = body.Status
	}

	if len(updates) == 0 {
		c.JSON(400, gin.H{
			"error": "No fields provided to update",
		})
		return
	}

	result := initializers.DB.Model(&client).Updates(updates)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to update client: " + result.Error.Error(),
		})
		return
	}

	initializers.DB.Preload("Mandates").Preload("Portfolios").First(&client, "client_id = ?", clientID)

	c.JSON(200, gin.H{
		"message": "Client updated successfully",
		"client":  client,
	})
}

