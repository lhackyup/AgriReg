<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'

const {
  currentLang,
  editingWasteDisposalId,
  showWasteDisposalModal,
  submitWasteDisposal,
  t,
  wasteDisposalForm
} = inject('agrireg')
</script>

<template>
    <Dialog v-model:open="showWasteDisposalModal">
      <DialogContent class="max-w-[500px]">
        <DialogHeader>
          <DialogTitle>
            {{ editingWasteDisposalId ? (currentLang === 'it' ? 'Modifica Smaltimento Rifiuti' : 'Edit Waste Disposal') : (currentLang === 'it' ? 'Registra Smaltimento Rifiuti' : 'Log Waste Disposal') }}
          </DialogTitle>
        </DialogHeader>
        <form @submit.prevent="submitWasteDisposal">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Data Smaltimento *' : 'Disposal Date *' }}</label>
              <input v-model="wasteDisposalForm.disposal_date" type="date" required />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Codice CER *' : 'EWC Code *' }}</label>
              <input 
                v-model="wasteDisposalForm.cer_code" 
                type="text" 
                placeholder="es: 15 01 10*" 
                required 
                list="cer-suggestions"
              />
              <datalist id="cer-suggestions">
                <option value="15 01 10*">15 01 10* (Imballaggi fitosanitari / pericolosi)</option>
                <option value="13 02 08*">13 02 08* (Oli esausti da motori/ingranaggi)</option>
                <option value="15 02 02*">15 02 02* (Filtri olio, stracci contaminati)</option>
                <option value="16 06 01*">16 06 01* (Batterie al piombo)</option>
                <option value="15 01 02">15 01 02 (Imballaggi in plastica non contaminati)</option>
                <option value="02 01 08*">02 01 08* (Rifiuti agrochimici contenenti sostanze pericolose)</option>
              </datalist>
            </div>
          </div>

          <div style="margin-bottom: 12px;">
            <label>{{ currentLang === 'it' ? 'Descrizione Rifiuto *' : 'Waste Description *' }}</label>
            <input v-model="wasteDisposalForm.waste_description" type="text" placeholder="es: Imballaggi vuoti in plastica bonificati" required />
          </div>

          <div style="display: grid; grid-template-columns: 2fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Quantità *' : 'Quantity *' }}</label>
              <input v-model="wasteDisposalForm.quantity" type="number" step="0.01" min="0.01" required />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Unità *' : 'Unit *' }}</label>
              <select v-model="wasteDisposalForm.unit_of_measure" required>
                <option value="kg">kg</option>
                <option value="litri">litri</option>
                <option value="ton">ton</option>
              </select>
            </div>
          </div>

          <div style="margin-bottom: 12px;">
            <label>{{ currentLang === 'it' ? 'Numero Formulario FIR *' : 'FIR Form Number *' }}</label>
            <input v-model="wasteDisposalForm.fir_number" type="text" placeholder="es: FIR-2026-0987" required />
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Trasportatore Autorizzato *' : 'Authorized Carrier *' }}</label>
              <input v-model="wasteDisposalForm.carrier_name" type="text" placeholder="es: EcoServizi Srl" required />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Destinatario/Impianto *' : 'Disposal Site *' }}</label>
              <input v-model="wasteDisposalForm.disposal_site" type="text" placeholder="es: Impianto EcoRecuperi" required />
            </div>
          </div>

          <div style="margin-bottom: 20px;">
            <label>{{ t('fieldNotes') || 'Note' }}</label>
            <textarea v-model="wasteDisposalForm.notes" rows="2" style="width: 100%; border: 1px solid var(--border); border-radius: var(--radius-sm); padding: 8px; outline: none; background: white; resize: vertical;"></textarea>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <Button type="button" variant="outline" @click="showWasteDisposalModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSave') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
</template>
