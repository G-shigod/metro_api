package handlers

import (
	"net/http"
	"strings"

	"github.com/G-shigod/metro_api/internal/models"
	"github.com/G-shigod/metro_api/internal/scrapper"

	"github.com/gin-gonic/gin"
)

func RequestInfo(c *gin.Context) {

	station := c.Param("name")
	if station == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "station name is required",
		})
		return
	}

	stations, err := scrapper.CollyLauncher()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch schedule",
		})
		return
	}
	for _, s := range stations {
		if strings.EqualFold(s.Station, station) {
			c.JSON(http.StatusOK, models.Response(s))
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{
		"error": "station not found",
	})
}
