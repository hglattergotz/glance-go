<template>
  <div></div>
</template>

<script setup>
/**
 * Manage index page - redirects to clock module by default
 * Per Requirement 6.4: When the app first loads, the content area SHALL display the Clock module by default
 */
definePageMeta({
  layout: 'manage'
})

// Redirect to clock module as the default landing page
navigateTo('/manage/clock', { replace: true })
</script>
