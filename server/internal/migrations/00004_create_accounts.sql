-- +goose Up
CREATE TABLE accounts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email text NOT NULL
        CHECK (length(email) <= 254 AND email ~ '^[^@\s]+@[^@\s.]+(\.[^@\s.]+)+$'),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX accounts_email_key ON accounts (lower(email));

CREATE TABLE game_profiles (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id bigint NOT NULL REFERENCES accounts ON DELETE CASCADE,
    name text NOT NULL
        CHECK (name COLLATE pg_c_utf8 ~ '^[[:alpha:]][[:alnum:]]{2,11}$'),
    battletag text
        CHECK (battletag COLLATE pg_c_utf8 ~ '^[[:alpha:]][[:alnum:]]{2,11}#[0-9]{4,15}$'),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX game_profiles_name_key
    ON game_profiles (account_id, lower(name COLLATE pg_c_utf8));

ALTER TABLE game_profiles ENABLE ROW LEVEL SECURITY;

CREATE POLICY own_profiles ON game_profiles
    USING (account_id = current_setting('owstats.account_id')::bigint);

GRANT SELECT, INSERT, UPDATE, DELETE ON game_profiles TO owstats_api;

-- +goose Down
DROP TABLE game_profiles, accounts;
