import type { Role } from "@/features/heroes/roles";
import type { Hero, Heroes } from "@/features/heroes/useHeroes";

export type RoleChoice = Role | null;
export type HeroFilter = { search: string; role: RoleChoice };

type ToSearchable = (text: string) => string;
type MatchesFilter = (hero: Hero, filter: HeroFilter) => boolean;
type FilterHeroes = (heroes: Heroes, filter: HeroFilter) => Heroes;

const ACCENTS_SPACES_AND_PUNCTUATION = /[^\p{Letter}\p{Number}]/gu;

const toSearchable: ToSearchable = (text) =>
  text.normalize("NFD").replace(ACCENTS_SPACES_AND_PUNCTUATION, "").toLowerCase();

const matchesFilter: MatchesFilter = (hero, { search, role }) => {
  const isWantedRole = role === null || hero.role === role;
  const isWantedName = toSearchable(hero.name).includes(toSearchable(search));

  return isWantedRole && isWantedName;
};

const filterHeroes: FilterHeroes = (heroes, filter) =>
  heroes.filter((hero) => matchesFilter(hero, filter));

export default filterHeroes;
