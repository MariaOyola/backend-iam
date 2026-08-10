-- Reemplaza el hash "falso" del seed (002_seed_demo.sql) por uno real de bcrypt.
-- Contraseña resultante: Admin123!
UPDATE identity."user"
SET password_hash = '$2a$12$5LcOzQcxwpQu9Zagrcemh.tqJwPbnQHtBN.hUdysKnrQ9q719Wf3e'
WHERE email = 'admin@sena.edu.co';

-- Verifica el cambio (debe mostrar 60 caracteres, empezando con $2a$12$)
SELECT email, password_hash, LENGTH(password_hash) AS largo
FROM identity."user"
WHERE email = 'admin@sena.edu.co';
