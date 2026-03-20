package middleware

import "github.com/gin-gonic/gin"



func SimpleLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		println("Request Received")

		c.Next()

		println("Response sent")
	}
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")

		if token == "" {
			c.JSON(401, gin.H{
				"error": "Unauthorized",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func MissingHeader() gin.HandlerFunc {
	return func(c *gin.Context) {
		heads := c.GetHeader("X-App-Name")

		if heads != "gin-basics" {
			c.JSON(403, gin.H{
				"error": "Forbidden",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
