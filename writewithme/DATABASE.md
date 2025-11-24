# Database Schema Documentation

## Overview
This document describes the PostgreSQL database schema for WriteWithMe, a collaborative writing platform.

## Entity Relationship Diagram

```
Users (1) ──── (N) Documents (owner)
Users (N) ──── (N) Documents (via document_collaborators)
Users (1) ──── (N) Comments
Users (1) ──── (N) Sessions
Users (1) ──── (N) Writing Rooms (owner)
Users (N) ──── (N) Writing Rooms (via room_participants)
Users (N) ──── (N) Users (via user_followers)
Users (N) ──── (N) Documents (via document_likes)

Documents (1) ──── (N) Document Versions
Documents (1) ──── (N) Comments
Documents (N) ──── (N) Tags (via document_tags)
Documents (1) ──── (1) Writing Rooms (optional)
```

## Core Tables

### 1. **users**
Stores user account information.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| username | VARCHAR(50) | Unique username |
| email | VARCHAR(255) | Unique email address |
| password_hash | VARCHAR(255) | Bcrypt hashed password |
| full_name | VARCHAR(255) | User's full name |
| bio | TEXT | User biography |
| avatar_url | VARCHAR(512) | Profile picture URL |
| is_active | BOOLEAN | Account active status |
| is_verified | BOOLEAN | Email verification status |
| created_at | TIMESTAMP | Account creation time |
| updated_at | TIMESTAMP | Last update time |
| last_login_at | TIMESTAMP | Last login time |

**Indexes:**
- `idx_users_username` on username
- `idx_users_email` on email

---

### 2. **documents**
Main writing documents that can be shared and collaborated on.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| title | VARCHAR(255) | Document title |
| description | TEXT | Document description |
| content | TEXT | Document content (Markdown/HTML) |
| owner_id | UUID | FK to users(id) |
| is_public | BOOLEAN | Public visibility |
| is_locked | BOOLEAN | Prevents editing |
| version | INTEGER | Current version number |
| created_at | TIMESTAMP | Creation time |
| updated_at | TIMESTAMP | Last update time |

**Indexes:**
- `idx_documents_owner` on owner_id
- `idx_documents_created` on created_at (DESC)
- `idx_documents_updated` on updated_at (DESC)
- `idx_documents_public` on is_public (partial index)

---

### 3. **document_collaborators**
Defines who can access and edit documents.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| document_id | UUID | FK to documents(id) |
| user_id | UUID | FK to users(id) |
| permission | VARCHAR(20) | viewer, editor, admin |
| invited_by | UUID | FK to users(id) |
| joined_at | TIMESTAMP | When user joined |

**Permissions:**
- `viewer`: Can read only
- `editor`: Can read and edit
- `admin`: Can manage collaborators

**Indexes:**
- `idx_collaborators_document` on document_id
- `idx_collaborators_user` on user_id

---

### 4. **document_versions**
Version history for documents.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| document_id | UUID | FK to documents(id) |
| version_number | INTEGER | Version number |
| content | TEXT | Content snapshot |
| changed_by | UUID | FK to users(id) |
| change_summary | VARCHAR(500) | Description of changes |
| created_at | TIMESTAMP | Version creation time |

**Indexes:**
- `idx_versions_document` on (document_id, version_number DESC)

---

### 5. **comments**
Comments on documents with support for threading.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| document_id | UUID | FK to documents(id) |
| user_id | UUID | FK to users(id) |
| parent_id | UUID | FK to comments(id) for replies |
| content | TEXT | Comment text |
| position_start | INTEGER | Start position in document |
| position_end | INTEGER | End position in document |
| is_resolved | BOOLEAN | Resolution status |
| created_at | TIMESTAMP | Creation time |
| updated_at | TIMESTAMP | Last update time |

**Indexes:**
- `idx_comments_document` on document_id
- `idx_comments_user` on user_id
- `idx_comments_created` on created_at (DESC)

---

### 6. **sessions**
User session management for authentication.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| user_id | UUID | FK to users(id) |
| token | VARCHAR(255) | Unique session token |
| ip_address | INET | User's IP address |
| user_agent | TEXT | Browser user agent |
| expires_at | TIMESTAMP | Session expiration |
| created_at | TIMESTAMP | Session creation time |

**Indexes:**
- `idx_sessions_user` on user_id
- `idx_sessions_token` on token
- `idx_sessions_expires` on expires_at

---

### 7. **writing_rooms**
Real-time collaboration spaces.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| name | VARCHAR(255) | Room name |
| description | TEXT | Room description |
| document_id | UUID | FK to documents(id) |
| owner_id | UUID | FK to users(id) |
| max_participants | INTEGER | Maximum users allowed |
| is_active | BOOLEAN | Room status |
| created_at | TIMESTAMP | Creation time |
| closed_at | TIMESTAMP | Close time |

