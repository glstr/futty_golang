import { AP_MAX, REGEN_MS } from "./types";
import { Save } from "./types";

/** Apply offline/online 行动点 regen up to AP_MAX before pricing an action. */
export function applyRegen(save: Save, now: number): Save {
  if (now <= save.apUpdatedAt || save.ap >= AP_MAX) {
    return save;
  }
  const elapsed = now - save.apUpdatedAt;
  const gain = Math.floor(elapsed / REGEN_MS);
  if (gain <= 0) {
    return save;
  }
  const ap = Math.min(AP_MAX, save.ap + gain);
  const applied = ap - save.ap;
  return {
    ...save,
    ap,
    apUpdatedAt: save.apUpdatedAt + applied * REGEN_MS,
  };
}
