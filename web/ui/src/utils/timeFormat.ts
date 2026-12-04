import { format, parseISO } from 'date-fns'

/**
 * Time formatting utilities for consistent time display across the app.
 * 
 * These are pure functions that take timeFormat as a parameter.
 * Components get timeFormat from their existing sources (props, config, API response).
 * 
 * Usage:
 * ```ts
 * import { formatTime, formatHour } from '~/utils/timeFormat'
 * 
 * // Format current time
 * const timeStr = formatTime(new Date(), '12h') // "3:45 PM"
 * const timeStr24 = formatTime(new Date(), '24h') // "15:45"
 * 
 * // Format hour for hourly displays
 * const hourStr = formatHour(new Date(), '12h') // "3pm"
 * const hourStr24 = formatHour(new Date(), '24h') // "15:00"
 * ```
 */

export type TimeFormat = '12h' | '24h'

/**
 * Format a Date to a full time string (hours:minutes with optional AM/PM)
 * @param date - The date to format
 * @param timeFormat - '12h' or '24h'
 * @returns Formatted time string (e.g., "3:45 PM" or "15:45")
 */
export const formatTime = (date: Date, timeFormat: TimeFormat): string => {
  return timeFormat === '24h'
    ? format(date, 'HH:mm')
    : format(date, 'h:mm a')
}

/**
 * Format a Date to time and period separately (useful for styled displays)
 * @param date - The date to format
 * @param timeFormat - '12h' or '24h'
 * @returns Object with time and period strings
 */
export const formatTimeWithPeriod = (date: Date, timeFormat: TimeFormat): { time: string; period: string } => {
  if (timeFormat === '24h') {
    return {
      time: format(date, 'HH:mm'),
      period: ''
    }
  } else {
    return {
      time: format(date, 'h:mm'),
      period: format(date, 'a')
    }
  }
}

/**
 * Format a Date to just the hour (useful for hourly forecast displays)
 * @param date - The date to format
 * @param timeFormat - '12h' or '24h'
 * @returns Formatted hour string (e.g., "3pm" or "15:00")
 */
export const formatHour = (date: Date, timeFormat: TimeFormat): string => {
  return timeFormat === '24h'
    ? format(date, 'HH:mm')
    : format(date, 'ha').toLowerCase()
}

/**
 * Format an ISO date string to a time string
 * @param isoString - ISO date string (e.g., "2024-01-15T14:30:00")
 * @param timeFormat - '12h' or '24h'
 * @returns Formatted time string, or empty string if parsing fails
 */
export const formatISOTime = (isoString: string, timeFormat: TimeFormat): string => {
  try {
    const date = parseISO(isoString)
    return formatTime(date, timeFormat)
  } catch {
    return ''
  }
}

/**
 * Format an ISO date string to just the hour
 * @param isoString - ISO date string
 * @param timeFormat - '12h' or '24h'
 * @returns Formatted hour string, or empty string if parsing fails
 */
export const formatISOHour = (isoString: string, timeFormat: TimeFormat): string => {
  try {
    const date = parseISO(isoString)
    return formatHour(date, timeFormat)
  } catch {
    return ''
  }
}

/**
 * Format a duration in minutes to a human-readable string
 * @param minutes - Duration in minutes
 * @returns Formatted duration string (e.g., "45 min", "1 hr", "1h 30m", "2+ hrs")
 * 
 * Examples:
 * - 45 → "45 min"
 * - 60 → "1 hr"
 * - 90 → "1h 30m"
 * - 120 → "2 hrs"
 * - 135 → "2h 15m"
 */
export const formatDuration = (minutes: number): string => {
  if (minutes < 60) {
    return `${minutes} min`
  }
  
  const hours = Math.floor(minutes / 60)
  const mins = minutes % 60
  
  if (mins === 0) {
    return hours === 1 ? '1 hr' : `${hours} hrs`
  }
  
  return `${hours}h ${mins}m`
}

