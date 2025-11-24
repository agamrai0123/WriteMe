-- Check users table
SELECT 
    id, 
    username, 
    email, 
    full_name, 
    is_active, 
    created_at, 
    last_login_at 
FROM users 
ORDER BY created_at DESC;
