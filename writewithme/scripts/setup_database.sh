#!/bin/bash
# Database Setup Script for WriteWithMe

echo "==================================="
echo "WriteWithMe Database Setup"
echo "==================================="
echo ""

# Check if PostgreSQL is installed
if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed or not in PATH"
    echo ""
    echo "Please install PostgreSQL first:"
    echo "  Windows: https://www.postgresql.org/download/windows/"
    echo "  Ubuntu:  sudo apt-get install postgresql"
    echo "  macOS:   brew install postgresql"
    exit 1
fi

echo "✓ PostgreSQL found"
psql --version
echo ""

# Get database details
read -p "Enter PostgreSQL admin username (default: postgres): " PG_ADMIN
PG_ADMIN=${PG_ADMIN:-postgres}

echo ""
echo "Creating database and user..."
echo ""

# Create database script
cat > /tmp/setup_db.sql << 'EOF'
-- Create database
DROP DATABASE IF EXISTS writewithme;
CREATE DATABASE writewithme;

-- Create user
DROP USER IF EXISTS writewithme_user;
CREATE USER writewithme_user WITH ENCRYPTED PASSWORD 'abcd1234';

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE writewithme TO writewithme_user;

-- Connect to database
\c writewithme

-- Grant schema privileges
GRANT ALL ON SCHEMA public TO writewithme_user;
EOF

# Execute setup script
psql -U $PG_ADMIN -f /tmp/setup_db.sql

if [ $? -eq 0 ]; then
    echo ""
    echo "✓ Database and user created successfully"
    echo ""
    
    # Run schema
    echo "Running database schema..."
    psql -U writewithme_user -d writewithme -f scripts/schema.sql
    
    if [ $? -eq 0 ]; then
        echo ""
        echo "✓ Schema created successfully"
        echo ""
        echo "==================================="
        echo "✓ Database setup complete!"
        echo "==================================="
        echo ""
        echo "Database details:"
        echo "  Host:     localhost"
        echo "  Port:     5432"
        echo "  Database: writewithme"
        echo "  User:     writewithme_user"
        echo "  Password: abcd1234"
        echo ""
        echo "⚠️  IMPORTANT: Change the password in production!"
        echo ""
        echo "Next steps:"
        echo "  1. Update config/config.json with database settings"
        echo "  2. Run: go get github.com/lib/pq"
        echo "  3. Run: go mod tidy"
        echo "  4. Start the application: cd cmd && go run ."
    else
        echo ""
        echo "❌ Failed to create schema"
        exit 1
    fi
else
    echo ""
    echo "❌ Failed to create database"
    exit 1
fi

# Cleanup
rm -f /tmp/setup_db.sql
