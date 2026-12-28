<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'

const {
  agronomicCategories,
  agronomicCategoryPresets,
  agronomicForm,
  agronomicModalNitrogenPreview,
  currentLang,
  editingAgronomicId,
  onAgronomicCategoryChange,
  operators,
  plots,
  showAgronomicModal,
  submitAgronomicLog,
  t,
  tractors
} = inject('agrireg')
</script>

<template>
    <Dialog v-model:open="showAgronomicModal">
      <DialogContent class="max-w-[600px]">
        <DialogHeader>
          <DialogTitle>
          📒 {{ editingAgronomicId ? (currentLang === 'it' ? 'Modifica Attività Agronomica' : 'Edit Agronomic Activity') : (currentLang === 'it' ? 'Nuova Attività Agronomica' : 'Log Agronomic Activity') }}
          </DialogTitle>
        </DialogHeader>

        <form @submit.prevent="submitAgronomicLog">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Data *' : 'Date *' }}</label>
              <input v-model="agronomicForm.log_date" type="date" required />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Categoria *' : 'Category *' }}</label>
              <select v-model="agronomicForm.category" @change="onAgronomicCategoryChange" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option v-for="cat in agronomicCategories" :key="cat.value" :value="cat.value">
                  {{ cat.icon }} {{ currentLang === 'it' ? cat.it : cat.en }}
                </option>
              </select>
            </div>
          </div>

          <div style="margin-bottom: 12px;">
            <label>{{ currentLang === 'it' ? 'Operazione *' : 'Operation *' }}</label>
            <input v-model="agronomicForm.operation_name" type="text" required :placeholder="currentLang === 'it' ? 'es. Concimazione organica, Trinciatura, Potatura...' : 'e.g. Organic fertilization, Mowing, Pruning...'" />
            <div v-if="agronomicCategoryPresets.length > 0" style="display: flex; flex-wrap: wrap; gap: 6px; margin-top: 6px;">
              <button
                v-for="preset in agronomicCategoryPresets"
                :key="preset"
                type="button"
                @click="agronomicForm.operation_name = preset"
                style="font-size: 11px; padding: 3px 8px; border-radius: 99px; border: 1px solid var(--border); background: rgba(46,125,50,0.06); color: var(--primary-dark); cursor: pointer;"
              >
                + {{ preset }}
              </button>
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Appezzamento (opzionale)' : 'Plot (optional)' }}</label>
              <select v-model="agronomicForm.plot_id" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option value="">{{ currentLang === 'it' ? '-- Nessuno / Generico --' : '-- None / Generic --' }}</option>
                <option v-for="p in plots" :key="p.id" :value="p.id">{{ p.name }} ({{ p.area_hectares }} ha)</option>
              </select>
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Operatore (opzionale)' : 'Operator (optional)' }}</label>
              <select v-model="agronomicForm.operator_id" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option value="">{{ currentLang === 'it' ? '-- Nessuno --' : '-- None --' }}</option>
                <option v-for="op in operators" :key="op.id" :value="op.id">{{ op.name }}</option>
              </select>
            </div>
          </div>

          <!-- Campi per Concimazione / Irrigazione / Semina -->
          <div v-if="['fertilization', 'irrigation', 'sowing'].includes(agronomicForm.category)" style="border-top: 1px dashed var(--border); padding-top: 12px; margin-bottom: 12px;">
            <div style="display: grid; grid-template-columns: 2fr 1fr 1fr; gap: 12px; margin-bottom: 10px;">
              <div v-if="agronomicForm.category !== 'irrigation'">
                <label>{{ agronomicForm.category === 'fertilization' ? (currentLang === 'it' ? 'Concime / Ammendante' : 'Fertilizer') : (currentLang === 'it' ? 'Seme / Materiale' : 'Seed / Material') }}</label>
                <input v-model="agronomicForm.product_or_material" type="text" :placeholder="agronomicForm.category === 'fertilization' ? 'es. Stallatico, NPK 20-10-10' : 'es. Favino da sovescio'" />
              </div>
              <div :style="{ gridColumn: agronomicForm.category === 'irrigation' ? '1 / 3' : 'auto' }">
                <label>{{ agronomicForm.category === 'irrigation' ? (currentLang === 'it' ? 'Volume Acqua' : 'Water Volume') : (currentLang === 'it' ? 'Quantità' : 'Quantity') }}</label>
                <input v-model.number="agronomicForm.quantity" type="number" step="0.01" min="0" />
              </div>
              <div>
                <label>{{ currentLang === 'it' ? 'Unità' : 'Unit' }}</label>
                <select v-model="agronomicForm.unit" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                  <option value="kg">kg</option>
                  <option value="quintali">quintali</option>
                  <option value="tonnellate">tonnellate</option>
                  <option value="lt">litri</option>
                  <option value="m3">m³</option>
                </select>
              </div>
            </div>

            <div v-if="agronomicForm.category === 'fertilization'" style="display: flex; align-items: center; gap: 12px; flex-wrap: wrap;">
              <div style="width: 180px;">
                <label>{{ currentLang === 'it' ? 'Tipo Concime' : 'Fertilizer Type' }}</label>
                <select v-model="agronomicForm.fertilizer_type" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                  <option value="organic">🌱 {{ currentLang === 'it' ? 'Organico / Effluente' : 'Organic / Manure' }}</option>
                  <option value="mineral">🧪 {{ currentLang === 'it' ? 'Minerale / Chimico' : 'Mineral / Chemical' }}</option>
                </select>
              </div>
              <div style="width: 150px;">
                <label>{{ currentLang === 'it' ? 'Titolo Azoto (% N)' : 'Nitrogen (% N)' }}</label>
                <input v-model.number="agronomicForm.nitrogen_pct" type="number" step="0.1" min="0" max="100" placeholder="es. 20" />
              </div>
              <div v-if="agronomicModalNitrogenPreview" style="margin-top: 16px; font-size: 13px;">
                <span class="badge badge-success">
                  {{ agronomicModalNitrogenPreview.totalKg }} kg N
                  <span v-if="agronomicModalNitrogenPreview.perHa"> ({{ agronomicModalNitrogenPreview.perHa }} kg N/ha)</span>
                </span>
                <span v-if="agronomicModalNitrogenPreview.isZvn" class="badge badge-warning" style="margin-left: 6px;">
                  ZVN
                </span>
              </div>
            </div>
          </div>

          <!-- Mezzo & Ore (utile per Lavorazioni, Potature, Irrigazioni, Semine) -->
          <div v-if="agronomicForm.category !== 'observation'" style="border-top: 1px dashed var(--border); padding-top: 12px; margin-bottom: 12px;">
            <div style="display: grid; grid-template-columns: 2fr 1fr; gap: 12px;">
              <div>
                <label>{{ currentLang === 'it' ? 'Trattore (opzionale)' : 'Tractor (optional)' }}</label>
                <select v-model="agronomicForm.tractor_id" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                  <option value="">{{ currentLang === 'it' ? '-- Nessuno --' : '-- None --' }}</option>
                  <option v-for="tr in tractors" :key="tr.id" :value="tr.id">{{ tr.brand }} {{ tr.model }} ({{ tr.working_hours || 0 }} h)</option>
                </select>
              </div>
              <div>
                <label>{{ currentLang === 'it' ? 'Ore Lavorate' : 'Hours' }}</label>
                <input v-model.number="agronomicForm.duration_hours" type="number" step="0.5" min="0" placeholder="es. 2.5" />
              </div>
            </div>
            <div v-if="!editingAgronomicId && agronomicForm.tractor_id && agronomicForm.duration_hours > 0" style="display: flex; align-items: center; gap: 8px; margin-top: 8px;">
              <input type="checkbox" id="update-tractor-hours-cb" v-model="agronomicForm.update_tractor_hours" style="width: auto; margin: 0; cursor: pointer;" />
              <label for="update-tractor-hours-cb" style="margin: 0; font-size: 13px; cursor: pointer; color: var(--primary-dark);">
                {{ currentLang === 'it' ? 'Aggiorna automaticamente il contaore del trattore' : 'Automatically add hours to tractor working hours' }}
              </label>
            </div>
          </div>

          <div style="margin-bottom: 16px;">
            <label>{{ t('fieldNotes') || 'Note' }}</label>
            <textarea v-model="agronomicForm.notes" rows="2" style="width: 100%; border: 1px solid var(--border); border-radius: var(--radius-sm); padding: 8px; outline: none; background: white; resize: vertical;"></textarea>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <Button type="button" variant="outline" @click="showAgronomicModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSave') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
</template>
