<script setup>
import { cn } from '@/lib/utils'

const props = defineProps({
  class: { type: [String, Array, Object], default: '' },
})
</script>

<template>
  <td :class="cn('px-4 py-3.5 align-middle text-sm text-foreground', props.class)">
    <slot />
  </td>
</template>
