<template>
  <div class="fixed inset-0 bg-black flex items-center justify-center z-50">
    <div class="bg-[#1e1e1e] p-6 rounded-lg border border-dark-border max-w-md w-full mx-4 shadow-2xl">
      <h3 class="text-lg font-semibold text-dark-text mb-2">Multiple Recipes Detected</h3>
      <p class="text-dark-text-secondary text-sm mb-4">
        Select which recipe to import:
      </p>
      
      <div class="space-y-2 max-h-64 overflow-y-auto mb-4">
        <label 
          v-for="(recipe, index) in recipes" 
          :key="index"
          class="flex items-start gap-3 p-3 rounded-lg cursor-pointer transition-colors"
          :class="selectedIndex === index 
            ? 'bg-blue-500/20 border border-blue-500/50' 
            : 'bg-dark-bg border border-dark-border hover:border-dark-text-secondary'"
        >
          <input 
            type="radio" 
            :value="index" 
            v-model="selectedIndex"
            class="mt-1 accent-blue-500"
          />
          <div class="flex-1 min-w-0">
            <div class="text-dark-text font-medium">{{ recipe.title }}</div>
            <div v-if="recipe.description" class="text-dark-text-secondary text-sm mt-0.5">
              {{ recipe.description }}
            </div>
          </div>
        </label>
      </div>
      
      <div class="flex gap-3">
        <button
          @click="handleSelect"
          :disabled="selectedIndex === null"
          class="flex-1 px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          Import Selected
        </button>
        <button
          @click="$emit('cancel')"
          class="px-4 py-2 bg-dark-border text-dark-text-secondary rounded-lg hover:bg-dark-bg transition-colors"
        >
          Cancel
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const props = defineProps({
  recipes: {
    type: Array,
    required: true
  }
})

const emit = defineEmits(['select', 'cancel'])

const selectedIndex = ref(0)

function handleSelect() {
  if (selectedIndex.value !== null && props.recipes[selectedIndex.value]) {
    emit('select', props.recipes[selectedIndex.value].title)
  }
}
</script>

