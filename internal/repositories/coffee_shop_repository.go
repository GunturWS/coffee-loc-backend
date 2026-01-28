package repositories

import (
	"coffee-backend/internal/models"
	// "fmt"
	"strings"

	"gorm.io/gorm"
)

type CoffeeShopRepository interface {
	Create(coffeeShop *models.CoffeeShop) error
	FindByID(id uint) (*models.CoffeeShop, error)
	FindAll(page, limit int, filters map[string]interface{}) ([]models.CoffeeShop, int64, error)
	Update(id uint, coffeeShop *models.CoffeeShop) error
	Delete(id uint) error
	Search(query string, latitude, longitude float64, radius float64, amenities []string) ([]models.CoffeeShop, error)
	FindFeatured() ([]models.CoffeeShop, error)
	FindTrending() ([]models.CoffeeShop, error)
}

type coffeeShopRepository struct {
	*BaseRepository
}

func NewCoffeeShopRepository(db *gorm.DB) CoffeeShopRepository {
	return &coffeeShopRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *coffeeShopRepository) Create(coffeeShop *models.CoffeeShop) error {
	return r.db.Create(coffeeShop).Error
}

func (r *coffeeShopRepository) FindByID(id uint) (*models.CoffeeShop, error) {
	var coffeeShop models.CoffeeShop
	err := r.db.Preload("Images").
		Preload("OpeningHours").
		Preload("Amenities").
		Preload("Tags").
		Preload("CoffeeTypes").
		First(&coffeeShop, id).Error
		
	if err != nil {
		return nil, err
	}
	return &coffeeShop, nil
}

func (r *coffeeShopRepository) FindAll(page, limit int, filters map[string]interface{}) ([]models.CoffeeShop, int64, error) {
	var coffeeShops []models.CoffeeShop
	var total int64
	
	query := r.db.Model(&models.CoffeeShop{})
	
	// Apply filters
	for key, value := range filters {
		switch key {
		case "featured":
			if featured, ok := value.(bool); ok {
				query = query.Where("featured = ?", featured)
			}
		case "trending":
			if trending, ok := value.(bool); ok {
				query = query.Where("trending = ?", trending)
			}
		case "work_friendly":
			if workFriendly, ok := value.(bool); ok {
				query = query.Where("work_friendly = ?", workFriendly)
			}
		case "min_rating":
			if minRating, ok := value.(float64); ok {
				query = query.Where("rating >= ?", minRating)
			}
		}
	}
	
	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// Paginate
	offset := (page - 1) * limit
	err := query.
		Preload("Images").
		Preload("OpeningHours").
		Preload("Amenities").
		Preload("Tags").
		Preload("CoffeeTypes").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&coffeeShops).Error
		
	if err != nil {
		return nil, 0, err
	}
	
	return coffeeShops, total, nil
}

func (r *coffeeShopRepository) Update(id uint, coffeeShop *models.CoffeeShop) error {
	return r.db.Model(&models.CoffeeShop{}).Where("id = ?", id).Updates(coffeeShop).Error
}

func (r *coffeeShopRepository) Delete(id uint) error {
	return r.db.Delete(&models.CoffeeShop{}, id).Error
}

func (r *coffeeShopRepository) Search(query string, latitude, longitude float64, radius float64, amenities []string) ([]models.CoffeeShop, error) {
	var coffeeShops []models.CoffeeShop
	
	dbQuery := r.db.Preload("Images").
		Preload("OpeningHours").
		Preload("Amenities").
		Preload("Tags").
		Preload("CoffeeTypes")
	
	// Text search
	if query != "" {
		searchTerm := "%" + strings.ToLower(query) + "%"
		dbQuery = dbQuery.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(address) LIKE ?", 
			searchTerm, searchTerm, searchTerm)
	}
	
	// Location-based search
	if latitude != 0 && longitude != 0 && radius > 0 {
		// Using approximate distance calculation (simplified for PostgreSQL)
		// For production, consider using PostGIS for accurate distance calculations
		dbQuery = dbQuery.Where(
			"(6371 * acos(cos(radians(?)) * cos(radians(latitude)) * cos(radians(longitude) - radians(?)) + sin(radians(?)) * sin(radians(latitude)))) <= ?",
			latitude, longitude, latitude, radius,
		)
	}
	
	// Amenities filter
	if len(amenities) > 0 {
		dbQuery = dbQuery.Joins("JOIN coffee_shop_amenities csa ON coffee_shops.id = csa.coffee_shop_id").
			Joins("JOIN amenities a ON csa.amenity_id = a.id").
			Where("a.name IN ?", amenities).
			Group("coffee_shops.id").
			Having("COUNT(DISTINCT a.name) = ?", len(amenities))
	}
	
	err := dbQuery.Order("rating DESC").Find(&coffeeShops).Error
	return coffeeShops, err
}

func (r *coffeeShopRepository) FindFeatured() ([]models.CoffeeShop, error) {
	var coffeeShops []models.CoffeeShop
	err := r.db.Where("featured = ?", true).
		Preload("Images").
		Preload("OpeningHours").
		Preload("Amenities").
		Preload("Tags").
		Preload("CoffeeTypes").
		Order("rating DESC").
		Limit(10).
		Find(&coffeeShops).Error
		
	return coffeeShops, err
}

func (r *coffeeShopRepository) FindTrending() ([]models.CoffeeShop, error) {
	var coffeeShops []models.CoffeeShop
	err := r.db.Where("trending = ?", true).
		Preload("Images").
		Preload("OpeningHours").
		Preload("Amenities").
		Preload("Tags").
		Preload("CoffeeTypes").
		Order("updated_at DESC").
		Limit(10).
		Find(&coffeeShops).Error
		
	return coffeeShops, err
}