<template>
  <div class="h-full w-full flex flex-col">
    <!-- Weekly Calendar View - Full screen without card wrapper -->
    <div class="flex-1 vue-cal-wrapper min-h-0 content-boundary">
      <VueCal
          :events="vueCalEvents"
          :time="true"
          :time-from="timeFrom"
          :time-to="timeTo"
          :time-step="60"
          :time-cell-height="40"
          :stack-events="true"
          :all-day-events="true"
          :views-bar="false"
          view="week"
          v-model:selected-date="selectedDateString"
          dark
          locale="en-us"
          :twelve-hour="twelveHour"
          :start-week-on-sunday="startOnSunday"
          class="vuecal--dark"
          @cell-click="handleCellClick"
          @ready="onCalendarReady"
          @update:viewDate="handleViewDateUpdate"
          @event-click="handleEventClick"
          ref="vueCalRef"
        >
          <!-- Custom title for week view - shows date range instead of "Week 52" -->
          <template #title.week="view">
            {{ formatWeekTitle(view.start, view.end) }}
          </template>
        </VueCal>
    </div>
    
    <!-- Event Detail Slide-out Panel -->
    <Teleport to="body">
      <Transition name="slide-panel">
        <div 
          v-if="selectedEvent" 
          class="event-panel-overlay"
          @click.self="closeEventPanel"
        >
          <div class="event-panel">
            <div class="event-panel-header">
              <h3 class="event-panel-title">{{ selectedEvent.title }}</h3>
              <button class="event-panel-close" @click="closeEventPanel">
                <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <line x1="18" y1="6" x2="6" y2="18"></line>
                  <line x1="6" y1="6" x2="18" y2="18"></line>
                </svg>
              </button>
            </div>
            
            <div class="event-panel-content">
              <!-- Time -->
              <div class="event-panel-row">
                <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <circle cx="12" cy="12" r="10"></circle>
                  <polyline points="12 6 12 12 16 14"></polyline>
                </svg>
                <span>{{ formatEventTime(selectedEvent) }}</span>
              </div>
              
              <!-- Location -->
              <div v-if="selectedEvent.location" class="event-panel-row">
                <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z"></path>
                  <circle cx="12" cy="10" r="3"></circle>
                </svg>
                <span>{{ selectedEvent.location }}</span>
              </div>
              
              <!-- Calendar -->
              <div v-if="selectedEvent.calendarName" class="event-panel-row">
                <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect>
                  <line x1="16" y1="2" x2="16" y2="6"></line>
                  <line x1="8" y1="2" x2="8" y2="6"></line>
                  <line x1="3" y1="10" x2="21" y2="10"></line>
                </svg>
                <span>{{ selectedEvent.calendarName }}</span>
              </div>
              
              <!-- Description -->
              <div v-if="selectedEvent.content" class="event-panel-description">
                <p>{{ selectedEvent.content }}</p>
              </div>
              
              <!-- Attendees -->
              <div v-if="selectedEvent.attendees && selectedEvent.attendees.length > 0" class="event-panel-attendees">
                <h4>Attendees</h4>
                <ul>
                  <li v-for="attendee in selectedEvent.attendees" :key="attendee.email">
                    {{ attendee.displayName || attendee.email }}
                    <span v-if="attendee.responseStatus" class="attendee-status" :class="attendee.responseStatus">
                      {{ attendee.responseStatus }}
                    </span>
                  </li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { format, parseISO, startOfWeek, endOfWeek, isWithinInterval } from 'date-fns'
import { VueCal } from 'vue-cal'
import { calendarStartsWeekOnSunday, calendarUsesTwelveHour } from '~/utils/calendarView'

const { config: appConfig } = useGlanceConfig()

const props = defineProps({
  config: {
    type: Object,
    default: () => ({})
  }
})

const twelveHour = computed(() => calendarUsesTwelveHour(appConfig.value?.modules?.clock?.timeFormat))
const startOnSunday = computed(() => calendarStartsWeekOnSunday(props.config?.weekStartDay))

const events = ref([])
const today = ref(new Date())
const weekStart = ref(new Date())
const weekEnd = ref(new Date())
const vueCalRef = ref(null)
const selectedEvent = ref(null)
const isRefreshing = ref(false)

