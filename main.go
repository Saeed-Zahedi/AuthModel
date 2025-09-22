package main

import (
	"example/jwtProject/Initializers"
	"example/jwtProject/contorollers"
	"example/jwtProject/middleware"

	"github.com/gin-gonic/gin"
)

func init() {
	Initializers.LoadEnvVariables()
	Initializers.ConncetToDB()
	Initializers.SyncDatabase()
}

func main() {

	r := gin.Default()

	r.POST("/singup", contorollers.Signup)
	r.POST("/login", contorollers.Login)
	r.GET("/validate", middleware.RequireAuthentication, contorollers.Validate)
	r.Run()
}
