package api

import (
	"net/http"
	"encoding/json"
	"weatherdojo/src/db"

	"github.com/gin-gonic/gin"
)

func Listen(port string) {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to Weather Dojo!",
			"status":  "success",
		})
	})

	r.GET("/weather/data", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "TODO",
			"status":  "success",
		})
	})

	r.GET("/weather/summarize", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "TODO",
			"status":  "success",
		})
	})

	r.GET("/batches/", func(c *gin.Context) {
		runtimes, err := db.GetAllRuntimes()
		if err != nil {
			c.JSON(500, gin.H{
				"message": "Error fetching runtimes",
				"status":  "error",
			})
		}

		jsonBytes, err := json.Marshal(runtimes)
		c.JSON(http.StatusOK, jsonBytes)
	})

	r.Run(":" + port)
}