// Computed property for two-way binding with VueCal's selected-date
// VueCal expects a string in 'YYYY-MM-DD' format
const selectedDateString = computed({
  get: () => format(today.value, 'yyyy-MM-dd'),
  set: (value) => {
    if (value) {
      const newDate = new Date(value)
      if (!isNaN(newDate.getTime())) {
        const oldDateStr = format(today.value, 'yyyy-MM-dd')
        const newDateStr = format(newDate, 'yyyy-MM-dd')
        if (oldDateStr !== newDateStr) {
          today.value = newDate
          updateVisibleWeekRange(newDate)
        }
      }
    }
  }
})

// Handle VueCal's update:viewDate event
// This fires when the view date changes, including arrow navigation
// This is the correct event to listen to for date navigation
const handleViewDateUpdate = (newViewDate) => {
  if (newViewDate && newViewDate instanceof Date) {
    const oldDateStr = format(today.value, 'yyyy-MM-dd')
    const newDateStr = format(newViewDate, 'yyyy-MM-dd')
    
    if (oldDateStr !== newDateStr) {
      // Update today.value first
      today.value = newViewDate
      // Update visible week range and fetch events if needed
      updateVisibleWeekRange(newViewDate)
      // Note: selectedDateString computed property will automatically update
      // since it's based on today.value, keeping VueCal's selected-date in sync
    }
  }
}

// Vue-Cal configuration
const weekStartsOn = computed(() => props.config.weekStartDay === 'monday' ? 1 : 0)
const locale = ref('en')

// Fixed time range: 6 AM to 10 PM (16 hours)
// Using fixed values for consistent display without scrolling
// Note: time-to is exclusive, so 22*60 shows the 9 PM slot
const timeFrom = ref(6 * 60)  // 6 AM (360 minutes)
const timeTo = ref(22 * 60)   // 10 PM (1320 minutes) - shows 9 PM slot

// Format week title as date range instead of "Week 52"
const formatWeekTitle = (start, end) => {
  if (!start || !end) return ''
  const startStr = format(start, 'MMM d')
  const endStr = format(end, 'MMM d, yyyy')
  return `${startStr} - ${endStr}`
}

// Dark theme configuration
const theme = ref({
  primary: '#3b82f6',
  secondary: '#1f2937',
  tertiary: '#374151',
  light: '#6b7280',
  dark: '#111827',
  medium: '#4b5563',
  mediumlight: '#9ca3af'
})

// Calculate text color for good contrast against background
const getTextColorForBackground = (backgroundColor) => {
  if (!backgroundColor) return '#ffffff'
  
  // Remove # if present
  const hex = backgroundColor.replace('#', '')
  
  // Parse RGB values
  const r = parseInt(hex.substring(0, 2), 16)
  const g = parseInt(hex.substring(2, 4), 16)
  const b = parseInt(hex.substring(4, 6), 16)
  
  // Calculate relative luminance (WCAG formula)
  const luminance = (0.299 * r + 0.587 * g + 0.114 * b) / 255
  
  // Use white text on dark backgrounds, black text on light backgrounds
  return luminance > 0.5 ? '#000000' : '#ffffff'
}

