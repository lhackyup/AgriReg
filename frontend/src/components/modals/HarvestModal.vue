<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'

const {
  currentLang,
  editingHarvestId,
  harvestForm,
  harvestModalSafetyWarning,
  harvestModalYieldPreview,
  harvestPlotCropsOptions,
  onHarvestPlotCropChange,
  plots,
  showHarvestModal,
  submitHarvest,
  t
} = inject('agrireg')
</script>

<template>
    <Dialog v-model:open="showHarvestModal">
      <DialogContent class="max-w-[600px]">
        <DialogHeader>
          <DialogTitle>
            🧺 {{ editingHarvestId ? (currentLang === 'it' ? 'Modifica Raccolta' : 'Edit Harvest') : (currentLang === 'it' ? 'Registra Raccolta' : 'Log Harvest') }}
          </DialogTitle>
        </DialogHeader>

        <div v-if="harvestModalSafetyWarning" class="alert alert-danger" style="margin-bottom: 16px; font-size: 13px;">
          ⚠️ {{ currentLang === 'it'
            ? `Attenzione: sull'appezzamento selezionato risulta un trattamento con tempo di carenza valido fino al ${harvestModalSafetyWarning}.`
            : `Warning: the selected plot has a treatment with a pre-harvest interval until ${harvestModalSafetyWarning}.` }}
        </div>

        <form @submit.prevent="submitHarvest">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Data Raccolta *' : 'Harvest Date *' }}</label>
              <input v-model="harvestForm.harvest_date" type="date" required />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Appezzamento (opzionale)' : 'Plot (optional)' }}</label>
              <select v-model="harvestForm.plot_id" @change="harvestForm.plot_crop_id = ''" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option value="">{{ currentLang === 'it' ? '-- Nessuno / Generico --' : '-- None / Generic --' }}</option>
                <option v-for="p in plots" :key="p.id" :value="p.id">{{ p.name }}</option>
              </select>
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div v-if="harvestPlotCropsOptions.length > 0">
              <label>{{ currentLang === 'it' ? 'Coltura su Appezzamento' : 'Plot Crop' }}</label>
              <select v-model="harvestForm.plot_crop_id" @change="onHarvestPlotCropChange" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option value="">{{ currentLang === 'it' ? '-- Seleziona --' : '-- Select --' }}</option>
                <option v-for="c in harvestPlotCropsOptions" :key="c.id" :value="c.id">{{ c.crop_name }}</option>
              </select>
            </div>
            <div :style="{ gridColumn: harvestPlotCropsOptions.length > 0 ? 'auto' : '1 / -1' }">
              <label>{{ currentLang === 'it' ? 'Coltura / Prodotto Raccolto *' : 'Crop / Raw Product *' }}</label>
              <input v-model="harvestForm.crop_name" type="text" required :placeholder="currentLang === 'it' ? 'es. Olive, Uva, Pomodoro, Miele...' : 'e.g. Olives, Grapes, Tomatoes...'" />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 2fr 1fr; gap: 12px; margin-bottom: 16px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Quantità Raccolta *' : 'Raw Quantity *' }}</label>
              <input v-model.number="harvestForm.raw_quantity" type="number" step="0.01" min="0.01" required placeholder="es. 12" />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Unità' : 'Unit' }}</label>
              <select v-model="harvestForm.raw_unit" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option value="kg">kg</option>
                <option value="quintali">quintali (100 kg)</option>
                <option value="tonnellate">tonnellate (1000 kg)</option>
                <option value="cassette">cassette</option>
                <option value="lt">litri</option>
              </select>
            </div>
          </div>

          <div style="border-top: 1px dashed var(--border); padding-top: 14px; margin-bottom: 14px;">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px;">
              <strong style="color: var(--primary-dark); font-size: 14px;">🏭 {{ currentLang === 'it' ? 'Trasformazione (opzionale)' : 'Transformation (optional)' }}</strong>
              <span v-if="harvestModalYieldPreview !== null" class="badge badge-success">
                {{ currentLang === 'it' ? 'Resa stimata:' : 'Estimated yield:' }} {{ harvestModalYieldPreview }}%
              </span>
            </div>

            <div style="display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 12px; margin-bottom: 12px;">
              <div>
                <label>{{ currentLang === 'it' ? 'Prodotto Finito' : 'Finished Product' }}</label>
                <input v-model="harvestForm.transformed_product" type="text" :placeholder="currentLang === 'it' ? 'es. Olio EVO, Vino' : 'e.g. Olive Oil, Wine'" />
              </div>
              <div>
                <label>{{ currentLang === 'it' ? 'Quantità Ottenuta' : 'Obtained Qty' }}</label>
                <input v-model.number="harvestForm.transformed_quantity" type="number" step="0.01" min="0" placeholder="es. 180" />
              </div>
              <div>
                <label>{{ currentLang === 'it' ? 'Unità' : 'Unit' }}</label>
                <select v-model="harvestForm.transformed_unit" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                  <option value="kg">kg</option>
                  <option value="lt">litri</option>
                  <option value="bottiglie">bottiglie</option>
                  <option value="vasetti">vasetti</option>
                </select>
              </div>
            </div>

            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px;">
              <div>
                <label>{{ currentLang === 'it' ? 'Frantoio / Cantina / Luogo' : 'Mill / Winery / Location' }}</label>
                <input v-model="harvestForm.transformation_location" type="text" :placeholder="currentLang === 'it' ? 'es. Frantoio Rossi' : 'e.g. Local Mill'" />
              </div>
              <div>
                <label>{{ currentLang === 'it' ? 'Numero Lotto' : 'Lot Number' }}</label>
                <input v-model="harvestForm.lot_number" type="text" placeholder="es. LOT-2026-01" />
              </div>
            </div>
          </div>

          <div style="margin-bottom: 16px;">
            <label>{{ t('fieldNotes') || 'Note' }}</label>
            <textarea v-model="harvestForm.notes" rows="2" style="width: 100%; border: 1px solid var(--border); border-radius: var(--radius-sm); padding: 8px; outline: none; background: white; resize: vertical;"></textarea>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <Button type="button" variant="outline" @click="showHarvestModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSave') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
</template>
