<script setup>
import { inject } from 'vue'

const {
  activateLicense,
  currentLang,
  currentUser,
  farmForm,
  farms,
  licenseChecking,
  licenseError,
  licenseKeyInput,
  licenseStatus,
  licenseValid,
  logout,
  submitFarm,
  t,
  token
} = inject('agrireg')
</script>

<template>
  <div v-if="token && !licenseValid" class="license-wall-wrapper" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; background: radial-gradient(circle at center, #1b4324, #0a1c10); padding: 20px; box-sizing: border-box; font-family: 'Outfit', sans-serif;">
    <div class="glass-panel animated-fade-in" style="width: 100%; max-width: 460px; padding: 36px; border-radius: 16px; border: 1px solid rgba(255,255,255,0.1); backdrop-filter: blur(16px); background: rgba(255, 255, 255, 0.05); color: white; box-shadow: 0 10px 40px rgba(0,0,0,0.3);">
      
      <!-- Top header with lock icon -->
      <div style="text-align: center; margin-bottom: 24px;">
        <div style="background: rgba(249, 168, 37, 0.1); width: 64px; height: 64px; display: inline-flex; align-items: center; justify-content: center; border-radius: 50%; margin-bottom: 16px; border: 1px solid rgba(249, 168, 37, 0.25);">
          <svg viewBox="0 0 24 24" width="32" height="32" stroke="var(--secondary)" stroke-width="2" fill="none" stroke-linecap="round" stroke-linejoin="round">
            <rect x="3" y="11" width="18" height="11" rx="2" ry="2"/>
            <path d="M7 11V7a5 5 0 0 1 10 0v4"/>
          </svg>
        </div>
        <h2 style="font-size: 24px; font-weight: 700; margin: 0; color: white;">
          {{ currentLang === 'it' ? 'Licenza Richiesta' : 'License Required' }}
        </h2>
        <p style="font-size: 13px; color: #94a3b8; margin-top: 4px;">
          {{ licenseStatus === 'trial_expired' 
            ? (currentLang === 'it' ? 'Il periodo di prova gratuito di 14 giorni è scaduto.' : 'Your 14-day free trial has expired.')
            : (currentLang === 'it' ? 'Questa istanza di AgriReg richiede un codice licenza.' : 'This instance of AgriReg requires a license key.')
          }}
        </p>
      </div>

      <!-- Error alert -->
      <div v-if="licenseError" style="background: rgba(239, 83, 80, 0.15); color: #ff8a80; border: 1px solid rgba(239, 83, 80, 0.3); padding: 12px; border-radius: 8px; font-size: 13px; margin-bottom: 20px; line-height: 1.4; text-align: center;">
        {{ licenseError }}
      </div>

      <!-- Form for Activation -->
      <form @submit.prevent="activateLicense" style="display: flex; flex-direction: column; gap: 16px; margin-bottom: 24px;">
        <div>
          <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: rgba(255,255,255,0.8);">
            {{ currentLang === 'it' ? 'Chiave di Licenza Lemon Squeezy' : 'Lemon Squeezy License Key' }} *
          </label>
          <input type="text" v-model="licenseKeyInput" placeholder="XXXX-XXXX-XXXX-XXXX" required :disabled="licenseChecking" style="width: 100%; padding: 12px; border-radius: 8px; border: 1px solid rgba(255,255,255,0.15); background: rgba(0,0,0,0.3); color: white; font-family: monospace; font-size: 14px; text-transform: uppercase; text-align: center; letter-spacing: 1px;" />
        </div>
        <button type="submit" class="btn-accent" :disabled="licenseChecking || !licenseKeyInput" style="width: 100%; font-size: 15px; font-weight: 700; padding: 12px; border-radius: 8px;">
          <span v-if="licenseChecking">{{ currentLang === 'it' ? 'Verifica in corso...' : 'Verifying...' }}</span>
          <span v-else>{{ currentLang === 'it' ? 'Attiva Applicazione' : 'Activate Application' }}</span>
        </button>
      </form>

      <!-- Purchase / Action options -->
      <div style="display: flex; flex-direction: column; gap: 10px; border-top: 1px solid rgba(255,255,255,0.1); padding-top: 20px; text-align: center;">
        <p style="font-size: 13px; color: #94a3b8; margin-bottom: 6px;">
          {{ currentLang === 'it' ? 'Non hai ancora una chiave?' : 'Don\'t have a key yet?' }}
        </p>
        <button @click="window.open('https://lemonsqueezy.com', '_blank')" class="btn-secondary" style="width: 100%; padding: 10px; font-size: 14px; border-radius: 8px; background: rgba(255,255,255,0.06); border-color: rgba(255,255,255,0.15); color: white;">
          {{ currentLang === 'it' ? 'Acquista Licenza' : 'Purchase License' }}
        </button>
        <button @click="logout" style="background: none; border: none; color: rgba(255,255,255,0.5); font-size: 13px; text-decoration: underline; margin-top: 10px; cursor: pointer;">
          {{ currentLang === 'it' ? 'Disconnetti account' : 'Logout from account' }}
        </button>
      </div>

    </div>
  </div>
    <div v-else-if="currentUser && currentUser.role === 'admin' && farms.length === 0" class="setup-farm-container" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; width: 100%; background: radial-gradient(circle at center, #1b4324, #0a1c10); padding: 20px; box-sizing: border-box;">
      <div class="glass-panel animated-fade-in" style="width: 100%; max-width: 500px; padding: 32px; color: white;">
        <h2 style="color: var(--secondary); margin-bottom: 12px; text-align: center;">{{ t('setupFirstFarmTitle') }}</h2>
        <p style="font-size: 14px; color: rgba(255,255,255,0.8); margin-bottom: 24px; text-align: center; line-height: 1.5;">
          {{ t('setupFirstFarmDesc') }}
        </p>
        
        <form @submit.prevent="submitFarm">
          <div style="margin-bottom: 12px;">
            <label style="color: white; display: block; margin-bottom: 6px;">{{ currentLang === 'it' ? 'Profilo Gestione *' : 'Farm Profile Type *' }}</label>
            <select v-model="farmForm.farm_type" style="width: 100%; padding: 10px; border-radius: 6px; background: rgba(0,0,0,0.35); color: white; border: 1px solid rgba(255,255,255,0.2);">
              <option value="professional" style="color: #0f172a;">🏢 {{ currentLang === 'it' ? 'Azienda Professionale (P.IVA, SIAN, FIR)' : 'Professional Farm' }}</option>
              <option value="hobbyist" style="color: #0f172a;">🌿 {{ currentLang === 'it' ? 'Hobbista / Uso Privato (Semplificato)' : 'Hobbyist / Private Use (Simplified)' }}</option>
            </select>
          </div>
          <div style="margin-bottom: 12px;">
            <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldCompName') }} *</label>
            <input v-model="farmForm.company_name" type="text" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
          </div>
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label style="color: white; display: block; margin-bottom: 6px;">
                {{ t('fieldVat') }} <span v-if="farmForm.farm_type !== 'hobbyist'">*</span>
                <span v-else style="font-size: 11px; opacity: 0.75;">({{ currentLang === 'it' ? 'opzionale' : 'optional' }})</span>
              </label>
              <input v-model="farmForm.vat_number" type="text" :required="farmForm.farm_type !== 'hobbyist'" style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
            </div>
            <div>
              <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldTaxCode') }}</label>
              <input v-model="farmForm.tax_code" type="text" style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
            </div>
          </div>
          <div style="margin-bottom: 12px;">
            <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldOwner') }} *</label>
            <input v-model="farmForm.owner_name" type="text" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
          </div>
          <div style="margin-bottom: 12px;">
            <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldAddress') }}</label>
            <input v-model="farmForm.address" type="text" style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
          </div>
          <div style="display: grid; grid-template-columns: 2fr 1fr 1fr; gap: 12px; margin-bottom: 24px;">
            <div>
              <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldMunicipality') }} *</label>
              <input v-model="farmForm.municipality" type="text" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
            </div>
            <div>
              <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldPostalCode') }} *</label>
              <input v-model="farmForm.postal_code" type="text" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
            </div>
            <div>
              <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldProvince') }} *</label>
              <input v-model="farmForm.province" type="text" maxlength="2" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
            </div>
          </div>
          <div style="display: flex; gap: 12px;">
            <button type="button" @click="logout" class="btn-secondary" style="flex: 1; border: 1px solid rgba(255,255,255,0.2); color: white; background: rgba(255,255,255,0.1)">↩️ {{ t('btnLogout') }}</button>
            <button type="submit" class="btn-primary" style="flex: 2;">💾 {{ t('btnSave') }}</button>
          </div>
        </form>
      </div>
    </div>
    <div v-else class="no-farms-container" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; width: 100%; background: radial-gradient(circle at center, #5c2a2a, #230b0b); padding: 20px; box-sizing: border-box;">
      <div class="glass-panel animated-fade-in" style="width: 100%; max-width: 450px; padding: 32px; color: white; text-align: center; border-color: rgba(239, 83, 80, 0.4);">
        <svg viewBox="0 0 24 24" width="64" height="64" fill="none" stroke="#ff8a80" stroke-width="2" style="margin-bottom: 20px; display: inline-block;">
          <circle cx="12" cy="12" r="10"></circle>
          <line x1="12" y1="8" x2="12" y2="12"></line>
          <line x1="12" y1="16" x2="12.01" y2="16"></line>
        </svg>
        <h2 style="color: #ff8a80; margin-bottom: 12px;">{{ t('noFarmsUserTitle') }}</h2>
        <p style="font-size: 14px; color: rgba(255,255,255,0.8); margin-bottom: 28px; line-height: 1.6;">
          {{ t('noFarmsUserDesc') }}
        </p>
        <button @click="logout" class="btn-primary" style="background: linear-gradient(135deg, #d84315 0%, #ab2200 100%); box-shadow: 0 4px 12px rgba(216,67,21,0.3); width: 100%;">
          ↩️ {{ t('btnLogout') }}
        </button>
      </div>
    </div>
</template>