// Transform events for Vue-Cal (filter to visible week range)
// Vue-Cal can accept Date objects or 'YYYY-MM-DD HH:mm' format strings
const vueCalEvents = computed(() => {
  // Filter events to the visible week range
  return events.value
    .filter(event => {
      try {
        const eventDate = parseISO(event.start)
        // Check if event falls within the week range
        return isWithinInterval(eventDate, { start: weekStart.value, end: weekEnd.value })
      } catch (error) {
        console.error('Error filtering event:', event, error)
        return false
      }
    })
    .map(event => {
      try {
        const startDate = parseISO(event.start)
        const endDate = parseISO(event.end)
        
        // Validate dates
        if (isNaN(startDate.getTime()) || isNaN(endDate.getTime())) {
          console.error('Invalid date in event:', event)
          return null
        }
        
        // Get calendar color - ensure it's a valid hex color
        const calendarColor = event.calendarColor || '#3b82f6'
        
        // Calculate text color for good contrast
        const textColor = getTextColorForBackground(calendarColor)
        
        // For all-day events, vue-cal expects just the date part
        // Use backgroundColor (not background) to avoid creating "background events" that fill the column
        if (event.isAllDay) {
          return {
            id: event.id,
            title: event.title,
            start: format(startDate, 'yyyy-MM-dd'),
            end: format(endDate, 'yyyy-MM-dd'),
            allDay: true,
            class: `calendar-${event.calendarId}`,
            backgroundColor: calendarColor, // Use backgroundColor for event color (not background which creates column fill)
            color: textColor,
            content: event.description,
            location: event.location,
            calendarName: event.calendarName,
            attendees: event.attendees
          }
        }
        
        // For timed events, use 'YYYY-MM-DD HH:mm' format string
        // Vue-cal expects strings in this format
        // Vue-cal supports backgroundColor and color properties directly on events
        return {
          id: event.id,
          title: event.title,
          start: format(startDate, 'yyyy-MM-dd HH:mm'),
          end: format(endDate, 'yyyy-MM-dd HH:mm'),
          allDay: false,
          class: `calendar-${event.calendarId}`,
          backgroundColor: calendarColor, // Vue-cal supports backgroundColor property directly
          color: textColor, // Vue-cal supports color property for text color
          // Include full event details for the detail panel
          content: event.description || '',
          location: event.location || '',
          calendarName: event.calendarName || '',
          attendees: event.attendees || []
        }
      } catch (error) {
        console.error('Error transforming event:', event, error)
        return null
      }
    })
    .filter(Boolean)
})

const fetchEvents = async (requestedDate = null, forceRefresh = false) => {
  try {
    // Build query parameters - request events for a wider range (2 weeks) to cover navigation
    const queryParams = { weeks: 2 }
    if (requestedDate) {
      queryParams.date = requestedDate.toISOString()
    }
    
    const response = await $fetch('/api/calendar/events', {
      query: queryParams
    })
    const newEvents = response.events || []
    
    console.log('CalendarDetail: Raw API response - total events:', newEvents.length)
    
    // Merge new events with existing instead of replacing
    // This prevents losing events when navigating between date ranges
    if (forceRefresh) {
      // Force refresh clears the cache and uses only new events
      events.value = newEvents
      console.log('CalendarDetail: Force refresh - replaced all events')
    } else {
      // Merge: use event ID as key, newer events take precedence
      const existingMap = new Map(events.value.map(e => [e.id, e]))
      newEvents.forEach(e => existingMap.set(e.id, e))
      events.value = Array.from(existingMap.values())
      console.log('CalendarDetail: Merged events - total after merge:', events.value.length)
    }
    
    console.log('CalendarDetail: Events in cache:', events.value.length)
    
    // Log all events from API for debugging
    if (events.value.length > 0) {
      console.log('CalendarDetail: All API events:', events.value.map(e => ({
        id: e.id,
        title: e.title,
        start: e.start,
        end: e.end,
        isAllDay: e.isAllDay
      })))
    }
    
    console.log('CalendarDetail: Fetched events:', events.value.length)
    console.log('CalendarDetail: Visible week range:', format(weekStart.value, 'yyyy-MM-dd'), 'to', format(weekEnd.value, 'yyyy-MM-dd'))
    console.log('CalendarDetail: VueCal events for visible range:', vueCalEvents.value.length)
    
    // Log filtered events in detail
    if (vueCalEvents.value.length > 0) {
      console.log('CalendarDetail: Filtered events details:', vueCalEvents.value.map(e => ({
        id: e.id,
        title: e.title,
        start: e.start,
        end: e.end,
        isAllDay: e.isAllDay,
        calendarColor: e.calendarColor
      })))
    }
    console.log('CalendarDetail: Time range:', timeFrom.value, '-', timeTo.value)
    console.log('CalendarDetail: VueCal events:', vueCalEvents.value.length)
    if (vueCalEvents.value.length > 0) {
      console.log('CalendarDetail: All VueCal events:', vueCalEvents.value.map(e => ({
        id: e.id,
        title: e.title,
        start: e.start,
        end: e.end,
        allDay: e.allDay,
        backgroundColor: e.backgroundColor,
        color: e.color,
        calendarColor: events.value.find(ev => ev.id === e.id)?.calendarColor,
        class: e.class
      })))
      
      // Log to verify background colors are being passed correctly
      console.log('CalendarDetail: First event background color:', vueCalEvents.value[0]?.backgroundColor)
      // Check for visible week range events
      const visibleStartStr = format(weekStart.value, 'yyyy-MM-dd')
      const visibleEndStr = format(weekEnd.value, 'yyyy-MM-dd')
      const visibleEvents = vueCalEvents.value.filter(e => {
        if (e.allDay) {
          return e.start >= visibleStartStr && e.start <= visibleEndStr
        }
        // Handle both Date objects and strings
        if (e.start instanceof Date) {
          const eventDateStr = format(e.start, 'yyyy-MM-dd')
          return eventDateStr >= visibleStartStr && eventDateStr <= visibleEndStr
        }
        if (typeof e.start === 'string') {
          const eventDateStr = e.start.split(' ')[0] // Get date part from 'YYYY-MM-DD HH:mm'
          return eventDateStr >= visibleStartStr && eventDateStr <= visibleEndStr
        }
        return false
      })
      console.log('CalendarDetail: Visible week range events in vueCalEvents:', visibleEvents.length)
      if (visibleEvents.length > 0) {
        console.log('CalendarDetail: Visible week range events:', visibleEvents.map(e => ({
          title: e.title,
          start: e.start,
          end: e.end,
          allDay: e.allDay
        })))
        
        // Check for overlapping events (events that start at the same time)
        const eventsByStartTime = {}
        visibleEvents.forEach(e => {
          if (!e.allDay && e.start) {
            const startTime = typeof e.start === 'string' ? e.start.split(' ')[1] : format(parseISO(e.start), 'HH:mm')
            if (!eventsByStartTime[startTime]) {
              eventsByStartTime[startTime] = []
            }
            eventsByStartTime[startTime].push(e)
          }
        })
        
        Object.keys(eventsByStartTime).forEach(time => {
          if (eventsByStartTime[time].length > 1) {
            console.log(`CalendarDetail: Found ${eventsByStartTime[time].length} overlapping events at ${time}:`, eventsByStartTime[time].map(e => e.title))
          }
        })
        
        // Specific check for 5pm (17:00) events
        const fivePmEvents = visibleEvents.filter(e => {
          if (e.allDay) return false
          if (typeof e.start === 'string') {
            return e.start.includes('17:00') || e.start.includes('05:00 PM')
          }
          // Handle Date objects
          if (e.start instanceof Date) {
            const hours = e.start.getHours()
            return hours === 17 || hours === 5
          }
          return false
        })
        if (fivePmEvents.length > 0) {
          console.log(`CalendarDetail: Events at 5pm (${fivePmEvents.length}):`, fivePmEvents.map(e => ({
            title: e.title,
            start: e.start,
            end: e.end
          })))
        } else {
          console.log('CalendarDetail: No events found at 5pm')
        }
      }
    }
  } catch (error) {
    console.error('Failed to fetch calendar events:', error)
  }
}

