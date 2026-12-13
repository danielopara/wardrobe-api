CREATE TABLE users(
    id  UUID PRIMARY KEY DEFAULT  gen_random_uuid(),
    email  TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    pin_has TEXT, 
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
)


CREATE TABLE items(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    category TEXT NOT NULL CHECK (category IN ('tops', 'trousers', 'footwear', 'accessories', 'underwear' )),
    color TEXT,
    brand TEXT,
    size TEXT
)