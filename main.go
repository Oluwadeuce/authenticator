package main

import (
	// middleware "ginbasics/Middleware"
	routes "ginbasics/Routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	// r.Use(middleware.SimpleLogger())
	routes.SetupRoutes(r)

	r.Run()
}
