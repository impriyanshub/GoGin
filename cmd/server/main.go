package main

import (
	"fmt"
	"log"
	"net/http"

	"path/filepath"

	"github.com/gin-gonic/gin"
)

func getting(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"method": "GET"})
}

func posting(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"method": "POST"})
}

func putting(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"method": "PUT"})
}

func deleting(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"method": "DELETE"})
}

func patching(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"method": "PATCH"})
}

func head(c *gin.Context) {
	c.Status(http.StatusOK)
}

func options(c *gin.Context) {
	c.Status(http.StatusOK)
}

func main() {

	router := gin.Default()

	/////////////////
	// Tutorial 1
	/////////////////
	router.GET("/ping", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	/////////////////
	// Tutorial 2
	/////////////////
	router.GET("/someGet", getting)
	router.POST("/somePost", posting)
	router.PUT("/somePut", putting)
	router.DELETE("/someDelete", deleting)
	router.PATCH("/somePatch", patching)
	router.HEAD("/someHead", head)
	router.OPTIONS("/someOptions", options)

	/////////////////
	// Tutorial 3
	/////////////////

	// This handler will match /user/john but will not match /user/ or /user
	router.GET("/user/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.String(http.StatusOK, "Hello %s", name)
	})

	// However, this one will match /user/john/ and also /user/john/send
	// If no other routers match /user/john, it will redirect to /user/john/
	router.GET("/user/:name/*action", func(c *gin.Context) {
		name := c.Param("name")
		action := c.Param("action")
		message := name + " is " + action
		c.String(http.StatusOK, message)
	})

	/////////////////
	// Tutorial 4
	/////////////////

	router.GET("/welcome", func(c *gin.Context) {

		name := c.DefaultQuery("firstname", "John")
		lastname := c.Query("lastname")

		c.String(http.StatusOK, "Hello %s %s", name, lastname)
	})

	//////////////////
	// Tutorial 5
	//////////////////
	router.POST("/form_post", func(c *gin.Context) {

		message := c.PostForm("message")

		nick := c.DefaultPostForm("nick", "anonymous")

		c.JSON(200, gin.H{
			"status":  "posted",
			"message": message,
			"nick":    nick,
		})

		//////////////
		// Tutorial 6
		//////////////

		router.POST("/post", func(c *gin.Context) {

			ids := c.QueryMap("ids")
			names := c.PostFormMap("names")

			fmt.Printf("%v, %v", ids, names)

			c.JSON(200, gin.H{
				"ids":   ids,
				"names": names,
			})
		})

		//////////////
		// Tutorial 7
		//////////////

		// set a lower memory limit for multipart forms, default is 32 MiB
		router.MaxMultipartMemory = 8 << 20 // 8 MiB

		router.POST("/upload", func(c *gin.Context) {

			// single file
			file, err := c.FormFile("file")

			if err != nil {

				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

				return
			}

			log.Printf("%v\n", file.Filename)

			// Upload file to specific destination
			dst := filepath.Join("./files/", file.Filename)

			c.SaveUploadedFile(file, dst)

			c.String(http.StatusOK, fmt.Sprintf("'%s' uploaded!", file.Filename))

		})

		//////////////
		// Tutorial 8
		//////////////
	})

	router.Run() // listen to localhost:8080 by default
}
