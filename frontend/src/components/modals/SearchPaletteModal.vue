<script setup>
import { inject, watch, nextTick } from 'vue'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Badge } from '@/components/ui/badge'
import { Search } from 'lucide-vue-next'

const {
  currentLang,
  globalSearch,
  globalSearchInput,
  globalSearchResults,
  showGlobalSearchResults,
  selectGlobalSearchResult,
} = inject('agrireg')

watch(showGlobalSearchResults, (open) => {
  if (open) {
    nextTick(() => globalSearchInput.value?.focus())
  }
})
</script>

<template>
  <Dialog v-model:open="showGlobalSearchResults">
    <DialogContent class="max-w-[540px] w-[94vw] p-0 overflow-hidden gap-0">
      <DialogHeader class="sr-only">
        <DialogTitle>{{ currentLang === 'it' ? 'Ricerca rapida' : 'Quick Search' }}</DialogTitle>
      </DialogHeader>
      <div class="flex items-center gap-2.5 pl-4 pr-11 py-3 border-b border-border bg-card">
        <Search class="w-4 h-4 text-muted-foreground shrink-0" />
        <input
          ref="globalSearchInput"
          v-model="globalSearch"
          type="text"
          :placeholder="currentLang === 'it' ? 'Cerca appezzamenti, operatori o fitofarmaci...' : 'Search plots, operators or pesticides...'"
          class="flex-1 bg-transparent border-0 text-sm text-foreground placeholder:text-muted-foreground outline-none p-0 shadow-none focus:shadow-none"
          @keydown.enter.prevent="globalSearchResults.length > 0 && selectGlobalSearchResult(globalSearchResults[0])"
        />
      </div>

      <div class="max-h-[340px] overflow-y-auto p-2 bg-popover">
        <div v-if="globalSearchResults.length > 0" class="flex flex-col gap-1">
          <button
            v-for="res in globalSearchResults"
            :key="res.type + '-' + res.id"
            type="button"
            @click="selectGlobalSearchResult(res)"
            class="w-full flex items-center justify-between gap-3 px-3 py-2.5 rounded-lg hover:bg-accent text-left cursor-pointer transition-colors"
          >
            <div class="min-w-0">
              <div class="text-sm font-semibold text-foreground truncate">{{ res.title }}</div>
              <div class="text-xs text-muted-foreground truncate">{{ res.subtitle }}</div>
            </div>
            <Badge variant="outline" class="shrink-0 text-[10px] uppercase">{{ res.type }}</Badge>
          </button>
        </div>
        <div v-else class="py-8 text-center text-xs text-muted-foreground">
          {{ globalSearch.trim()
            ? (currentLang === 'it' ? 'Nessun risultato trovato.' : 'No results found.')
            : (currentLang === 'it' ? 'Digita per cercare tra appezzamenti, operatori o fitofarmaci.' : 'Type to search plots, operators, or pesticides.')
          }}
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>
