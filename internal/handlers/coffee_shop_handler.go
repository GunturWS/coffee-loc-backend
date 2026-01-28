package handlers

import (
	"coffee-backend/internal/models"
	"coffee-backend/internal/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CoffeeShopHandler struct {
	service services.CoffeeShopService
}

func NewCoffeeShopHandler(service services.CoffeeShopService) *CoffeeShopHandler {
	return &CoffeeShopHandler{service: service}
}

// CreateCoffeeShop godoc
// @Summary Create a new coffee shop
// @Description Create a new coffee shop with all details
// @Tags coffee-shops
// @Accept json
// @Produce json
// @Param coffeeShop body models.CoffeeShop true "Coffee shop data"
// @Success 201 {object} Response
// @Failure 400 {object} Response
// @Failure 500 {object} Response
// @Router /api/v1/coffee-shops [post]
func (h *CoffeeShopHandler) CreateCoffeeShop(c *gin.Context) {
	var coffeeShop models.CoffeeShop
	
	if err := c.ShouldBindJSON(&coffeeShop); err != nil {
		BadRequestResponse(c, "Invalid request payload")
		return
	}
	
	if err := h.service.CreateCoffeeShop(&coffeeShop); err != nil {
		InternalServerErrorResponse(c, err.Error())
		return
	}
	
	CreatedResponse(c, coffeeShop)
}

// GetCoffeeShop godoc
// @Summary Get coffee shop by ID
// @Description Get detailed information about a coffee shop
// @Tags coffee-shops
// @Accept json
// @Produce json
// @Param id path int true "Coffee Shop ID"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Failure 500 {object} Response
// @Router /api/v1/coffee-shops/{id} [get]
func (h *CoffeeShopHandler) GetCoffeeShop(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		BadRequestResponse(c, "Invalid coffee shop ID")
		return
	}
	
	coffeeShop, err := h.service.GetCoffeeShopByID(uint(id))
	if err != nil {
		NotFoundResponse(c, "Coffee shop not found")
		return
	}
	
	SuccessResponse(c, coffeeShop)
}

// GetAllCoffeeShops godoc
// @Summary Get all coffee shops
// @Description Get list of coffee shops with pagination and filtering
// @Tags coffee-shops
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param featured query bool false "Filter by featured"
// @Param trending query bool false "Filter by trending"
// @Param work_friendly query bool false "Filter by work friendly"
// @Param min_rating query float64 false "Minimum rating"
// @Success 200 {object} Response
// @Failure 500 {object} Response
// @Router /api/v1/coffee-shops [get]
func (h *CoffeeShopHandler) GetAllCoffeeShops(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	filters := make(map[string]interface{})
	
	if featured := c.Query("featured"); featured != "" {
		if featured == "true" {
			filters["featured"] = true
		} else if featured == "false" {
			filters["featured"] = false
		}
	}
	
	if trending := c.Query("trending"); trending != "" {
		if trending == "true" {
			filters["trending"] = true
		} else if trending == "false" {
			filters["trending"] = false
		}
	}
	
	if workFriendly := c.Query("work_friendly"); workFriendly != "" {
		if workFriendly == "true" {
			filters["work_friendly"] = true
		} else if workFriendly == "false" {
			filters["work_friendly"] = false
		}
	}
	
	if minRating := c.Query("min_rating"); minRating != "" {
		if rating, err := strconv.ParseFloat(minRating, 64); err == nil {
			filters["min_rating"] = rating
		}
	}
	
	coffeeShops, total, err := h.service.GetAllCoffeeShops(page, limit, filters)
	if err != nil {
		InternalServerErrorResponse(c, err.Error())
		return
	}
	
	meta := map[string]interface{}{
		"page":       page,
		"limit":      limit,
		"total":      total,
		"totalPages": (total + int64(limit) - 1) / int64(limit),
	}
	
	SuccessResponseWithMeta(c, coffeeShops, meta)
}

