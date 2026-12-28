<script setup>
import { cn } from '@/lib/utils'

const props = defineProps({
  class: { type: [String, Array, Object], default: '' },
  ariaLabel: { type: String, default: 'Data table' },
})
</script>

<template>
  <div
    tabindex="0"
    role="region"
    :aria-label="props.ariaLabel"
    class="relative w-full max-h-[min(640px,75vh)] overflow-auto rounded-[10px] border border-border bg-card shadow-xs focus-visible:outline-2 focus-visible:outline-ring"
  >
    <table :class="cn('w-full caption-bottom text-sm text-left border-collapse', props.class)">
      <slot />
    </table>
  </div>
</template>
