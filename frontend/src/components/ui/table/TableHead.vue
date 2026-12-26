<script setup>
import { cn } from '@/lib/utils'

const props = defineProps({
  class: { type: [String, Array, Object], default: '' },
})
</script>

<template>
  <th :class="cn('px-4 py-3.5 text-left align-middle text-xs font-bold uppercase tracking-wider text-[#0F3F22]', props.class)">
    <slot />
  </th>
</template>
