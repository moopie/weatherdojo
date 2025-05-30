package api

import "github.com/gin-gonic/gin"

func listen(port string) {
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
		c.JSON(200, gin.H{
			"message": "TODO",
			"status":  "success",
		})
	})

	r.Run(":" + port)
}

