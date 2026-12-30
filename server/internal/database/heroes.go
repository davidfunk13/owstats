package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Role string

const (
	RoleTank    Role = "tank"
	RoleDamage  Role = "damage"
	RoleSupport Role = "support"
)

type Hero struct {
	Name    string
	Slug    string
	Role    Role
	SubRole string
	Active  bool
}

type HeroFilter struct {
	Role    *Role
	SubRole *string
}

type Heroes struct {
	pool *pgxpool.Pool
}

func NewHeroes(pool *pgxpool.Pool) Heroes {
	return Heroes{pool: pool}
}

func (h Heroes) List(ctx context.Context, filter HeroFilter) ([]Hero, error) {
	const query = `
		SELECT heroes.name, heroes.slug, sub_roles.role, sub_roles.slug AS sub_role, heroes.active
		FROM heroes
		JOIN sub_roles ON sub_roles.id = heroes.sub_role_id
		WHERE ($1::text IS NULL OR sub_roles.role = $1)
		  AND ($2::text IS NULL OR sub_roles.slug = $2)
		ORDER BY heroes.name`
	rows, err := h.pool.Query(ctx, query, filter.Role, filter.SubRole)
	if err != nil {
		return nil, fmt.Errorf("list heroes: %w", err)
	}
	heroes, err := pgx.CollectRows(rows, pgx.RowToStructByName[Hero])
	if err != nil {
		return nil, fmt.Errorf("list heroes: %w", err)
	}
	return heroes, nil
}

func (h Heroes) SubRoleExists(ctx context.Context, slug string) (bool, error) {
	const query = `SELECT EXISTS (SELECT FROM sub_roles WHERE slug = $1)`
	var exists bool
	if err := h.pool.QueryRow(ctx, query, slug).Scan(&exists); err != nil {
		return false, fmt.Errorf("look up sub-role %q: %w", slug, err)
	}
	return exists, nil
}
