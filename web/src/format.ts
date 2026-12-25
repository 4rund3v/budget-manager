const rupees = new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR", maximumFractionDigits: 0 });

export const formatRupees = (amount: number) => rupees.format(amount);

const compact = new Intl.NumberFormat("en-IN", { notation: "compact", maximumFractionDigits: 1 });

/** A short amount for chart axes, such as "1.5L". */
export const formatCompact = (amount: number) => compact.format(amount);

const short = new Intl.NumberFormat("en-IN", { notation: "compact", maximumFractionDigits: 2 });

/** An estimate in words, such as "5.42Cr". */
export const formatShort = (amount: number) => short.format(amount);

/** Moves a date by a number of days. */
export function addDays(date: string, days: number) {
  const moved = new Date(`${date}T00:00:00Z`);
  moved.setUTCDate(moved.getUTCDate() + days);
  return moved.toISOString().slice(0, 10);
}

/** The first date after today, or today, of something that repeats from a start date. */
export function nextDate(startsOn: string, everyMonths: number, from = today()) {
  const [year = 0, month = 0, day = 0] = startsOn.split("-").map(Number);
  for (let i = 0; ; i += everyMonths) {
    // The 31st falls on the last day of shorter months.
    const last = new Date(year, month + i, 0);
    const date = `${last.getFullYear()}-${pad(last.getMonth() + 1)}-${pad(Math.min(day, last.getDate()))}`;
    if (date >= from) return date;
  }
}

const pad = (n: number) => String(n).padStart(2, "0");

/** Today's date on this device, as YYYY-MM-DD. */
export const today = (now = new Date()) => `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;

/** Moves a YYYY-MM month by a number of months. */
export function shiftMonth(month: string, by: number): string {
  const [year = 0, number = 1] = month.split("-").map(Number);
  const moved = new Date(Date.UTC(year, number - 1 + by, 1));
  return `${moved.getUTCFullYear()}-${pad(moved.getUTCMonth() + 1)}`;
}

/** The month a date counts towards. The server uses the same rule: salary and savings from the 25th are for the next month. */
export function monthFor(date: string, early: boolean): string {
  const month = date.slice(0, 7);
  return early && Number(date.slice(8)) >= 25 ? shiftMonth(month, 1) : month;
}

const inUTC = (options: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat("en-IN", { ...options, timeZone: "UTC" });
const longMonth = inUTC({ month: "long", year: "numeric" });
const shortMonth = inUTC({ month: "short", year: "2-digit" });
const shortDay = inUTC({ day: "numeric", month: "short", year: "numeric" });

export const formatMonth = (month: string) => longMonth.format(new Date(`${month}-01T00:00:00Z`));
export const formatMonthShort = (month: string) => shortMonth.format(new Date(`${month}-01T00:00:00Z`));
export const formatDate = (date: string) => shortDay.format(new Date(`${date}T00:00:00Z`));
