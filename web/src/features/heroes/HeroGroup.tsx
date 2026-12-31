import "@/features/heroes/HeroGroup.scss";

import type { FC } from "react";

import Picture from "@/components/Picture";
import heroPicture from "@/features/heroes/heroPicture";
import roleNames, { type Role } from "@/features/heroes/roles";
import type { Heroes } from "@/features/heroes/useHeroes";

type HeroGroupProps = { role: Role; heroes: Heroes };

const HeroGroup: FC<HeroGroupProps> = ({ role, heroes }) => {
  const heroesInRole = heroes.filter((hero) => hero.role === role);

  if (heroesInRole.length === 0) {
    return null;
  }

  return (
    <section className={"hero-group"}>
      <h3>{roleNames[role]}</h3>
      <ul className={"hero-group__list"}>
        {heroesInRole.map((hero) => (
          <li key={hero.slug} className={"hero-group__hero"}>
            <Picture files={heroPicture(hero)} alt={""} width={64} height={64} />
            {hero.name}
          </li>
        ))}
      </ul>
    </section>
  );
};

export default HeroGroup;