// Handle cell click to detect date navigation
const handleCellClick = (cell) => {
  if (cell && cell.date) {
    const clickedDate = new Date(cell.date)
    updateVisibleWeekRange(clickedDate)
  }
}

// Handle event click to show details panel
const handleEventClick = (event, e) => {
  console.log('CalendarDetail: Event clicked - full object:', event)
  
  // Prevent cell click from firing
  if (e) e.stopPropagation()
  
  // Vue-cal may pass the event data in different ways
  // Try to find the actual event data
  const eventData = event.event || event._event || event
  
  selectedEvent.value = {
    id: eventData.id || eventData._eid || '',
    title: eventData.title || '',
    start: eventData.start,
    end: eventData.end,
    allDay: eventData.allDay || false,
    content: eventData.content || '',
    location: eventData.location || '',
    calendarName: eventData.calendarName || '',
    attendees: eventData.attendees || [],
    backgroundColor: eventData.backgroundColor || eventData.background
  }
  
  console.log('CalendarDetail: Selected event set:', selectedEvent.value)
}

// Close the event detail panel
const closeEventPanel = () => {
  selectedEvent.value = null
}

// Handle manual refresh button click
const handleRefresh = async () => {
  console.log('CalendarDetail: Manual refresh triggered')
  isRefreshing.value = true
  try {
    // Force refresh clears cache and fetches fresh data
    await fetchEvents(null, true)
  } finally {
    isRefreshing.value = false
  }
}

