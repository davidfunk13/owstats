import { type FC, useState } from "react";

import filterHeroes, { type HeroFilter } from "@/features/heroes/filterHeroes";
import HeroFilters from "@/features/heroes/HeroFilters";
import HeroGroup from "@/features/heroes/HeroGroup";
import { roleSchema } from "@/features/heroes/roles";
import useHeroes from "@/features/heroes/useHeroes";

const everyHero: HeroFilter = { search: "", role: null };

const HeroPage: FC = () => {
  const heroes = useHeroes();
  const [filter, setFilter] = useState(everyHero);
  const found = filterHeroes(heroes, filter);

  return (
    <section>
      <h2>Heroes</h2>
      <HeroFilters filter={filter} onChange={setFilter} />
      {found.length === 0 && <p>No heroes found</p>}
      {roleSchema.options.map((role) => (
        <HeroGroup key={role} role={role} heroes={found} />
      ))}
    </section>
  );
};

export default HeroPage;
