package handlers

import (
	models "ginbasics/Models"

	"github.com/gin-gonic/gin"
)



func Users(c *gin.Context) {
	users := []models.User{
		{ID: 1, Username: "Gbemisola", Email: "gbemi@gmail.com"},
		{ID: 2, Username: "Boluwatife", Email: "bolexido@gmail.com"},
		{ID: 3, Username: "Ameera", Email: "ameera@gmail.com"},
	}

	c.JSON(200, users)
}

func Register(c *gin.Context) {
	var reg models.RegisterUser

	if err := c.ShouldBindJSON(&reg); err != nil {
		c.JSON(400, gin.H{"error": "invalid JSON"})
		return
	}
	c.JSON(200, gin.H{
		"status": "registered",
		"email":  reg.Email,
	})

}

func UserId(c *gin.Context) {
	id := c.Param("id")

	c.JSON(200, gin.H{
		"user_id": id,
	})
}

func Errors(c *gin.Context) {
	c.JSON(400, gin.H{
		"status": "error",
		"data":   "Invalid request",
	})
}

func Login(c *gin.Context) {
	var login models.LoginRequest

	if err := c.ShouldBindJSON(&login); err != nil {
		c.JSON(400, gin.H{"error": "invalid JSON"})
		return
	}

	if login.Username == "admin" && login.Password == "password" {
		c.JSON(200, gin.H{
			"message": "Login successful",
			"token":   "valid-token-12345",
		})
	} else {
		c.JSON(401, gin.H{"error": "invalid login"})
	}
}