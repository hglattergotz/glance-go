// Clock defaults to 24h when the setting is missing. The calendar follows that
// same value (Q6) instead of always rendering 12-hour labels.
export function calendarUsesTwelveHour(timeFormat: unknown): boolean {
  return timeFormat === '12h'
}

// vue-cal's startWeekOnSunday is the display counterpart of weekStartDay.
// Anything other than sunday keeps Monday, matching the fetch range (Q5).
export function calendarStartsWeekOnSunday(weekStartDay: unknown): boolean {
  return weekStartDay === 'sunday'
}
