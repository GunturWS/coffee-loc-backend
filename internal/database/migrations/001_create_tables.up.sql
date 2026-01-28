-- Tabel coffee_shops
CREATE TABLE IF NOT EXISTS coffee_shops (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    tagline VARCHAR(255),
    description TEXT,
    rating DECIMAL(3,2) DEFAULT 0,
    review_count INTEGER DEFAULT 0,
    address TEXT NOT NULL,
    latitude DECIMAL(10,8),
    longitude DECIMAL(11,8),
    distance VARCHAR(50),
    open_until VARCHAR(10),
    image VARCHAR(500),
    phone VARCHAR(20),
    website VARCHAR(255),
    instagram VARCHAR(100),
    price_range VARCHAR(10),
    featured BOOLEAN DEFAULT false,
    trending BOOLEAN DEFAULT false,
    work_friendly BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Tabel coffee_shop_images
CREATE TABLE IF NOT EXISTS coffee_shop_images (
    id SERIAL PRIMARY KEY,
    coffee_shop_id INTEGER REFERENCES coffee_shops(id) ON DELETE CASCADE,
    image_url VARCHAR(500) NOT NULL,
    display_order INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Tabel opening_hours
CREATE TABLE IF NOT EXISTS opening_hours (
    id SERIAL PRIMARY KEY,
    coffee_shop_id INTEGER REFERENCES coffee_shops(id) ON DELETE CASCADE,
    day_of_week VARCHAR(20) NOT NULL,
    open_time VARCHAR(10),
    close_time VARCHAR(10),
    UNIQUE(coffee_shop_id, day_of_week)
);

-- Tabel amenities
CREATE TABLE IF NOT EXISTS amenities (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    icon VARCHAR(100)
);

INSERT INTO amenities (name, icon) VALUES 
('wifi', 'wifi'),
('outlet', 'power'),
('parking', 'parking'),
('ac', 'snowflake'),
('quiet', 'volume-off'),
('workspace', 'desktop'),
('toilet', 'toilet');

-- Tabel coffee_shop_amenities
CREATE TABLE IF NOT EXISTS coffee_shop_amenities (
    coffee_shop_id INTEGER REFERENCES coffee_shops(id) ON DELETE CASCADE,
    amenity_id INTEGER REFERENCES amenities(id) ON DELETE CASCADE,
    PRIMARY KEY (coffee_shop_id, amenity_id)
);

-- Tabel tags
CREATE TABLE IF NOT EXISTS tags (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL
);

-- Tabel coffee_shop_tags
CREATE TABLE IF NOT EXISTS coffee_shop_tags (
    coffee_shop_id INTEGER REFERENCES coffee_shops(id) ON DELETE CASCADE,
    tag_id INTEGER REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (coffee_shop_id, tag_id)
);

-- Tabel coffee_types
CREATE TABLE IF NOT EXISTS coffee_types (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL
);

-- Tabel coffee_shop_coffee_types
CREATE TABLE IF NOT EXISTS coffee_shop_coffee_types (
    coffee_shop_id INTEGER REFERENCES coffee_shops(id) ON DELETE CASCADE,
    coffee_type_id INTEGER REFERENCES coffee_types(id) ON DELETE CASCADE,
    PRIMARY KEY (coffee_shop_id, coffee_type_id)
);

-- Index untuk performa
CREATE INDEX IF NOT EXISTS idx_coffee_shops_location ON coffee_shops(latitude, longitude);
CREATE INDEX IF NOT EXISTS idx_coffee_shops_rating ON coffee_shops(rating DESC);
CREATE INDEX IF NOT EXISTS idx_coffee_shops_featured ON coffee_shops(featured) WHERE featured = true;
CREATE INDEX IF NOT EXISTS idx_coffee_shops_trending ON coffee_shops(trending) WHERE trending = true;
CREATE INDEX IF NOT EXISTS idx_coffee_shop_images_coffee_shop_id ON coffee_shop_images(coffee_shop_id);
CREATE INDEX IF NOT EXISTS idx_opening_hours_coffee_shop_id ON opening_hours(coffee_shop_id);