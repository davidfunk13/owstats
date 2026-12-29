-- +goose Up
CREATE TABLE heroes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    slug text NOT NULL UNIQUE,
    role text NOT NULL CHECK (role IN ('tank', 'damage', 'support')),
    active boolean NOT NULL DEFAULT true
);

CREATE TABLE map_types (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    slug text NOT NULL UNIQUE
);

CREATE TABLE maps (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    slug text NOT NULL UNIQUE,
    map_type_id bigint NOT NULL REFERENCES map_types,
    active boolean NOT NULL DEFAULT true
);

CREATE TABLE submaps (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    map_id bigint NOT NULL REFERENCES maps,
    name text NOT NULL,
    slug text NOT NULL UNIQUE,
    active boolean NOT NULL DEFAULT true,
    UNIQUE (map_id, name)
);

CREATE TABLE ranks (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    slug text NOT NULL UNIQUE,
    position smallint NOT NULL UNIQUE,
    has_divisions boolean NOT NULL
);

CREATE TABLE ranked_modes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    team_size smallint NOT NULL CHECK (team_size > 0),
    active boolean NOT NULL DEFAULT true
);

GRANT SELECT ON heroes, map_types, maps, submaps, ranks, ranked_modes TO owstats_api;

-- +goose Down
DROP TABLE ranked_modes, ranks, submaps, maps, map_types, heroes;
