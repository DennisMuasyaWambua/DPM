package middlewares

import (
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthenticationMiddleware(c *gin.Context) {
	// get token from Authorization header or cookie
	tokenString := c.GetHeader("Authorization")
	if tokenString != "" && len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	}

	if tokenString == "" {
		tokenString, _ = c.Cookie("Authorization")
	}

	if tokenString == "" {
		c.JSON(401, gin.H{
			"error": "Unauthorized",
		})
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}																			
	// Decode check if the cookie is valid
	

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		// hmacSampleSecret is a []byte containing your secret, e.g. []byte("my_secret_key")
		return []byte(os.Getenv("SECRET_KEY")), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		log.Fatal(err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		// Check the expiration date of the cookie
		if float64(time.Now().Unix()) > claims["exp"].(float64) {
			c.JSON(401, gin.H{
				"error": "Token expired",
			})
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		// find the user with the token sub
		var user models.User
		initializers.DB.First(&user, claims["sub"])
		if user.ID ==0{
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		// Attach to the request
		c.Set("user", user)
		// Continue
		c.Next()
		
	} else {
		fmt.Println(err)
		c.AbortWithStatus(http.StatusUnauthorized)
	}


	
}