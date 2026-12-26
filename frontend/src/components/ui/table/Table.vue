<script setup>
import { cn } from '@/lib/utils'

const props = defineProps({
  class: { type: [String, Array, Object], default: '' },
})
</script>

<template>
  <div class="relative w-full overflow-x-auto rounded-[10px] border border-border bg-white shadow-xs">
    <table :class="cn('w-full caption-bottom text-sm text-left border-collapse', props.class)">
      <slot />
    </table>
  </div>
</template>
