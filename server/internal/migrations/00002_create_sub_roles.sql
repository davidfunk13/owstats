-- +goose Up
CREATE TABLE sub_roles (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    slug text NOT NULL UNIQUE,
    role text NOT NULL CHECK (role IN ('tank', 'damage', 'support'))
);

ALTER TABLE heroes
    DROP COLUMN role,
    ADD COLUMN sub_role_id bigint NOT NULL REFERENCES sub_roles;

GRANT SELECT ON sub_roles TO owstats_api;

-- +goose Down
ALTER TABLE heroes
    DROP COLUMN sub_role_id,
    ADD COLUMN role text NOT NULL CHECK (role IN ('tank', 'damage', 'support'));

DROP TABLE sub_roles;
