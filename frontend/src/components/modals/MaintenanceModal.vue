<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'

const {
  currentLang,
  editingMaintenanceId,
  isHobbyist,
  maintenanceAssetChoice,
  maintenanceForm,
  maintenanceTypes,
  onMaintenanceAssetChange,
  showMaintenanceModal,
  sprayers,
  submitMaintenance,
  t,
  tractors
} = inject('agrireg')
</script>

<template>
    <Dialog v-model:open="showMaintenanceModal">
      <DialogContent class="max-w-[580px]">
        <DialogHeader>
          <DialogTitle>
          🔧 {{ editingMaintenanceId ? (currentLang === 'it' ? 'Modifica Intervento' : 'Edit Maintenance') : (currentLang === 'it' ? 'Registra Manutenzione Mezzo' : 'Log Machinery Maintenance') }}
          </DialogTitle>
        </DialogHeader>

        <form @submit.prevent="submitMaintenance">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Data Intervento *' : 'Date *' }}</label>
              <input v-model="maintenanceForm.maintenance_date" type="date" required />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Mezzo *' : 'Machinery *' }}</label>
              <select v-model="maintenanceAssetChoice" @change="onMaintenanceAssetChange" required style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option value="" disabled>{{ currentLang === 'it' ? '-- Seleziona Mezzo --' : '-- Select --' }}</option>
                <option v-for="tr in tractors" :key="'m-tr-' + tr.id" :value="'tractor:' + tr.id">🚜 {{ tr.brand }} {{ tr.model }} ({{ tr.working_hours || 0 }} h)</option>
                <option v-if="!isHobbyist" v-for="sp in sprayers" :key="'m-sp-' + sp.id" :value="'sprayer:' + sp.id">💨 {{ sp.brand }} {{ sp.model }}</option>
              </select>
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1.5fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Tipo Intervento *' : 'Type *' }}</label>
              <select v-model="maintenanceForm.maintenance_type" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option v-for="mt in maintenanceTypes" :key="mt.value" :value="mt.value">{{ mt.icon }} {{ currentLang === 'it' ? mt.it : mt.en }}</option>
              </select>
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Descrizione Lavori / Ricambi *' : 'Description *' }}</label>
              <input v-model="maintenanceForm.description" type="text" required :placeholder="currentLang === 'it' ? 'es. Cambio olio motore e filtro gasolio' : 'e.g. Oil and fuel filter change'" />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div v-if="maintenanceAssetChoice.startsWith('tractor:')">
              <label>{{ currentLang === 'it' ? 'Ore Mezzo Attuali' : 'Hours at Maintenance' }}</label>
              <input v-model.number="maintenanceForm.hours_at_maintenance" type="number" step="0.5" min="0" />
            </div>
            <div v-if="maintenanceAssetChoice.startsWith('tractor:') && maintenanceForm.maintenance_type === 'service'">
              <label>{{ currentLang === 'it' ? 'Prossimo Tagliando (ore)' : 'Next Service (hours)' }}</label>
              <input v-model.number="maintenanceForm.next_service_hours" type="number" step="1" min="0" placeholder="es. 500" />
            </div>
            <div v-if="['inspection', 'insurance', 'calibration'].includes(maintenanceForm.maintenance_type)">
              <label>{{ currentLang === 'it' ? 'Nuova Data Scadenza' : 'Next Due Date' }}</label>
              <input v-model="maintenanceForm.next_due_date" type="date" />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1.5fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Costo (€)' : 'Cost (€)' }}</label>
              <input v-model.number="maintenanceForm.cost_eur" type="number" step="0.01" min="0" placeholder="es. 145.00" />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Officina / Fornitore' : 'Provider / Workshop' }}</label>
              <input v-model="maintenanceForm.provider" type="text" :placeholder="currentLang === 'it' ? 'es. Officina Rossi / Fai-da-te' : 'e.g. Local Workshop / DIY'" />
            </div>
          </div>

          <div v-if="!editingMaintenanceId" style="display: flex; align-items: center; gap: 8px; margin-bottom: 12px;">
            <input type="checkbox" id="updateMachineryCb" v-model="maintenanceForm.update_machinery" style="width: auto; margin: 0; cursor: pointer;" />
            <label for="updateMachineryCb" style="margin: 0; font-size: 13px; cursor: pointer; color: var(--primary-dark);">
              {{ currentLang === 'it' ? 'Aggiorna automaticamente scadenza / ore tagliando sulla scheda del mezzo' : 'Automatically update next due date / service hours on machinery' }}
            </label>
          </div>

          <div style="margin-bottom: 16px;">
            <label>{{ t('fieldNotes') || 'Note' }}</label>
            <textarea v-model="maintenanceForm.notes" rows="2" style="width: 100%; border: 1px solid var(--border); border-radius: var(--radius-sm); padding: 8px; outline: none; background: white; resize: vertical;"></textarea>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <Button type="button" variant="outline" @click="showMaintenanceModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSave') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
</template>
