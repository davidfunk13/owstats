import { expect, test } from "vitest";

import filterHeroes from "@/features/heroes/filterHeroes";
import type { Hero } from "@/features/heroes/useHeroes";

const lucio: Hero = { name: "Lúcio", slug: "lucio", role: "support" };
const dva: Hero = { name: "D.Va", slug: "dva", role: "tank" };
const soldier: Hero = { name: "Soldier: 76", slug: "soldier-76", role: "damage" };

const searches = [
  { search: "lucio", hero: lucio },
  { search: "DVA", hero: dva },
  { search: "soldier 76", hero: soldier },
];

test.each(searches)("searching $search finds $hero.name", ({ search, hero }) => {
  const found = filterHeroes([lucio, dva, soldier], { search, role: null });

  expect(found).toEqual([hero]);
});
