# Client-Side Utilities

This folder contains **client-side utilities** that are used by Vue components and run in the browser.

## Why Two Utils Folders?

Nuxt 3 separates client and server code for security and performance. This project has two `utils/` folders:

| Folder | Environment | Auto-imported In | Use For |
|--------|-------------|------------------|---------|
| `/utils/` (this folder) | Browser (client) | Vue components | Browser-safe utilities |
| `/server/utils/` | Node.js (server) | API routes | File I/O, server-only operations |

## Key Differences

### This folder (`/utils/`)
- Runs in the **browser**
- **Cannot** use Node.js APIs (`fs`, `path`, etc.)
- Auto-imported in `.vue` components
- Must be browser-compatible

### Server folder (`/server/utils/`)
- Runs on **Node.js**
- **Can** use Node.js APIs for file operations
- Auto-imported in `/server/api/` routes
- Used for: config file I/O, caching, geocoding, weather API calls

## Files in This Folder

- `timeFormat.ts` - Time formatting utilities for consistent time display across components

## Usage Example

```vue
<script setup>
// Auto-imported in Vue components
import { formatTime } from '~/utils/timeFormat'

const timeStr = formatTime(new Date(), '12h') // "3:45 PM"
</script>
```

## Adding New Utilities

Before adding a utility here, ask:
1. Does it need Node.js APIs? → Put in `/server/utils/`
2. Is it used by Vue components? → Put here
3. Is it used by both? → Create separate implementations or use a shared package