**Indexes:**
- `idx_rooms_owner` on owner_id
- `idx_rooms_active` on is_active (partial index)

---

### 8. **room_participants**
Tracks who is in each writing room.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| room_id | UUID | FK to writing_rooms(id) |
| user_id | UUID | FK to users(id) |
| joined_at | TIMESTAMP | Join time |
| left_at | TIMESTAMP | Leave time |
| is_active | BOOLEAN | Currently in room |

---

## Supporting Tables

### 9. **tags**
Tags for categorizing documents.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| name | VARCHAR(50) | Unique tag name |
| created_at | TIMESTAMP | Creation time |

---

### 10. **document_tags**
Many-to-many relationship between documents and tags.

| Column | Type | Description |
|--------|------|-------------|
| document_id | UUID | FK to documents(id) |
| tag_id | UUID | FK to tags(id) |

---

### 11. **notifications**
User notifications system.

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| user_id | UUID | FK to users(id) |
| type | VARCHAR(50) | Notification type |
| title | VARCHAR(255) | Notification title |
| message | TEXT | Notification message |
| link | VARCHAR(512) | Related URL |
| is_read | BOOLEAN | Read status |
| created_at | TIMESTAMP | Creation time |

**Notification Types:**
- `comment`: New comment on document
- `invite`: Collaboration invite
- `mention`: User mentioned
- `like`: Document liked
- `follow`: New follower

**Indexes:**
- `idx_notifications_user` on (user_id, is_read)
- `idx_notifications_created` on created_at (DESC)

---

### 12. **user_followers**
Social following system.

| Column | Type | Description |
|--------|------|-------------|
| follower_id | UUID | FK to users(id) - who follows |
| following_id | UUID | FK to users(id) - being followed |
| created_at | TIMESTAMP | Follow time |

**Constraint:** Users cannot follow themselves.

---

### 13. **document_likes**
Document likes/favorites.

| Column | Type | Description |
|--------|------|-------------|
| user_id | UUID | FK to users(id) |
| document_id | UUID | FK to documents(id) |
| created_at | TIMESTAMP | Like time |

---

## Database Functions

### update_updated_at_column()
Automatically updates the `updated_at` column when a row is modified.

Applied to:
- users
- documents
- comments

### cleanup_expired_sessions()
Removes expired sessions from the database. Should be called periodically (e.g., via cron job).

---

## Setup Instructions

### 1. Install PostgreSQL
```bash
# On Ubuntu/Debian
sudo apt-get install postgresql postgresql-contrib

# On macOS (with Homebrew)
brew install postgresql
```

### 2. Create Database
```bash
# Switch to postgres user
sudo -u postgres psql

# In PostgreSQL shell
CREATE DATABASE writewithme;
CREATE USER writewithme_user WITH ENCRYPTED PASSWORD 'your_password';
GRANT ALL PRIVILEGES ON DATABASE writewithme TO writewithme_user;
\q
```

### 3. Run Schema
```bash
psql -U writewithme_user -d writewithme -f scripts/schema.sql
```

### 4. Update Configuration
Add to `config/config.json`:
```json
{
  "database": {
    "host": "localhost",
    "port": 5432,
    "name": "writewithme",
    "user": "writewithme_user",
    "password": "your_password",
    "ssl_mode": "disable",
    "max_open_conns": 25,
    "max_idle_conns": 5
  }
}
```

---

## Migration Strategy

For future schema changes, use a migration tool like:
- **golang-migrate** (recommended)
- **goose**
- **sql-migrate**

Example migration file naming:
```
001_create_users.up.sql
001_create_users.down.sql
002_add_document_versions.up.sql
002_add_document_versions.down.sql
```

---

## Security Considerations

1. **Password Hashing**: Use bcrypt with cost factor 10-12
2. **Session Tokens**: Generate cryptographically secure random tokens
3. **SQL Injection**: Always use parameterized queries
4. **Connection Pooling**: Configure max connections appropriately
5. **Backups**: Set up regular automated backups
6. **SSL/TLS**: Enable SSL connections in production

---

## Performance Tips

1. Use connection pooling
2. Implement caching for frequently accessed data (Redis)
3. Use prepared statements
4. Monitor slow queries with `pg_stat_statements`
5. Regular `VACUUM` and `ANALYZE`
6. Consider partitioning for large tables (documents, versions)

---

## Future Enhancements

- [ ] Full-text search on documents (PostgreSQL tsvector)
- [ ] Document revision diffing
- [ ] Real-time change tracking (operational transforms)
- [ ] Export to various formats (PDF, DOCX)
- [ ] Team/workspace management
- [ ] Analytics and statistics tables
