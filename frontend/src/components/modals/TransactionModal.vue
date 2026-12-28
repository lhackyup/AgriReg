<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'

const {
  availableModalFinanceCategories,
  currentLang,
  editingTransactionId,
  onTransactionTypeChange,
  plots,
  showTransactionModal,
  submitTransaction,
  t,
  transactionForm
} = inject('agrireg')
</script>

<template>
    <Dialog v-model:open="showTransactionModal">
      <DialogContent class="max-w-[560px]">
        <DialogHeader>
          <DialogTitle>
          💶 {{ editingTransactionId ? (currentLang === 'it' ? 'Modifica Movimento' : 'Edit Entry') : (currentLang === 'it' ? 'Registra Movimento' : 'Log Financial Entry') }}
          </DialogTitle>
        </DialogHeader>

        <form @submit.prevent="submitTransaction">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Tipo Movimento *' : 'Type *' }}</label>
              <select v-model="transactionForm.transaction_type" @change="onTransactionTypeChange" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option value="expense">🔴 {{ currentLang === 'it' ? 'Uscita / Spesa' : 'Expense' }}</option>
                <option value="income">🟢 {{ currentLang === 'it' ? 'Entrata / Ricavo' : 'Income' }}</option>
              </select>
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Data *' : 'Date *' }}</label>
              <input v-model="transactionForm.transaction_date" type="date" required />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1.4fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Categoria *' : 'Category *' }}</label>
              <select v-model="transactionForm.category" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option v-for="cat in availableModalFinanceCategories" :key="cat.value" :value="cat.value">
                  {{ cat.icon }} {{ currentLang === 'it' ? cat.it : cat.en }}
                </option>
              </select>
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Importo (€) *' : 'Amount (€) *' }}</label>
              <input v-model.number="transactionForm.amount_eur" type="number" step="0.01" min="0.01" required placeholder="es. 120.00" />
            </div>
          </div>

          <div style="margin-bottom: 12px;">
            <label>{{ currentLang === 'it' ? 'Descrizione *' : 'Description *' }}</label>
            <input v-model="transactionForm.description" type="text" required :placeholder="currentLang === 'it' ? 'es. Molitura olive, Acquisto gasolio, Vendita olio...' : 'e.g. Olive milling, Fuel, Oil sale...'" />
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Appezzamento (opzionale)' : 'Plot (optional)' }}</label>
              <select v-model="transactionForm.plot_id" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                <option value="">{{ currentLang === 'it' ? '-- Nessuno / Generale --' : '-- None / General --' }}</option>
                <option v-for="p in plots" :key="p.id" :value="p.id">{{ p.name }}</option>
              </select>
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Coltura / Prodotto (opzionale)' : 'Crop / Product (optional)' }}</label>
              <input v-model="transactionForm.crop_name" type="text" :placeholder="currentLang === 'it' ? 'es. Olive, Vino, Orto...' : 'e.g. Olives, Wine...'" />
            </div>
          </div>

          <div style="margin-bottom: 12px;">
            <label>{{ transactionForm.transaction_type === 'income' ? (currentLang === 'it' ? 'Cliente / Acquirente' : 'Customer') : (currentLang === 'it' ? 'Fornitore / Frantoio' : 'Supplier') }}</label>
            <input v-model="transactionForm.counterparty" type="text" :placeholder="currentLang === 'it' ? 'es. Consorzio Agrario, Frantoio Rossi...' : 'e.g. Local Co-op'" />
          </div>

          <div style="margin-bottom: 16px;">
            <label>{{ t('fieldNotes') || 'Note' }}</label>
            <textarea v-model="transactionForm.notes" rows="2" style="width: 100%; border: 1px solid var(--border); border-radius: var(--radius-sm); padding: 8px; outline: none; background: white; resize: vertical;"></textarea>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <Button type="button" variant="outline" @click="showTransactionModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSave') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
</template>
