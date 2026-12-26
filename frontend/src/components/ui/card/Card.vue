<script setup>
import { cn } from '@/lib/utils'

const props = defineProps({
  class: { type: [String, Array, Object], default: '' },
})
</script>

<template>
  <div :class="cn('rounded-[16px] border border-border bg-card text-card-foreground shadow-sm transition-all', props.class)">
    <slot />
  </div>
</template>
