import damageIcon from "@/assets/roles/damage.svg";
import supportIcon from "@/assets/roles/support.svg";
import tankIcon from "@/assets/roles/tank.svg";
import type { Role } from "@/features/heroes/roles";
import type { Hero } from "@/features/heroes/useHeroes";

type PictureUrl = string;
type RoleIcons = Record<Role, PictureUrl>;
type HeroPicture = (hero: Hero) => PictureUrl;

const pictures = import.meta.glob<PictureUrl>("/src/assets/heroes/*-128.webp", {
  eager: true,
  import: "default",
});

const roleIcons: RoleIcons = { tank: tankIcon, damage: damageIcon, support: supportIcon };

const heroPicture: HeroPicture = ({ slug, role }) =>
  pictures[`/src/assets/heroes/${slug}-128.webp`] ?? roleIcons[role];

export default heroPicture;
