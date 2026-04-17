DELETE FROM user_roles 
WHERE user_id = (SELECT user_id FROM users WHERE email = 'admin@example.com');

DELETE FROM users WHERE email = 'admin@example.com';