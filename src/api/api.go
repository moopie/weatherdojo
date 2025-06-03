package api

import (
	"strconv"
	"net/http"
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
		lan := c.Query("lan")
		lat := c.Query("lat")
		latf, err := strconv.ParseFloat(lat, 64)
		lanf, err2 := strconv.ParseFloat(lan, 64)

		if err != nil || err2 != nil {
			c.JSON(400, gin.H{
				"message": "Invalid latitude or longitude format",
				"status":  "error",
			})
			return
		}

		data, err := db.GetWeatherData(lanf, latf)
		if err != nil {
			c.JSON(500, gin.H{
				"message": "Error fetching weather data",
				"status":  "error",
			})
			return
		}
		c.JSON(200, data)
	})

	r.GET("/weather/summarize", func(c *gin.Context) {
		lan := c.Query("lan")
		lat := c.Query("lat")
		latf, err := strconv.ParseFloat(lat, 64)
		lanf, err2 := strconv.ParseFloat(lan, 64)

		if err != nil || err2 != nil {
			c.JSON(400, gin.H{
				"message": "Invalid latitude or longitude format",
				"status":  "error",
			})
			return
		}

		data, err := db.GetWeatherSummary(lanf, latf)
		if err != nil {
			c.JSON(500, gin.H{
				"message": "Error fetching weather summary",
				"status":  "error",
			})
			return
		}
		c.JSON(200, data)
	})

	r.GET("/batches/", func(c *gin.Context) {
		runtimes, err := db.GetAllRuntimes()
		if err != nil {
			c.JSON(500, gin.H{
				"message": "Error fetching runtimes",
				"status":  "error",
			})
		}

		c.JSON(http.StatusOK, runtimes)
	})

	r.Run(":" + port)
}

