<script setup>
import { DialogTitle as RekaDialogTitle } from 'reka-ui'
import { cn } from '@/lib/utils'

const props = defineProps({
  class: { type: [String, Array, Object], default: '' },
})
</script>

<template>
  <RekaDialogTitle :class="cn('text-lg font-bold leading-none tracking-tight text-primary-dark', props.class)">
    <slot />
  </RekaDialogTitle>
</template>
