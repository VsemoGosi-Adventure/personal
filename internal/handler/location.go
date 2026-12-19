package handler

import (
	"math"
	"net/http"
	"strconv"

	"github.com/VsemoGosi-Adventure/personal/internal/middleware"
	"github.com/gin-gonic/gin"
)

func validCoordinate(value, maximum float64) bool {
	return !math.IsNaN(value) && value >= -maximum && value <= maximum
}

func (h profileHandler) setLocation(c *gin.Context) {
	var location struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
	}
	if !decodeJSON(c, &location) {
		return
	}
	if location.Latitude == nil || location.Longitude == nil ||
		!validCoordinate(*location.Latitude, 90) || !validCoordinate(*location.Longitude, 180) {
		writeError(c, http.StatusBadRequest, "invalid_coordinates", "valid latitude and longitude are required")
		return
	}
	if err := h.service.SetLocation(c.Request.Context(), middleware.UserID(c), *location.Latitude, *location.Longitude); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h profileHandler) clearLocation(c *gin.Context) {
	if err := h.service.ClearLocation(c.Request.Context(), middleware.UserID(c)); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h profileHandler) nearbyProfiles(c *gin.Context) {
	latitude, latErr := strconv.ParseFloat(c.Query("lat"), 64)
	longitude, lngErr := strconv.ParseFloat(c.Query("lng"), 64)
	radius, radiusErr := strconv.ParseFloat(c.Query("radius"), 64)
	if latErr != nil || lngErr != nil || radiusErr != nil || !validCoordinate(latitude, 90) ||
		!validCoordinate(longitude, 180) || math.IsNaN(radius) || radius < 100 || radius > 10000 {
		writeError(c, http.StatusBadRequest, "invalid_query", "valid coordinates and radius are required")
		return
	}
	ids, err := h.service.NearbyProfiles(c.Request.Context(), latitude, longitude, radius, c.QueryArray("interest"))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, ids)
}