// Format event time for display in panel
const formatEventTime = (event) => {
  if (!event) return ''
  
  try {
    if (event.allDay) {
      // Parse the date string and format it
      // Vue-cal uses 'yyyy-MM-dd' format for all-day events
      const startDate = typeof event.start === 'string' 
        ? new Date(event.start + 'T00:00:00')
        : event.start
      return format(startDate, 'EEEE, MMMM d, yyyy') + ' (All day)'
    }
    
    // Parse start and end times
    // Vue-cal uses 'yyyy-MM-dd HH:mm' format (space separator, not T)
    const parseVueCalDate = (dateStr) => {
      if (typeof dateStr !== 'string') return dateStr
      // Replace space with T to make it ISO-compatible
      const isoStr = dateStr.replace(' ', 'T')
      return new Date(isoStr)
    }
    
    const startDate = parseVueCalDate(event.start)
    const endDate = parseVueCalDate(event.end)
    
    // Validate dates
    if (isNaN(startDate.getTime()) || isNaN(endDate.getTime())) {
      console.error('Invalid date in formatEventTime:', event.start, event.end)
      return 'Invalid time'
    }
    
    const dateStr = format(startDate, 'EEEE, MMMM d, yyyy')
    const timePattern = twelveHour.value ? 'h:mm a' : 'HH:mm'
    const startTime = format(startDate, timePattern)
    const endTime = format(endDate, timePattern)
    
    return `${dateStr}\n${startTime} - ${endTime}`
  } catch (error) {
    console.error('Error formatting event time:', error, event)
    return 'Time unavailable'
  }
}

// Fetch events for the given week range
// Always fetch when navigating - the merge logic in fetchEvents handles deduplication
const checkAndFetchEventsForWeek = async (weekStartDate, weekEndDate) => {
  const startStr = format(weekStartDate, 'yyyy-MM-dd')
  const endStr = format(weekEndDate, 'yyyy-MM-dd')
  
  console.log('CalendarDetail: Fetching events for week:', startStr, 'to', endStr)
  
  // Always fetch to ensure we have complete event data for the visible range
  // The merge logic in fetchEvents will prevent duplicate entries
  await fetchEvents(weekStartDate)
}

const onCalendarReady = () => {
  console.log('CalendarDetail: Vue-Cal calendar ready')
  console.log('CalendarDetail: Time range:', timeFrom.value, '-', timeTo.value)
  console.log('CalendarDetail: Events count:', vueCalEvents.value.length)
  console.log('CalendarDetail: Selected date:', format(today.value, 'yyyy-MM-dd'))
}


// Update visible week range and check for events
const updateVisibleWeekRange = (baseDate) => {
  if (!baseDate) return
  
  const weekStartsOnValue = props.config.weekStartDay === 'monday' ? 1 : 0
  const newStart = startOfWeek(baseDate, { weekStartsOn: weekStartsOnValue })
  const newEnd = endOfWeek(baseDate, { weekStartsOn: weekStartsOnValue })
  
  // Only update if the range actually changed
  const currentStartStr = format(weekStart.value, 'yyyy-MM-dd')
  const newStartStr = format(newStart, 'yyyy-MM-dd')
  
  if (currentStartStr !== newStartStr) {
    console.log('CalendarDetail: Updating visible week range from', currentStartStr, 'to', newStartStr)
    weekStart.value = newStart
    weekEnd.value = newEnd
    // Don't update today.value here to avoid circular updates - it's already set by the v-model setter
    
    // Check if we need to fetch events for the new week range
    checkAndFetchEventsForWeek(newStart, newEnd)
  }
}

const onViewChange = (view) => {
  console.log('CalendarDetail: View changed to:', view)
}

// Note: We don't need a watcher on today.value anymore since handleViewDateUpdate
// directly calls updateVisibleWeekRange when the date changes

// Watch for config changes and refresh events
// Use immediate: false and check if calendars actually changed to prevent loops
watch(() => props.config?.calendars, (newCalendars, oldCalendars) => {
  // Only fetch if calendars actually changed (not just a reference change)
  if (newCalendars && newCalendars.length > 0 && newCalendars !== oldCalendars) {
    console.log('CalendarDetail config changed, refreshing events')
    fetchEvents()
  }
}, { deep: false })

