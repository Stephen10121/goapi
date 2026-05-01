package controllers

import (
	"github.com/Stephen10121/goapi/initializers"
	"github.com/Stephen10121/goapi/models"
	"github.com/gin-gonic/gin"
)

func PostsCreate(c *gin.Context) {
	var body struct {
		Body  string `json:"body"`
		Title string `json:"title"`
	}

	c.Bind(&body)

	post := models.Post{Title: body.Title, Body: body.Body}

	result := initializers.DB.Create(&post)

	if result.Error != nil {
		c.Status(400)
		return
	}

	c.JSON(200, gin.H{
		"post": post,
	})
}

func PostsGet(c *gin.Context) {
	var posts []models.Post

	result := initializers.DB.Find(&posts)

	if result.Error != nil {
		c.Status(400)
		return
	}

	c.JSON(200, gin.H{
		"posts": posts,
	})
}

func PostsGetSingle(c *gin.Context) {
	id := c.Param("id")

	var post models.Post
	result := initializers.DB.Find(&post, id)

	if result.Error != nil {
		c.Status(400)
		return
	}

	c.JSON(200, gin.H{
		"post": post,
	})
}

func PostsUpdata(c *gin.Context) {
	id := c.Param("id")

	var body struct {
		Body  string `json:"body"`
		Title string `json:"title"`
	}
	c.Bind(&body)

	var post models.Post
	result := initializers.DB.Find(&post, id)

	if result.Error != nil {
		c.Status(400)
		return
	}

	result = initializers.DB.Model(&post).Updates(models.Post{
		Title: body.Title,
		Body:  body.Body,
	})

	if result.Error != nil {
		c.Status(400)
		return
	}

	c.JSON(200, gin.H{
		"post": post,
	})
}