// UpdateCoffeeShop godoc
// @Summary Update coffee shop
// @Description Update an existing coffee shop
// @Tags coffee-shops
// @Accept json
// @Produce json
// @Param id path int true "Coffee Shop ID"
// @Param coffeeShop body models.CoffeeShop true "Updated coffee shop data"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Failure 500 {object} Response
// @Router /api/v1/coffee-shops/{id} [put]
func (h *CoffeeShopHandler) UpdateCoffeeShop(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		BadRequestResponse(c, "Invalid coffee shop ID")
		return
	}
	
	var coffeeShop models.CoffeeShop
	if err := c.ShouldBindJSON(&coffeeShop); err != nil {
		BadRequestResponse(c, "Invalid request payload")
		return
	}
	
	if err := h.service.UpdateCoffeeShop(uint(id), &coffeeShop); err != nil {
		InternalServerErrorResponse(c, err.Error())
		return
	}
	
	SuccessResponse(c, gin.H{"message": "Coffee shop updated successfully"})
}

// DeleteCoffeeShop godoc
// @Summary Delete coffee shop
// @Description Delete a coffee shop
// @Tags coffee-shops
// @Accept json
// @Produce json
// @Param id path int true "Coffee Shop ID"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Failure 500 {object} Response
// @Router /api/v1/coffee-shops/{id} [delete]
func (h *CoffeeShopHandler) DeleteCoffeeShop(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		BadRequestResponse(c, "Invalid coffee shop ID")
		return
	}
	
	if err := h.service.DeleteCoffeeShop(uint(id)); err != nil {
		InternalServerErrorResponse(c, err.Error())
		return
	}
	
	SuccessResponse(c, gin.H{"message": "Coffee shop deleted successfully"})
}

// SearchCoffeeShops godoc
// @Summary Search coffee shops
// @Description Search coffee shops by query, location, and amenities
// @Tags coffee-shops
// @Accept json
// @Produce json
// @Param q query string false "Search query"
// @Param lat query float64 false "Latitude"
// @Param lng query float64 false "Longitude"
// @Param radius query float64 false "Search radius in km" default(5)
// @Param amenities query []string false "Amenities" collectionFormat(multi)
// @Success 200 {object} Response
// @Failure 500 {object} Response
// @Router /api/v1/coffee-shops/search [get]
func (h *CoffeeShopHandler) SearchCoffeeShops(c *gin.Context) {
	query := c.Query("q")
	
	var latitude, longitude, radius float64
	latStr := c.Query("lat")
	lngStr := c.Query("lng")
	radiusStr := c.Query("radius")
	
	if latStr != "" && lngStr != "" {
		latitude, _ = strconv.ParseFloat(latStr, 64)
		longitude, _ = strconv.ParseFloat(lngStr, 64)
	}
	
	if radiusStr != "" {
		radius, _ = strconv.ParseFloat(radiusStr, 64)
	} else {
		radius = 5 // default 5km radius
	}
	
	amenities := c.QueryArray("amenities")
	
	coffeeShops, err := h.service.SearchCoffeeShops(query, latitude, longitude, radius, amenities)
	if err != nil {
		InternalServerErrorResponse(c, err.Error())
		return
	}
	
	SuccessResponse(c, coffeeShops)
}

// GetFeaturedCoffeeShops godoc
// @Summary Get featured coffee shops
// @Description Get list of featured coffee shops
// @Tags coffee-shops
// @Accept json
// @Produce json
// @Success 200 {object} Response
// @Failure 500 {object} Response
// @Router /api/v1/coffee-shops/featured [get]
func (h *CoffeeShopHandler) GetFeaturedCoffeeShops(c *gin.Context) {
	coffeeShops, err := h.service.GetFeaturedCoffeeShops()
	if err != nil {
		InternalServerErrorResponse(c, err.Error())
		return
	}
	
	SuccessResponse(c, coffeeShops)
}

// GetTrendingCoffeeShops godoc
// @Summary Get trending coffee shops
// @Description Get list of trending coffee shops
// @Tags coffee-shops
// @Accept json
// @Produce json
// @Success 200 {object} Response
// @Failure 500 {object} Response
// @Router /api/v1/coffee-shops/trending [get]
func (h *CoffeeShopHandler) GetTrendingCoffeeShops(c *gin.Context) {
	coffeeShops, err := h.service.GetTrendingCoffeeShops()
	if err != nil {
		InternalServerErrorResponse(c, err.Error())
		return
	}
	
	SuccessResponse(c, coffeeShops)
}