onMounted(() => {
  // Initialize visible week range to current week
  const now = new Date()
  const weekStartsOnValue = props.config.weekStartDay === 'monday' ? 1 : 0
  weekStart.value = startOfWeek(now, { weekStartsOn: weekStartsOnValue })
  weekEnd.value = endOfWeek(now, { weekStartsOn: weekStartsOnValue })
  today.value = now
  
  fetchEvents()
  
  // Refresh events every 5 minutes
  const interval = setInterval(fetchEvents, 5 * 60 * 1000)
  
  onUnmounted(() => {
    clearInterval(interval)
  })
})
</script>

<style scoped>
@import 'vue-cal/style.css';
@import './calendar.module.css';
</style>

<!-- Non-scoped styles for Teleported event panel (renders outside component DOM) -->
<style>
.event-panel-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  z-index: 1000;
  display: flex;
  justify-content: flex-end;
}

.event-panel {
  width: 25%;
  min-width: 300px;
  max-width: 400px;
  height: 100%;
  background-color: rgba(30, 30, 40, 0.95);
  backdrop-filter: blur(20px);
  border-left: 1px solid rgba(255, 255, 255, 0.1);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.event-panel-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 1.5rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  gap: 1rem;
}

.event-panel-title {
  font-size: 1.25rem;
  font-weight: 600;
  color: white;
  margin: 0;
  line-height: 1.3;
  word-break: break-word;
}

.event-panel-close {
  background: none;
  border: none;
  color: rgba(255, 255, 255, 0.7);
  cursor: pointer;
  padding: 0.25rem;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  transition: color 0.2s ease;
}

.event-panel-close:hover {
  color: white;
}

.event-panel-content {
  flex: 1;
  overflow-y: auto;
  padding: 1.5rem;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.event-panel-row {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
  color: rgba(255, 255, 255, 0.9);
  font-size: 0.9rem;
  line-height: 1.4;
}

.event-panel-row svg {
  flex-shrink: 0;
  color: rgba(255, 255, 255, 0.6);
  margin-top: 0.1rem;
}

.event-panel-row span {
  white-space: pre-line;
}

.event-panel-description {
  margin-top: 0.5rem;
  padding-top: 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.event-panel-description p {
  color: rgba(255, 255, 255, 0.8);
  font-size: 0.9rem;
  line-height: 1.5;
  margin: 0;
  white-space: pre-wrap;
}

.event-panel-attendees {
  margin-top: 0.5rem;
  padding-top: 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.event-panel-attendees h4 {
  color: rgba(255, 255, 255, 0.6);
  font-size: 0.8rem;
  font-weight: 500;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin: 0 0 0.75rem 0;
}

.event-panel-attendees ul {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.event-panel-attendees li {
  color: rgba(255, 255, 255, 0.9);
  font-size: 0.85rem;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.attendee-status {
  font-size: 0.7rem;
  padding: 0.15rem 0.4rem;
  border-radius: 3px;
  text-transform: capitalize;
}

.attendee-status.accepted {
  background-color: rgba(34, 197, 94, 0.2);
  color: rgb(134, 239, 172);
}

.attendee-status.tentative {
  background-color: rgba(234, 179, 8, 0.2);
  color: rgb(253, 224, 71);
}

.attendee-status.declined {
  background-color: rgba(239, 68, 68, 0.2);
  color: rgb(252, 165, 165);
}

.attendee-status.needsAction {
  background-color: rgba(156, 163, 175, 0.2);
  color: rgb(209, 213, 219);
}

/* Slide panel transition */
.slide-panel-enter-active,
.slide-panel-leave-active {
  transition: opacity 0.3s ease;
}

.slide-panel-enter-active .event-panel,
.slide-panel-leave-active .event-panel {
  transition: transform 0.3s ease;
}

.slide-panel-enter-from,
.slide-panel-leave-to {
  opacity: 0;
}

.slide-panel-enter-from .event-panel,
.slide-panel-leave-to .event-panel {
  transform: translateX(100%);
}

/* Calendar refresh button */
.calendar-refresh-btn {
  position: absolute;
  top: 0.5rem;
  right: 0.5rem;
  z-index: 100;
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 6px;
  padding: 0.4rem;
  color: rgba(255, 255, 255, 0.7);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s ease;
}

.calendar-refresh-btn:hover {
  background: rgba(255, 255, 255, 0.2);
  color: white;
}

.calendar-refresh-btn:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

.calendar-refresh-btn svg.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>