package main

import (
	"github.com/Stephen10121/goapi/controllers"
	"github.com/Stephen10121/goapi/initializers"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
}

func main() {
	r := gin.Default()

	r.POST("/posts", controllers.PostsCreate)
	r.GET("/posts", controllers.PostsGet)
	r.GET("/posts/:id", controllers.PostsGetSingle)
	r.PUT("/posts/:id", controllers.PostsUpdata)

	r.Run()
}
