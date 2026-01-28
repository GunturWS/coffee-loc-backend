package models

import (
	"time"
	// "gorm.io/gorm"
)

type CoffeeShop struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"type:varchar(255);not null" json:"name"`
	Tagline      string    `gorm:"type:varchar(255)" json:"tagline"`
	Description  string    `gorm:"type:text" json:"description"`
	Rating       float64   `gorm:"type:decimal(3,2);default:0" json:"rating"`
	ReviewCount  int       `gorm:"default:0" json:"reviewCount"`
	Address      string    `gorm:"type:text;not null" json:"address"`
	Latitude     float64   `gorm:"type:decimal(10,8)" json:"latitude"`
	Longitude    float64   `gorm:"type:decimal(11,8)" json:"longitude"`
	Distance     string    `gorm:"type:varchar(50)" json:"distance"`
	OpenUntil    string    `gorm:"type:varchar(10)" json:"openUntil"`
	Image        string    `gorm:"type:varchar(500)" json:"image"`
	Phone        string    `gorm:"type:varchar(20)" json:"phone"`
	Website      string    `gorm:"type:varchar(255)" json:"website"`
	Instagram    string    `gorm:"type:varchar(100)" json:"instagram"`
	PriceRange   string    `gorm:"type:varchar(10)" json:"priceRange"`
	Featured     bool      `gorm:"default:false" json:"featured"`
	Trending     bool      `gorm:"default:false" json:"trending"`
	WorkFriendly bool      `gorm:"default:false" json:"workFriendly"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
	
	// Relations
	Images      []CoffeeShopImage `gorm:"foreignKey:CoffeeShopID" json:"images"`
	OpeningHours []OpeningHours   `gorm:"foreignKey:CoffeeShopID" json:"openingHours"`
	Amenities   []Amenity         `gorm:"many2many:coffee_shop_amenities;" json:"amenities"`
	Tags        []Tag             `gorm:"many2many:coffee_shop_tags;" json:"tags"`
	CoffeeTypes []CoffeeType      `gorm:"many2many:coffee_shop_coffee_types;" json:"coffeeTypes"`
}

type CoffeeShopImage struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	CoffeeShopID uint      `json:"coffeeShopId"`
	ImageURL     string    `gorm:"type:varchar(500);not null" json:"imageUrl"`
	DisplayOrder int       `gorm:"default:0" json:"displayOrder"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"createdAt"`
}

type OpeningHours struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	CoffeeShopID uint   `json:"coffeeShopId"`
	DayOfWeek    string `gorm:"type:varchar(20);not null" json:"dayOfWeek"`
	OpenTime     string `gorm:"type:varchar(10)" json:"openTime"`
	CloseTime    string `gorm:"type:varchar(10)" json:"closeTime"`
}

type Amenity struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"type:varchar(50);unique;not null" json:"name"`
	Icon string `gorm:"type:varchar(100)" json:"icon"`
}

type Tag struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"type:varchar(50);unique;not null" json:"name"`
}

type CoffeeType struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"type:varchar(50);unique;not null" json:"name"`
}