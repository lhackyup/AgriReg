<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'

const {
  currentLang,
  editingFieldTaskId,
  fieldTaskCategorySuggestions,
  fieldTaskForm,
  onFieldTaskPlotChange,
  plots,
  showFieldTaskModal,
  submitFieldTask,
  t,
} = inject('agrireg')

const dueLabelPresets = [
  'Entro dicembre',
  'Entro fine gennaio',
  'Febbraio - Marzo',
  'Primavera',
  'A necessità',
  'Senza scadenza'
]
</script>

<template>
  <Dialog v-model:open="showFieldTaskModal">
    <DialogContent class="max-w-[640px]">
      <DialogHeader>
        <DialogTitle>
          📋 {{ editingFieldTaskId ? (currentLang === 'it' ? 'Modifica Attività nel Campo' : 'Edit Field Task') : (currentLang === 'it' ? 'Nuova Attività nel Campo' : 'New Field Task') }}
        </DialogTitle>
      </DialogHeader>

      <form @submit.prevent="submitFieldTask">
        <div style="margin-bottom: 12px;">
          <label>{{ currentLang === 'it' ? 'Attività *' : 'Task Title *' }}</label>
          <input
            v-model="fieldTaskForm.title"
            type="text"
            required
            :placeholder="currentLang === 'it' ? 'es. Potare i capperi, Cambiare olio alla carriola...' : 'e.g. Prune capers, Change oil on wheelbarrow...'"
          />
        </div>

        <div style="display: grid; grid-template-columns: 2fr 1fr 1fr; gap: 12px; margin-bottom: 12px;">
          <div>
            <label>{{ currentLang === 'it' ? 'Categoria *' : 'Category *' }}</label>
            <input
              v-model="fieldTaskForm.category"
              type="text"
              list="field-task-categories"
              required
              :placeholder="currentLang === 'it' ? 'es. Potatura, Manutenzione...' : 'e.g. Pruning, Maintenance...'"
            />
            <datalist id="field-task-categories">
              <option v-for="cat in fieldTaskCategorySuggestions" :key="cat" :value="cat" />
            </datalist>
          </div>
          <div>
            <label>{{ currentLang === 'it' ? 'Priorità' : 'Priority' }}</label>
            <select v-model="fieldTaskForm.priority" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
              <option value="high">🔴 {{ currentLang === 'it' ? 'Alta' : 'High' }}</option>
              <option value="medium">🟡 {{ currentLang === 'it' ? 'Media' : 'Medium' }}</option>
              <option value="low">🟢 {{ currentLang === 'it' ? 'Bassa' : 'Low' }}</option>
            </select>
          </div>
          <div>
            <label>{{ currentLang === 'it' ? 'Stato' : 'Status' }}</label>
            <select v-model="fieldTaskForm.status" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
              <option value="todo">{{ currentLang === 'it' ? 'Da fare' : 'To Do' }}</option>
              <option value="in_progress">{{ currentLang === 'it' ? 'In corso' : 'In Progress' }}</option>
              <option value="completed">{{ currentLang === 'it' ? 'Completato' : 'Completed' }}</option>
            </select>
          </div>
        </div>

        <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
          <div>
            <label>{{ currentLang === 'it' ? 'Appezzamento collegato (opzionale)' : 'Linked Plot (optional)' }}</label>
            <select v-model="fieldTaskForm.plot_id" @change="onFieldTaskPlotChange" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
              <option value="">{{ currentLang === 'it' ? '-- Nessuno / Zona generica --' : '-- None / Generic area --' }}</option>
              <option v-for="p in plots" :key="p.id" :value="p.id">{{ p.name }} ({{ p.area_hectares }} ha)</option>
            </select>
          </div>
          <div>
            <label>{{ currentLang === 'it' ? 'Ambito / Coltura' : 'Scope / Crop' }}</label>
            <input
              v-model="fieldTaskForm.scope"
              type="text"
              :placeholder="currentLang === 'it' ? 'es. Vigneto, Pollaio / Annessi, Officina...' : 'e.g. Vineyard, Shed, Workshop...'"
            />
          </div>
        </div>

        <div style="display: grid; grid-template-columns: 2fr 1fr; gap: 12px; margin-bottom: 12px;">
          <div>
            <label>{{ currentLang === 'it' ? 'Scadenza indicativa / stagionale' : 'Indicative / Seasonal Due' }}</label>
            <input
              v-model="fieldTaskForm.due_label"
              type="text"
              :placeholder="currentLang === 'it' ? 'es. Entro fine gennaio, Febbraio - Marzo...' : 'e.g. End of January, Spring...'"
            />
            <div style="display: flex; flex-wrap: wrap; gap: 5px; margin-top: 6px;">
              <button
                v-for="preset in dueLabelPresets"
                :key="preset"
                type="button"
                @click="fieldTaskForm.due_label = preset"
                style="font-size: 11px; padding: 2px 7px; border-radius: 99px; border: 1px solid var(--border); background: rgba(46,125,50,0.06); color: var(--primary-dark); cursor: pointer;"
              >
                {{ preset }}
              </button>
            </div>
          </div>
          <div>
            <label>{{ currentLang === 'it' ? 'Data scadenza (opzionale)' : 'Exact Due Date (optional)' }}</label>
            <input v-model="fieldTaskForm.due_date" type="date" />
          </div>
        </div>

        <div style="margin-bottom: 12px;">
          <label>{{ currentLang === 'it' ? 'Attrezzi e Materiali' : 'Tools & Materials' }}</label>
          <input
            v-model="fieldTaskForm.tools_materials"
            type="text"
            :placeholder="currentLang === 'it' ? 'es. Cesoie disinfettate, guanti da lavoro...' : 'e.g. Disinfected shears, gloves...'"
          />
        </div>

        <div style="margin-bottom: 16px;">
          <label>{{ currentLang === 'it' ? 'Descrizione e Note operative' : 'Description & Operational Notes' }}</label>
          <textarea
            v-model="fieldTaskForm.notes"
            rows="3"
            :placeholder="currentLang === 'it' ? 'Dettagli operativi su come eseguire il lavoro...' : 'Operational instructions...'"
          ></textarea>
        </div>

        <div class="modal-actions">
          <Button type="button" variant="outline" @click="showFieldTaskModal = false">{{ t('btnCancel') }}</Button>
          <Button type="submit">{{ t('btnSave') }}</Button>
        </div>
      </form>
    </DialogContent>
  </Dialog>
</template>
