export interface Module {
  id: string
  name: string
  description: string
  icon: string
}

export const moduleRegistry: Record<string, Module> = {
  clock: {
    id: 'clock',
    name: 'Clock',
    description: 'Displays current time and date.',
    icon: '⏰',
  },
  weather: {
    id: 'weather',
    name: 'Weather',
    description: 'Shows current weather and forecast.',
    icon: '☀️',
  },
  calendar: {
    id: 'calendar',
    name: 'Calendar',
    description: '',
    icon: '📅',
  },
  slideshow: {
    id: 'slideshow',
    name: 'Slideshow',
    description: 'Full screen image slideshow',
    icon: '🖼️',
  },
  recipe: {
    id: 'recipe',
    name: 'Recipes',
    description: 'Browse and manage recipes',
    icon: '🍳',
  },
}

export type ModuleId = keyof typeof moduleRegistry
