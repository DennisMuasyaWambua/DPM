package handlers

import (
	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SignUpHandler(c *gin.Context) {

	var body struct{
		Name string `json:"name"`
		Email string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Failed to read request body: " + err.Error(),
		})
		return
	}

	// hash the password
	hashedPassword, err := helpers.HashPassword(body.Password)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Failed to hash password",
		})
		return
	}
	
	user := models.User{
		Name: body.Name,
		Email: body.Email,
		Password: hashedPassword,
	}
	result := initializers.DB.Create(&user)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to create user",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "User created successfully",
	})

}

func LoginHandler(c *gin.Context) {
	// read email and password from request body
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Failed to read request body: " + err.Error(),
		})
		return
	}


	// look up requested user by email
	var user models.User
	initializers.DB.First(&user, "email = ?", body.Email)

	if user.ID == 0 {
		c.JSON(404, gin.H{
			"error": "User not found",
		})
		return
	}

	// check if the provided password matches the stored password
	if !helpers.CheckPasswordHash(body.Password, user.Password) {
		c.JSON(401, gin.H{
			"error": "Invalid credentials",
		})
		return
	}
	//  generate jwt token for the user
	tokenString, err := helpers.GenerateJwtToken(user.ID)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Failed to generate token",
		})
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("Authorization", tokenString, 3600*24*30, "", "", false, true)

	c.JSON(200, gin.H{
		"message": "Login successful",
		"token":   tokenString,
	})

}