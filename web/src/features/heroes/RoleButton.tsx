import type { FC } from "react";

import type { RoleChoice } from "@/features/heroes/filterHeroes";
import roleNames from "@/features/heroes/roles";

export type HandleRoleChoice = (role: RoleChoice) => void;
type RoleButtonProps = { role: RoleChoice; isChosen: boolean; onChoose: HandleRoleChoice };
type HandleClick = () => void;

const RoleButton: FC<RoleButtonProps> = ({ role, isChosen, onChoose }) => {
  const handleClick: HandleClick = () => {
    onChoose(role);
  };

  return (
    <button type={"button"} aria-pressed={isChosen} onClick={handleClick}>
      {role ? roleNames[role] : "All"}
    </button>
  );
};

export default RoleButton;
