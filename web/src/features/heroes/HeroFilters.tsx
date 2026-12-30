import "@/features/heroes/HeroFilters.scss";

import type { ChangeEventHandler, FC } from "react";

import type { HeroFilter } from "@/features/heroes/filterHeroes";
import RoleButton, { type HandleRoleChoice } from "@/features/heroes/RoleButton";
import { roleSchema } from "@/features/heroes/roles";

type HandleFilterChange = (filter: HeroFilter) => void;
type HeroFiltersProps = { filter: HeroFilter; onChange: HandleFilterChange };

const searchLabel = "Search heroes";

const HeroFilters: FC<HeroFiltersProps> = ({ filter, onChange }) => {
  const handleSearch: ChangeEventHandler<HTMLInputElement> = (event) => {
    onChange({ ...filter, search: event.target.value });
  };

  const handleRoleChoice: HandleRoleChoice = (role) => {
    onChange({ ...filter, role });
  };

  return (
    <div className={"hero-filters"}>
      <input
        type={"search"}
        aria-label={searchLabel}
        placeholder={searchLabel}
        value={filter.search}
        onChange={handleSearch}
      />
      <RoleButton role={null} isChosen={filter.role === null} onChoose={handleRoleChoice} />
      {roleSchema.options.map((role) => (
        <RoleButton
          key={role}
          role={role}
          isChosen={filter.role === role}
          onChoose={handleRoleChoice}
        />
      ))}
    </div>
  );
};

export default HeroFilters;
