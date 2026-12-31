import damageIcon from "@/assets/roles/damage.svg";
import supportIcon from "@/assets/roles/support.svg";
import tankIcon from "@/assets/roles/tank.svg";
import type { PictureFiles } from "@/components/Picture";
import type { Role } from "@/features/heroes/roles";
import type { Hero } from "@/features/heroes/useHeroes";

type PictureUrl = string;
type RoleIcons = Record<Role, PictureUrl>;
type HeroPicture = (hero: Hero) => PictureFiles;

const pictures = import.meta.glob<PictureUrl>("/src/assets/heroes/*.webp", {
  eager: true,
  import: "default",
});

const roleIcons: RoleIcons = { tank: tankIcon, damage: damageIcon, support: supportIcon };

const heroPicture: HeroPicture = ({ slug, role }) => {
  const small = pictures[`/src/assets/heroes/${slug}-128.webp`];
  const large = pictures[`/src/assets/heroes/${slug}-256.webp`];

  if (!small || !large) {
    return { src: roleIcons[role] };
  }

  return { src: small, srcSet: `${small} 128w, ${large} 256w` };
};

export default heroPicture;
