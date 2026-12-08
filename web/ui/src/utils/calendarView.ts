import { parseISO } from 'date-fns'

// Clock defaults to 24h when the setting is missing. The calendar follows that
// same value (Q6) instead of always rendering 12-hour labels.
export function calendarUsesTwelveHour(timeFormat: unknown): boolean {
  return timeFormat === '12h'
}

// vue-cal's startWeekOnSunday is the display counterpart of weekStartDay (Q5).
// Anything other than sunday keeps Monday. The server's range starts on Sunday
// unless the value is monday, but the views fetch two weeks, which covers either grid.
export function calendarStartsWeekOnSunday(weekStartDay: unknown): boolean {
  return weekStartDay === 'sunday'
}

type CalendarEvent = { id: string; start: string }

type EventsResponse<T> = { events?: T[]; weekStart?: string; weekEnd?: string }

// The views keep events from earlier fetches so week navigation stays filled.
// Events that start inside the window the server just answered for are
// replaced, so a deleted or moved event leaves the wall.
export function mergeEventWindow<T extends CalendarEvent>(cached: T[], response: EventsResponse<T>): T[] {
  const from = parseISO(response.weekStart ?? '').getTime()
  const to = parseISO(response.weekEnd ?? '').getTime()
  const answered = (event: T) => {
    const start = parseISO(event.start).getTime()
    return start >= from && start <= to
  }
  const byId = new Map(cached.filter((event) => !answered(event)).map((event) => [event.id, event]))
  for (const event of response.events ?? []) byId.set(event.id, event)
  return [...byId.values()]
}
