package main

import (
	"github.com/Stephen10121/goapi/initializers"
	"github.com/Stephen10121/goapi/models"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
}

func main() {
	initializers.DB.AutoMigrate(&models.Post{})
}
