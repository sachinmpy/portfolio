package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// TODO: Make one relative path handler

const (
	TEMPLATE_DIR string = "../templates" // relative path
)

func main() {
	router := gin.Default()
	router.Use()

	// Loading Templates
	router.LoadHTMLFiles(
		TEMPLATE_DIR + "/homepage.html",
	)

	// Static Files

	// Routing Paths
	router.GET("/ping", ping)
	router.GET("/", homePage)

	// Run
	router.Run()
}

// ------------------------------------//
// GIN FUNCTIONS
// ------------------------------------//

func ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong :3",
	})
}

func homePage(c *gin.Context) {
	c.HTML(http.StatusOK, "homepage.html", gin.H{"title": "Sachin M."})
}

// func projects(c *gin.Context)
// func robots(c *gin.Context)
// func companies(c *gin.Context)
