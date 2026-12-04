/**
 * Composable for broadcasting recipe data updates across tabs/windows
 * 
 * Uses BroadcastChannel API to notify the frontend when recipes or tags
 * are modified in the management console.
 */

const CHANNEL_NAME = 'glance-recipe-updates'

export type RecipeUpdateType = 'recipe-created' | 'recipe-deleted' | 'recipe-updated' | 'tag-created' | 'tag-deleted' | 'tags-updated'

export interface RecipeUpdateMessage {
  type: RecipeUpdateType
  timestamp: number
}

/**
 * Hook for broadcasting recipe updates (used in management console)
 */
export function useRecipeBroadcaster() {
  let channel: BroadcastChannel | null = null
  
  if (process.client) {
    channel = new BroadcastChannel(CHANNEL_NAME)
  }
  
  const broadcast = (type: RecipeUpdateType) => {
    if (channel) {
      const message: RecipeUpdateMessage = {
        type,
        timestamp: Date.now()
      }
      channel.postMessage(message)
      console.log(`[RecipeBroadcast] Sent: ${type}`)
    }
  }
  
  const close = () => {
    if (channel) {
      channel.close()
      channel = null
    }
  }
  
  onUnmounted(() => {
    close()
  })
  
  return {
    broadcast,
    close
  }
}

/**
 * Hook for listening to recipe updates (used in frontend detail view)
 */
export function useRecipeListener(onUpdate: (message: RecipeUpdateMessage) => void) {
  let channel: BroadcastChannel | null = null
  
  if (process.client) {
    channel = new BroadcastChannel(CHANNEL_NAME)
    
    channel.onmessage = (event: MessageEvent<RecipeUpdateMessage>) => {
      console.log(`[RecipeListener] Received: ${event.data.type}`)
      onUpdate(event.data)
    }
  }
  
  const close = () => {
    if (channel) {
      channel.close()
      channel = null
    }
  }
  
  onUnmounted(() => {
    close()
  })
  
  return {
    close
  }
}
