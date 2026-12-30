import { useSuspenseQuery } from "@tanstack/react-query";
import { z } from "zod";

import fetchList from "@/api/fetchList";
import { roleSchema } from "@/features/heroes/roles";

const heroSchema = z.object({
  name: z.string(),
  slug: z.string(),
  role: roleSchema,
});

export type Hero = z.infer<typeof heroSchema>;
export type Heroes = Hero[];

type FetchHeroes = () => Promise<Heroes>;
type UseHeroes = () => Heroes;

const fetchHeroes: FetchHeroes = () => fetchList("/heroes", heroSchema);

const useHeroes: UseHeroes = () => {
  const { data } = useSuspenseQuery({
    queryKey: ["heroes"],
    queryFn: fetchHeroes,
    staleTime: Infinity,
    retry: false,
  });

  return data;
};

export default useHeroes;
