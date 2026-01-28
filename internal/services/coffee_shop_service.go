package services

import (
	"coffee-backend/internal/models"
	"coffee-backend/internal/repositories"
	"errors"
)

type CoffeeShopService interface {
	CreateCoffeeShop(coffeeShop *models.CoffeeShop) error
	GetCoffeeShopByID(id uint) (*models.CoffeeShop, error)
	GetAllCoffeeShops(page, limit int, filters map[string]interface{}) ([]models.CoffeeShop, int64, error)
	UpdateCoffeeShop(id uint, coffeeShop *models.CoffeeShop) error
	DeleteCoffeeShop(id uint) error
	SearchCoffeeShops(query string, latitude, longitude float64, radius float64, amenities []string) ([]models.CoffeeShop, error)
	GetFeaturedCoffeeShops() ([]models.CoffeeShop, error)
	GetTrendingCoffeeShops() ([]models.CoffeeShop, error)
}

type coffeeShopService struct {
	repo repositories.CoffeeShopRepository
}

func NewCoffeeShopService(repo repositories.CoffeeShopRepository) CoffeeShopService {
	return &coffeeShopService{repo: repo}
}

func (s *coffeeShopService) CreateCoffeeShop(coffeeShop *models.CoffeeShop) error {
	// Validation
	if coffeeShop.Name == "" {
		return errors.New("coffee shop name is required")
	}
	if coffeeShop.Address == "" {
		return errors.New("address is required")
	}
	
	return s.repo.Create(coffeeShop)
}

func (s *coffeeShopService) GetCoffeeShopByID(id uint) (*models.CoffeeShop, error) {
	if id == 0 {
		return nil, errors.New("invalid coffee shop ID")
	}
	
	return s.repo.FindByID(id)
}

func (s *coffeeShopService) GetAllCoffeeShops(page, limit int, filters map[string]interface{}) ([]models.CoffeeShop, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	
	return s.repo.FindAll(page, limit, filters)
}

func (s *coffeeShopService) UpdateCoffeeShop(id uint, coffeeShop *models.CoffeeShop) error {
	if id == 0 {
		return errors.New("invalid coffee shop ID")
	}
	
	// Check if exists
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("coffee shop not found")
	}
	
	coffeeShop.ID = existing.ID
	return s.repo.Update(id, coffeeShop)
}

func (s *coffeeShopService) DeleteCoffeeShop(id uint) error {
	if id == 0 {
		return errors.New("invalid coffee shop ID")
	}
	
	return s.repo.Delete(id)
}

func (s *coffeeShopService) SearchCoffeeShops(query string, latitude, longitude float64, radius float64, amenities []string) ([]models.CoffeeShop, error) {
	return s.repo.Search(query, latitude, longitude, radius, amenities)
}

func (s *coffeeShopService) GetFeaturedCoffeeShops() ([]models.CoffeeShop, error) {
	return s.repo.FindFeatured()
}

func (s *coffeeShopService) GetTrendingCoffeeShops() ([]models.CoffeeShop, error) {
	return s.repo.FindTrending()
}