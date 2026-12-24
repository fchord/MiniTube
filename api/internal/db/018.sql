-- 同一邮箱可注册多个用户；登录优先用户名，邮箱撞车时用用户名。
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_key;
CREATE INDEX IF NOT EXISTS users_email_idx ON users (email);
