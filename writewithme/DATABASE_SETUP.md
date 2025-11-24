# Database Setup Guide

## Step-by-Step Instructions to Connect PostgreSQL

### 1. Install PostgreSQL Database Driver

Add the PostgreSQL driver to your project:

```bash
cd /d/Learn/WriteMe/writewithme
go get github.com/lib/pq
go mod tidy
```

### 2. Install PostgreSQL Database

**On Windows:**
- Download from: https://www.postgresql.org/download/windows/
- Run the installer and remember your password
- Default port: 5432

**On Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install postgresql postgresql-contrib
```

**On macOS:**
```bash
brew install postgresql
brew services start postgresql
```

### 3. Create Database

Open PostgreSQL command line (psql):

**On Windows:**
- Open "SQL Shell (psql)" from Start Menu

**On Linux/Mac:**
```bash
sudo -u postgres psql
```

Then run these commands:
```sql
-- Create database
CREATE DATABASE writewithme;

-- Create user
CREATE USER writewithme_user WITH ENCRYPTED PASSWORD 'your_secure_password';

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE writewithme TO writewithme_user;

-- Connect to the database
\c writewithme

-- Grant schema privileges
GRANT ALL ON SCHEMA public TO writewithme_user;

-- Exit
\q
```

### 4. Run Database Schema

Navigate to your project and run the schema:

```bash
cd /d/Learn/WriteMe/writewithme

# Run the schema file
psql -U writewithme_user -d writewithme -f scripts/schema.sql
# Enter password when prompted
```

### 5. Update Configuration File

Edit `config/config.json` and add database configuration:

```json
{
  "version": "1.0.0",
  "service_name": "writewithme",
  "server_port": "8080",
  "is_production": false,
  "logging": {
    "level": -1,
    "path": "logs/app.log",
    "max_size_mb": 10
  },
  "database": {
    "host": "localhost",
    "port": 5432,
    "name": "writewithme",
    "user": "writewithme_user",
    "password": "your_secure_password",
    "ssl_mode": "disable",
    "max_open_conns": 25,
    "max_idle_conns": 5,
    "conn_max_lifetime_minutes": 5
  }
}
```

### 6. File Changes Required

I'll create the following files for you:
1. `pkg/database.go` - Database connection and initialization
2. `pkg/repository.go` - Database operations for users
3. Update `pkg/config.go` - Add database config
4. Update `pkg/models.go` - Add database-backed user model
5. Update `pkg/service.go` - Initialize database connection
6. Update handlers to use database instead of in-memory storage

### 7. Testing Database Connection

After all files are updated, test the connection:

```bash
cd cmd
go run .
```

You should see logs indicating:
- "Database connected successfully"
- "starting server on :8080"

### 8. Verify Database Setup

Connect to PostgreSQL and verify:

```bash
psql -U writewithme_user -d writewithme

# List tables
\dt

# Check users table
SELECT * FROM users;

# Exit
\q
```

---

## Quick Reference Commands

### PostgreSQL Commands
```bash
# Start PostgreSQL (Linux/Mac)
sudo service postgresql start

# Start PostgreSQL (Windows)
# Use Services app or pg_ctl

# Connect to database
psql -U writewithme_user -d writewithme

# List databases
\l

# List tables
\dt

# Describe table structure
\d users

# Exit psql
\q
```

### Common Issues

**Issue 1: "psql: command not found"**
- Add PostgreSQL to your PATH environment variable
- Windows: `C:\Program Files\PostgreSQL\16\bin`

**Issue 2: "FATAL: password authentication failed"**
- Reset password: `ALTER USER writewithme_user PASSWORD 'new_password';`

**Issue 3: "could not connect to server"**
- Check if PostgreSQL is running
- Verify port 5432 is not blocked
- Check `pg_hba.conf` allows local connections

**Issue 4: "relation does not exist"**
- Make sure you ran the schema.sql file
- Verify you're connected to the correct database

---

## Ready?

Once you confirm PostgreSQL is installed and the database is created, let me know and I'll update all the code files to integrate database support!
