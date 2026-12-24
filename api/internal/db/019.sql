ALTER TABLE users DROP CONSTRAINT IF EXISTS users_username_len;
ALTER TABLE users ADD CONSTRAINT users_username_len CHECK (char_length(username::text) BETWEEN 2 AND 32);
