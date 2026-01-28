#!/bin/bash

# Script untuk menjalankan migration
# Usage: ./scripts/migrate.sh [up|down|create]

set -e

MIGRATION_DIR="internal/database/migrations"
DB_NAME="coffee_shop_finder"
DB_USER="postgres"
DB_PASSWORD="969696"
DB_HOST="localhost"
DB_PORT="5432"

case "$1" in
    "up")
        echo "Running migrations up..."
        PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f $MIGRATION_DIR/001_create_tables.up.sql
        ;;
    "down")
        echo "Running migrations down..."
        PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f $MIGRATION_DIR/001_create_tables.down.sql
        ;;
    "create")
        echo "Creating migration files..."
        timestamp=$(date +%Y%m%d%H%M%S)
        read -p "Enter migration name: " name
        migration_name="${timestamp}_${name}"
        
        up_file="$MIGRATION_DIR/${migration_name}.up.sql"
        down_file="$MIGRATION_DIR/${migration_name}.down.sql"
        
        touch $up_file
        touch $down_file
        
        echo "Created migration files:"
        echo "  - $up_file"
        echo "  - $down_file"
        ;;
    *)
        echo "Usage: $0 [up|down|create]"
        exit 1
        ;;
esac