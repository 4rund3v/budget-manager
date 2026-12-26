import type { GoalOutlook } from "./api";

/** The finished periods that saved less than planned, latest first. */
export const missedPeriods = (o: GoalOutlook) => o.periods.filter((p) => !p.open && p.saved < p.planned).reverse();
