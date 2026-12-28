<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'

const {
  currentLang,
  currentUser,
  editFarmForm,
  farmForm,
  farms,
  mcpAbort,
  mcpConfirmPassword,
  mcpError,
  mcpNewPassword,
  mcpSubmitting,
  saveUser,
  showEditFarmModal,
  showFarmModal,
  showMustChangePasswordModal,
  showUserModal,
  submitEditFarm,
  submitFarm,
  submitPasswordChange,
  t,
  userForm
} = inject('agrireg')
</script>

<template>
    <Dialog v-model:open="showFarmModal">
      <DialogContent class="max-w-[520px]">
        <DialogHeader>
          <DialogTitle>{{ t('modalFarmTitle') }}</DialogTitle>
        </DialogHeader>
        <form @submit.prevent="submitFarm" class="space-y-3">
          <div>
            <label>{{ currentLang === 'it' ? 'Profilo Gestione' : 'Farm Profile Type' }}</label>
            <select v-model="farmForm.farm_type" class="w-full p-2 border border-border rounded-md bg-white">
              <option value="professional">🏢 {{ currentLang === 'it' ? 'Azienda Professionale (P.IVA, SIAN, FIR)' : 'Professional Farm' }}</option>
              <option value="hobbyist">🌿 {{ currentLang === 'it' ? 'Hobbista / Uso Privato (Semplificato)' : 'Hobbyist / Private Use (Simplified)' }}</option>
            </select>
          </div>
          <div>
            <label>{{ t('fieldCompName') }}</label>
            <Input v-model="farmForm.company_name" type="text" required />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label>{{ t('fieldVat') }} <span v-if="farmForm.farm_type === 'hobbyist'" class="text-xs text-muted-foreground">({{ currentLang === 'it' ? 'opzionale' : 'optional' }})</span></label>
              <Input v-model="farmForm.vat_number" type="text" :required="farmForm.farm_type !== 'hobbyist'" />
            </div>
            <div>
              <label>{{ t('fieldTaxCode') }}</label>
              <Input v-model="farmForm.tax_code" type="text" />
            </div>
          </div>
          <div>
            <label>{{ t('fieldOwner') }}</label>
            <Input v-model="farmForm.owner_name" type="text" required />
          </div>
          <div>
            <label>{{ t('fieldAddress') }}</label>
            <Input v-model="farmForm.address" type="text" />
          </div>
          <div class="grid grid-cols-[2fr_1fr_1fr] gap-3">
            <div>
              <label>{{ t('fieldMunicipality') }}</label>
              <Input v-model="farmForm.municipality" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldPostalCode') }}</label>
              <Input v-model="farmForm.postal_code" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldProvince') }}</label>
              <Input v-model="farmForm.province" type="text" maxlength="2" required />
            </div>
          </div>
          <div class="flex justify-end gap-3 pt-3">
            <Button type="button" variant="outline" @click="showFarmModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSaveProfile') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
    <Dialog v-model:open="showEditFarmModal">
      <DialogContent class="max-w-[520px]">
        <DialogHeader>
          <DialogTitle>{{ t('modalEditFarmTitle') }}</DialogTitle>
        </DialogHeader>
        <form @submit.prevent="submitEditFarm" class="space-y-3">
          <div>
            <label>{{ currentLang === 'it' ? 'Profilo Gestione' : 'Farm Profile Type' }}</label>
            <select v-model="editFarmForm.farm_type" class="w-full p-2 border border-border rounded-md bg-white">
              <option value="professional">🏢 {{ currentLang === 'it' ? 'Azienda Professionale (P.IVA, SIAN, FIR)' : 'Professional Farm' }}</option>
              <option value="hobbyist">🌿 {{ currentLang === 'it' ? 'Hobbista / Uso Privato (Semplificato)' : 'Hobbyist / Private Use (Simplified)' }}</option>
            </select>
          </div>
          <div>
            <label>{{ t('fieldCompName') }}</label>
            <Input v-model="editFarmForm.company_name" type="text" required />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label>{{ t('fieldVat') }} <span v-if="editFarmForm.farm_type === 'hobbyist'" class="text-xs text-muted-foreground">({{ currentLang === 'it' ? 'opzionale' : 'optional' }})</span></label>
              <Input v-model="editFarmForm.vat_number" type="text" :required="editFarmForm.farm_type !== 'hobbyist'" />
            </div>
            <div>
              <label>{{ t('fieldTaxCode') }}</label>
              <Input v-model="editFarmForm.tax_code" type="text" />
            </div>
          </div>
          <div>
            <label>{{ t('fieldOwner') }}</label>
            <Input v-model="editFarmForm.owner_name" type="text" required />
          </div>
          <div>
            <label>{{ t('fieldAddress') }}</label>
            <Input v-model="editFarmForm.address" type="text" />
          </div>
          <div class="grid grid-cols-[2fr_1fr_1fr] gap-3">
            <div>
              <label>{{ t('fieldMunicipality') }}</label>
              <Input v-model="editFarmForm.municipality" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldPostalCode') }}</label>
              <Input v-model="editFarmForm.postal_code" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldProvince') }}</label>
              <Input v-model="editFarmForm.province" type="text" maxlength="2" required />
            </div>
          </div>
          <div class="flex justify-end gap-3 pt-3">
            <Button type="button" variant="outline" @click="showEditFarmModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSaveProfile') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
    <Dialog v-model:open="showUserModal">
      <DialogContent class="max-w-[460px]">
        <DialogHeader>
          <DialogTitle>{{ t('modalUserTitle') }}</DialogTitle>
        </DialogHeader>
        <form @submit.prevent="saveUser">
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldEmail') }}</label>
            <input v-model="userForm.email" type="email" :disabled="!!userForm.id" style="margin-top: 4px;" required />
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldPhone') }}</label>
            <input v-model="userForm.phone_number" type="text" style="margin-top: 4px;" required />
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldPassword') }} <span v-if="userForm.id" style="font-size: 11px; font-weight: normal; color: var(--text-light);">{{ t('fieldPasswordHelp') }}</span></label>
            <input v-model="userForm.password" type="password" autocomplete="new-password" :required="!userForm.id" style="margin-top: 4px;" />
          </div>
          <div style="margin-bottom: 16px;">
            <label>{{ t('fieldRole') }}</label>
            <select v-model="userForm.role" style="margin-top: 4px;" required>
              <option v-if="currentUser && currentUser.role === 'admin'" value="admin">Admin</option>
              <option v-if="currentUser && currentUser.role === 'admin'" value="owner">{{ t('roleOwner') }}</option>
              <option value="operator">{{ t('roleOperator') }}</option>
              <option value="read_only">{{ t('roleReadOnly') }}</option>
            </select>
          </div>
          <div style="margin-bottom: 16px; display: flex; align-items: center; gap: 8px;">
            <input type="checkbox" id="user-approved-checkbox" v-model="userForm.is_approved" style="width: auto; margin: 0; cursor: pointer;" />
            <label for="user-approved-checkbox" style="margin: 0; font-weight: 500; cursor: pointer; color: var(--text);">
              {{ currentLang === 'it' ? 'Account Approvato' : 'Account Approved' }}
            </label>
          </div>
          <div style="margin-bottom: 20px;">
            <label>{{ t('fieldFarms') }}</label>
            <div style="max-height: 120px; overflow-y: auto; border: 1px solid var(--border); border-radius: var(--radius-sm); padding: 8px; background: white; margin-top: 4px;">
              <div v-for="f in farms" :key="f.id" style="display: flex; align-items: center; gap: 8px; margin-bottom: 6px;">
                <input type="checkbox" :value="f.id" v-model="userForm.farm_ids" style="width: auto; margin: 0;" />
                <span style="font-size: 14px;">{{ f.company_name }}</span>
              </div>
              <p v-if="farms.length === 0" style="font-size: 12px; color: var(--text-light); margin: 0; font-style: italic;">No farms available</p>
            </div>
          </div>
          
          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <Button type="button" variant="outline" @click="showUserModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSave') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
    <div v-if="showMustChangePasswordModal" class="modal-overlay" role="dialog" aria-modal="true" :aria-label="currentLang === 'it' ? 'Cambio Password Obbligatorio' : 'Password Change Required'" style="z-index: 12000; background: rgba(0, 0, 0, 0.85); backdrop-filter: blur(8px);">
      <div class="modal-content glass-panel" style="width: 450px; padding: 30px; text-align: left; box-shadow: 0 20px 40px rgba(0,0,0,0.5);">
        <h2 style="color: var(--primary-dark); margin: 0 0 10px 0; font-size: 22px;">🔒 {{ currentLang === 'it' ? 'Cambio Password Obbligatorio' : 'Password Change Required' }}</h2>
        <p style="color: var(--text-light); font-size: 14px; margin-bottom: 20px; line-height: 1.5;">
          {{ currentLang === 'it' 
            ? 'Stai effettuando l\'accesso con le credenziali predefinite. Per motivi di sicurezza, devi impostare una nuova password personalizzata prima di poter utilizzare l\'applicazione.' 
            : 'You are logging in with the default credentials. For security reasons, you must set a new custom password before you can use the application.' 
          }}
        </p>

        <div v-if="mcpError" class="alert alert-danger" style="margin-bottom: 16px; padding: 10px; font-size: 13px; border-radius: 6px;">
          ⚠️ {{ mcpError }}
        </div>

        <form @submit.prevent="submitPasswordChange" style="display: flex; flex-direction: column; gap: 16px;">
          <div>
            <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: var(--text);">{{ currentLang === 'it' ? 'Nuova Password *' : 'New Password *' }}</label>
            <input type="password" v-model="mcpNewPassword" autocomplete="new-password" placeholder="••••••••" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid var(--border); background: rgba(255,255,255,0.05); color: var(--text);" />
            <small style="color: var(--text-light); display: block; margin-top: 4px;">
              {{ currentLang === 'it' ? 'Minimo 10 caratteri' : 'Minimum 10 characters' }}
            </small>
          </div>
          <div>
            <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: var(--text);">{{ currentLang === 'it' ? 'Conferma Nuova Password *' : 'Confirm New Password *' }}</label>
            <input type="password" v-model="mcpConfirmPassword" autocomplete="new-password" placeholder="••••••••" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid var(--border); background: rgba(255,255,255,0.05); color: var(--text);" />
          </div>

          <div style="display: flex; gap: 12px; justify-content: flex-end; margin-top: 10px;">
            <button type="button" @click="mcpAbort" class="btn-secondary" style="padding: 10px 20px;">
              ❌ Logout
            </button>
            <button type="submit" class="btn-primary" :disabled="mcpSubmitting" style="padding: 10px 20px; display: inline-flex; align-items: center; gap: 6px;">
              <span v-if="mcpSubmitting">⏳</span>
              <span>{{ currentLang === 'it' ? 'Aggiorna Password' : 'Update Password' }}</span>
            </button>
          </div>
        </form>
      </div>
    </div>
</template>
