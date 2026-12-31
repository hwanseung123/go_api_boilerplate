BEGIN;

ALTER TABLE users ADD CONSTRAINT users_email_unique UNIQUE (name);

INSERT INTO users (name) VALUES 
    ('BBB'),
    ('CCC'),
    ('WWW')
-- 중복에러가 나지 않게 name 제약
ON CONFLICT (name) DO NOTHING;

COMMIT;