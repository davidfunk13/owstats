package httpapi

import (
	"context"
	"net/http"

	"github.com/davidfunk13/owstats/server/internal/database"
)

type heroStore interface {
	List(ctx context.Context, filter database.HeroFilter) ([]database.Hero, error)
	SubRoleExists(ctx context.Context, slug string) (bool, error)
}

type hero struct {
	Name    string        `json:"name"`
	Slug    string        `json:"slug"`
	Role    database.Role `json:"role"`
	SubRole string        `json:"subRole"`
	Active  bool          `json:"active"`
}

func newHero(row database.Hero) hero {
	return hero(row)
}

func listHeroes(store heroStore) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		filter, err := readHeroFilter(r, store)
		if err != nil {
			return err
		}
		rows, err := store.List(r.Context(), filter)
		if err != nil {
			return err
		}
		return sendList(w, rows, newHero)
	}
}

func readHeroFilter(r *http.Request, store heroStore) (database.HeroFilter, error) {
	given, err := readFilters(r, "role", "subRole")
	if err != nil {
		return database.HeroFilter{}, err
	}
	role, err := given.oneOf("role", database.RoleTank, database.RoleDamage, database.RoleSupport)
	if err != nil {
		return database.HeroFilter{}, err
	}
	subRole := given.text("subRole")
	if err := checkSubRole(r.Context(), store, subRole); err != nil {
		return database.HeroFilter{}, err
	}
	return database.HeroFilter{Role: role, SubRole: subRole}, nil
}

func checkSubRole(ctx context.Context, store heroStore, slug *string) error {
	if slug == nil {
		return nil
	}
	exists, err := store.SubRoleExists(ctx, *slug)
	if err != nil {
		return err
	}
	if !exists {
		return badRequest("%q is not a sub-role", *slug)
	}
	return nil
}
