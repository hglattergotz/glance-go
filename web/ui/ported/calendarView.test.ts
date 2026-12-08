import { describe, it } from 'node:test'
import assert from 'node:assert/strict'
import { calendarStartsWeekOnSunday, mergeEventWindow } from '../src/utils/calendarView.ts'

const window = {
  weekStart: '2026-12-07T05:00:00.000Z',
  weekEnd: '2026-12-21T04:59:59.999Z',
}

describe('mergeEventWindow', () => {
  it('drops a cached event inside the answered window that the server no longer returns', () => {
    const cached = [{ id: 'deleted', start: '2026-12-08T10:00:00-05:00' }]
    assert.deepEqual(mergeEventWindow(cached, { ...window, events: [] }), [])
  })

  it('keeps cached events outside the answered window', () => {
    const earlier = { id: 'earlier', start: '2026-11-30T10:00:00-05:00' }
    const later = { id: 'later', start: '2026-12-22T10:00:00-05:00' }
    assert.deepEqual(mergeEventWindow([earlier, later], { ...window, events: [] }), [earlier, later])
  })

  it('replaces a cached event by id, including one that moved out of the window', () => {
    const cached = [{ id: 'moved', start: '2026-12-08T10:00:00-05:00', title: 'old' }]
    const moved = { id: 'moved', start: '2026-12-30T10:00:00-05:00', title: 'new' }
    assert.deepEqual(mergeEventWindow(cached, { ...window, events: [moved] }), [moved])
  })

  it('reads all-day dates as local days', () => {
    const start = new Date(2026, 11, 7)
    const end = new Date(2026, 11, 13, 23, 59, 59, 999)
    const cached = [{ id: 'all-day', start: '2026-12-07' }]
    const merged = mergeEventWindow(cached, { weekStart: start.toISOString(), weekEnd: end.toISOString(), events: [] })
    assert.deepEqual(merged, [])
  })

  it('keeps everything when the response has no window', () => {
    const cached = [{ id: 'a', start: '2026-12-08T10:00:00-05:00' }]
    assert.deepEqual(mergeEventWindow(cached, {}), cached)
  })
})

describe('calendarStartsWeekOnSunday', () => {
  it('starts on Sunday only for sunday', () => {
    assert.equal(calendarStartsWeekOnSunday('sunday'), true)
    assert.equal(calendarStartsWeekOnSunday('monday'), false)
    assert.equal(calendarStartsWeekOnSunday(undefined), false)
  })
})
