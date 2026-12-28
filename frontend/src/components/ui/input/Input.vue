<script setup>
import { cn } from '@/lib/utils'

const props = defineProps({
  modelValue: { type: [String, Number], default: '' },
  class: { type: [String, Array, Object], default: '' },
})
const emit = defineEmits(['update:modelValue'])
</script>

<template>
  <input
    :value="modelValue"
    @input="emit('update:modelValue', $event.target.value)"
    :class="cn('block h-10 w-full max-w-full min-w-0 box-border rounded-[10px] border border-border bg-white px-3.5 py-2 text-sm text-foreground transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:border-[#16A34A] focus-visible:ring-3 focus-visible:ring-[#16A34A]/15 disabled:cursor-not-allowed disabled:opacity-50', props.class)"
  />
</template>
