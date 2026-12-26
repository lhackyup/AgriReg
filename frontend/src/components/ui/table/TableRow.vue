<script setup>
import { cn } from '@/lib/utils'

const props = defineProps({
  class: { type: [String, Array, Object], default: '' },
})
</script>

<template>
  <tr :class="cn('border-b border-[#EAF0EC] transition-colors hover:bg-[#F9FCFA]', props.class)">
    <slot />
  </tr>
</template>
