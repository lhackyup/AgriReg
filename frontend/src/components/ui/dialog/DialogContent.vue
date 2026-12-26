<script setup>
import { DialogClose, DialogContent as RekaDialogContent, DialogOverlay, DialogPortal } from 'reka-ui'
import { X } from 'lucide-vue-next'
import { cn } from '@/lib/utils'

const props = defineProps({
  class: { type: [String, Array, Object], default: '' },
})
</script>

<template>
  <DialogPortal>
    <DialogOverlay class="fixed inset-0 z-[1000] bg-[#0F3F22]/45 backdrop-blur-xs" />
    <RekaDialogContent
      :class="cn('fixed left-1/2 top-1/2 z-[1001] w-[92%] max-w-[650px] max-h-[85vh] -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-[16px] border border-border bg-white p-7 shadow-xl focus:outline-none', props.class)"
    >
      <slot />
      <DialogClose class="absolute right-4 top-4 rounded-md p-1.5 text-muted-foreground hover:bg-accent hover:text-foreground cursor-pointer">
        <X class="h-4 w-4" />
      </DialogClose>
    </RekaDialogContent>
  </DialogPortal>
</template>
