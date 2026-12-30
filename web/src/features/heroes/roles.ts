import { z } from "zod";

export const roleSchema = z.enum(["tank", "damage", "support"]);

export type Role = z.infer<typeof roleSchema>;

type RoleNames = Record<Role, string>;

const roleNames: RoleNames = {
  tank: "Tank",
  damage: "Damage",
  support: "Support",
};

export default roleNames;
