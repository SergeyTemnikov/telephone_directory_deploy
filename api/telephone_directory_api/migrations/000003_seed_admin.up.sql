INSERT INTO users (email, password_hash, end_date_of_access, active_status)
SELECT 
    'admin@example.com',
    '$2a$10$T2v8/D.jh6yMuDq8TPG0c.nvT2kRWVqyC.FtDkUymM644FrbbFTg2',
    '2030-12-31',
    TRUE
WHERE NOT EXISTS (SELECT 1 FROM users LIMIT 1);

WITH new_admin AS (
    SELECT user_id FROM users WHERE email = 'admin@example.com' AND active_status = TRUE
),
admin_role AS (
    SELECT role_id FROM roles WHERE name = 'ADMIN'
)
INSERT INTO user_roles (user_id, role_id)
SELECT na.user_id, ar.role_id
FROM new_admin na, admin_role ar
ON CONFLICT (user_id, role_id) DO NOTHING;