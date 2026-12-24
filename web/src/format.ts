const rupees = new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR", maximumFractionDigits: 0 });

export const formatRupees = (amount: number) => rupees.format(amount);

const compact = new Intl.NumberFormat("en-IN", { notation: "compact", maximumFractionDigits: 1 });

/** A short amount for chart axes, such as "1.5L". */
export const formatCompact = (amount: number) => compact.format(amount);

const pad = (n: number) => String(n).padStart(2, "0");

/** Today's date on this device, as YYYY-MM-DD. */
export const today = (now = new Date()) => `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;

/** Moves a YYYY-MM month by a number of months. */
export function shiftMonth(month: string, by: number): string {
  const [year = 0, number = 1] = month.split("-").map(Number);
  const moved = new Date(Date.UTC(year, number - 1 + by, 1));
  return `${moved.getUTCFullYear()}-${pad(moved.getUTCMonth() + 1)}`;
}

const inUTC = (options: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat("en-IN", { ...options, timeZone: "UTC" });
const longMonth = inUTC({ month: "long", year: "numeric" });
const shortMonth = inUTC({ month: "short", year: "2-digit" });
const shortDay = inUTC({ day: "numeric", month: "short", year: "numeric" });

export const formatMonth = (month: string) => longMonth.format(new Date(`${month}-01T00:00:00Z`));
export const formatMonthShort = (month: string) => shortMonth.format(new Date(`${month}-01T00:00:00Z`));
export const formatDate = (date: string) => shortDay.format(new Date(`${date}T00:00:00Z`));
