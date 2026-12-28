<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Plus } from 'lucide-vue-next'

const {
  activeFarm,
  activeTab,
  copyMcpText,
  createMcpToken,
  currentLang,
  currentUser,
  deleteUser,
  downloadBarcodeExample,
  editUser,
  emailSettings,
  emailSettingsError,
  emailSettingsSuccess,
  eppoImporting,
  farms,
  handleBarcodeCSVUpload,
  handleCSVUpload,
  handleEppoXmlUpload,
  isHobbyist,
  lastEppoImportDate,
  lastEppoImportFilename,
  lastImportDate,
  lastImportFilename,
  mcpEndpointUrl,
  mcpTokenForm,
  mcpTokens,
  newlyCreatedMcpToken,
  openAddUserModal,
  openEditFarmModal,
  register,
  removeUserFromFarm,
  revokeMcpToken,
  saveEmailSettings,
  saveSelfRegistration,
  savingEmailSettings,
  savingSelfRegistration,
  selfRegError,
  selfRegSuccess,
  selfRegistrationEnabled,
  showFarmModal,
  t,
  token,
  totalEPPOCount,
  totalPesticidesCount,
  triggerPesticidesImport,
  users
} = inject('agrireg')
</script>

<template>
      <div v-if="activeTab === 'admin_mcp' && currentUser && currentUser.role !== 'admin' && currentUser.role === 'owner'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">
              🤖 {{ currentLang === 'it' ? 'Server MCP & Token di Accesso' : 'MCP Server & Personal Access Tokens' }}
            </h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ currentLang === 'it' ? 'Collega AgriReg a Gemini CLI, Antigravity o altri client LLM tramite Personal Access Token sicuri (sola lettura o lettura/scrittura)' : 'Connect AgriReg to Gemini CLI, Antigravity or other LLM clients via secure Personal Access Tokens' }}
            </p>
          </div>
        </div>

        <div style="display: flex; flex-direction: column; gap: 24px;">
          <!-- Newly created token banner -->
          <div v-if="newlyCreatedMcpToken" class="glass-panel" style="border: 2px solid #16A34A; background: #F0FDF4; padding: 20px;">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
              <strong style="color: #14532D; font-size: 15px;">🔑 {{ currentLang === 'it' ? 'Nuovo Token MCP creato (copialo ora, non sarà più visibile!)' : 'New MCP Token created (copy it now, it will not be shown again!)' }}</strong>
              <button type="button" @click="newlyCreatedMcpToken = ''" style="background: none; border: none; cursor: pointer; font-size: 16px;">✖️</button>
            </div>
            <div style="display: flex; gap: 10px; align-items: center; flex-wrap: wrap; margin-bottom: 12px;">
              <code style="flex: 1; padding: 10px 12px; background: white; border: 1px solid #BBF7D0; border-radius: 6px; font-size: 13px; word-break: break-all; color: #0F172A;">{{ newlyCreatedMcpToken }}</code>
              <button type="button" @click="copyMcpText(newlyCreatedMcpToken)" class="btn-primary" style="margin: 0;">📋 {{ currentLang === 'it' ? 'Copia Token' : 'Copy Token' }}</button>
            </div>
            <div style="font-size: 12.5px; color: #166534;">
              <strong>{{ currentLang === 'it' ? 'Configurazione client MCP (Streamable HTTP):' : 'MCP Client config (Streamable HTTP):' }}</strong>
              <pre style="margin-top: 6px; padding: 10px; background: #0F172A; color: #E2E8F0; border-radius: 6px; font-size: 12px; overflow-x: auto;">{
  "url": "{{ mcpEndpointUrl }}",
  "headers": {
    "Authorization": "Bearer {{ newlyCreatedMcpToken }}"
  }
}</pre>
            </div>
          </div>

          <!-- Create Token Form -->
          <div class="glass-panel">
            <h2 style="color: var(--primary-dark); margin: 0 0 14px 0;">➕ {{ currentLang === 'it' ? 'Genera Nuovo Token MCP' : 'Generate New MCP Token' }}</h2>
            <form @submit.prevent="createMcpToken" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 14px; align-items: end;">
              <div>
                <label>{{ currentLang === 'it' ? 'Nome / Client *' : 'Name / Client *' }}</label>
                <input v-model="mcpTokenForm.name" type="text" required placeholder="es. Gemini CLI, Antigravity" />
              </div>
              <div>
                <label>{{ currentLang === 'it' ? 'Permessi (Scope)' : 'Scope' }}</label>
                <select v-model="mcpTokenForm.scope" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                  <option value="read_only">👁️ {{ currentLang === 'it' ? 'Sola Lettura (read_only)' : 'Read Only' }}</option>
                  <option value="read_write">✏️ {{ currentLang === 'it' ? 'Lettura e Inserimento (read_write)' : 'Read & Write (Add)' }}</option>
                </select>
              </div>
              <div>
                <label>{{ currentLang === 'it' ? 'Azienda (opzionale)' : 'Farm (optional)' }}</label>
                <select v-model="mcpTokenForm.farm_id" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                  <option value="">{{ currentLang === 'it' ? 'Tutte le mie aziende' : 'All my farms' }}</option>
                  <option v-for="f in farms" :key="f.id" :value="f.id">{{ f.company_name }}</option>
                </select>
              </div>
              <div>
                <label>{{ currentLang === 'it' ? 'Scadenza' : 'Expiration' }}</label>
                <select v-model.number="mcpTokenForm.expires_days" style="width: 100%; padding: 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white;">
                  <option :value="30">30 {{ currentLang === 'it' ? 'giorni' : 'days' }}</option>
                  <option :value="90">90 {{ currentLang === 'it' ? 'giorni' : 'days' }}</option>
                  <option :value="365">1 {{ currentLang === 'it' ? 'anno' : 'year' }}</option>
                  <option :value="0">{{ currentLang === 'it' ? 'Nessuna scadenza' : 'Never' }}</option>
                </select>
              </div>
              <div>
                <button type="submit" class="btn-primary" style="width: 100%; margin: 0;">🔑 {{ currentLang === 'it' ? 'Genera Token' : 'Generate Token' }}</button>
              </div>
            </form>
            <p style="font-size: 12.5px; color: var(--text-light); margin-top: 12px; margin-bottom: 0;">
              Endpoint MCP: <code>{{ mcpEndpointUrl }}</code> — {{ currentLang === 'it' ? 'I token read_write permettono di interrogare e aggiungere dati (Diario, Raccolte, Bilancio, Manutenzioni), mai di eliminare record.' : 'read_write tokens allow querying and adding records, never deleting.' }}
            </p>
          </div>

          <!-- Active Tokens Table -->
          <div class="glass-panel">
            <h2 style="color: var(--primary-dark); margin: 0 0 14px 0;">📋 {{ currentLang === 'it' ? 'Token Attivi' : 'Active Tokens' }}</h2>
            <div tabindex="0" role="region" aria-label="Tabella dati" class="table-responsive">
              <table>
                <thead>
                  <tr>
                    <th>{{ currentLang === 'it' ? 'Nome' : 'Name' }}</th>
                    <th>{{ currentLang === 'it' ? 'Prefisso' : 'Prefix' }}</th>
                    <th>Scope</th>
                    <th>{{ currentLang === 'it' ? 'Azienda' : 'Farm' }}</th>
                    <th>{{ currentLang === 'it' ? 'Ultimo Utilizzo' : 'Last Used' }}</th>
                    <th>{{ currentLang === 'it' ? 'Scadenza' : 'Expires' }}</th>
                    <th>{{ t('colActions') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="tk in mcpTokens" :key="tk.id">
                    <td><strong>{{ tk.name }}</strong></td>
                    <td><code>{{ tk.token_prefix }}...</code></td>
                    <td>
                      <span class="badge" :class="tk.scope === 'read_write' ? 'badge-warning' : 'badge-success'">
                        {{ tk.scope }}
                      </span>
                    </td>
                    <td>{{ tk.farm_id ? (farms.find(f => f.id === tk.farm_id)?.company_name || tk.farm_id) : (currentLang === 'it' ? 'Tutte' : 'All') }}</td>
                    <td>{{ tk.last_used_at || '—' }}</td>
                    <td>{{ tk.expires_at || (currentLang === 'it' ? 'Mai' : 'Never') }}</td>
                    <td>
                      <button @click="revokeMcpToken(tk.id)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="currentLang === 'it' ? 'Revoca Token' : 'Revoke Token'">🗑️</button>
                    </td>
                  </tr>
                  <tr v-if="mcpTokens.length === 0">
                    <td colspan="7" style="text-align: center; padding: 24px; color: var(--text-light);">
                      {{ currentLang === 'it' ? 'Nessun token MCP generato.' : 'No MCP tokens generated yet.' }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
      <div v-if="activeTab === 'settings' && currentUser && currentUser.role === 'admin'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">{{ t('settingsTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Sincronizzazione Open Data ministeriali, codici EPPO ed email' : 'Ministry Open Data sync, EPPO codes and email configuration' }}</p>
          </div>
        </div>
        

        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 320px), 1fr)); gap: 30px;">
          <!-- Dataset loader (Sinistra) -->
          <div class="glass-panel" style="display: flex; flex-direction: column; gap: 20px;">
            <div v-if="currentUser && currentUser.role === 'admin'">
              <h2 style="color: var(--primary-dark); margin-bottom: 8px;">{{ t('openDataImporterLabel') }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin-bottom: 12px;">
                {{ t('importerDesc') }}
              </p>
              <button @click="triggerPesticidesImport" class="btn-primary" style="width: 100%;">
                🔄 {{ t('btnImportOpenData') }}
              </button>
            </div>
            
            <div v-if="currentUser && currentUser.role === 'admin'" style="border-top: 1px solid var(--border); padding-top: 16px;">
              <h3 style="color: var(--primary-dark); margin-bottom: 8px; font-size: 15px;">{{ t('importerInstructionsTitle') }}</h3>
              <p style="color: var(--text-light); font-size: 13px; margin-bottom: 12px; line-height: 1.4;">
                {{ t('importerInstructionsDesc') }}
              </p>
              <ul style="font-size: 13px; color: var(--text-light); padding-left: 20px; margin-bottom: 16px; line-height: 1.5;">
                <li style="margin-bottom: 6px;">
                  <span v-html="t('importerStep1', { link: '<a href=\'https://www.dati.salute.gov.it/dataset/fitosanitari.jsp\' target=\'_blank\' style=\'color: var(--primary); text-decoration: underline;\'>dati.salute.gov.it</a>' })"></span>
                </li>
                <li style="margin-bottom: 6px;">{{ t('importerStep2') }}</li>
                <li style="margin-bottom: 6px;">{{ t('importerStep3') }}</li>
              </ul>
              
              <!-- File Upload Form -->
              <div style="display: flex; flex-direction: column; gap: 8px;">
                <label class="btn-secondary" style="display: inline-flex; align-items: center; justify-content: center; gap: 8px; cursor: pointer; padding: 10px; text-align: center; margin: 0;">
                  📁 {{ t('btnUploadCSV') }}
                  <input type="file" accept=".csv" @change="handleCSVUpload" style="display: none;" />
                </label>
              </div>
            </div>
            
            <div style="margin-top: auto; border-top: 1px solid var(--border); padding-top: 16px; display: flex; flex-direction: column; gap: 8px;">
              <p style="font-size: 20px; font-weight: 700; color: var(--primary); margin: 0;">{{ t('registeredProductsCount', { count: totalPesticidesCount }) }}</p>
              <div v-if="lastImportDate" style="font-size: 12px; color: var(--text-light); line-height: 1.4; border-top: 1px dashed var(--border); padding-top: 8px; margin-top: 4px;">
                <div><strong>{{ t('lastImportDateLabel') }}</strong> {{ lastImportDate }}</div>
                <div style="word-break: break-all; margin-top: 2px;"><strong>{{ t('lastImportFileLabel') }}</strong> {{ lastImportFilename }}</div>
              </div>
            </div>
          </div>

          <!-- EPPO XML Importer (Centro) -->
          <div class="glass-panel" style="display: flex; flex-direction: column; gap: 20px;">
            <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')">
              <h2 style="color: var(--primary-dark); margin-bottom: 8px;">{{ t('eppoImporterTitle') }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin-bottom: 12px; line-height: 1.4;">
                {{ t('eppoImporterDesc') }}
              </p>
              
              
              <div style="border-top: 1px solid var(--border); padding-top: 16px; margin-bottom: 16px;">
                <h3 style="color: var(--primary-dark); margin-bottom: 8px; font-size: 15px;">{{ t('eppoImporterInstructionsTitle') }}</h3>
                <p style="color: var(--text-light); font-size: 13px; margin-bottom: 12px; line-height: 1.4;">
                  {{ t('eppoImporterInstructionsDesc') }}
                </p>
                <ul style="font-size: 13px; color: var(--text-light); padding-left: 20px; margin-bottom: 16px; line-height: 1.5;">
                  <li style="margin-bottom: 6px;">
                    <span v-html="t('eppoStep1', { link: '<a href=\'https://data.eppo.int/\' target=\'_blank\' style=\'color: var(--primary); text-decoration: underline;\'>data.eppo.int</a>' })"></span>
                  </li>
                  <li style="margin-bottom: 6px;">{{ t('eppoStep2') }}</li>
                  <li style="margin-bottom: 6px;">{{ t('eppoStep3') }}</li>
                  <li style="margin-bottom: 6px;">{{ t('eppoStep4') }}</li>
                  <li style="margin-bottom: 6px;">{{ t('eppoStep5') }}</li>
                  <li style="margin-bottom: 6px;">{{ t('eppoStep6') }}</li>
                </ul>
              </div>

              <div>
                <!-- Pulsante per caricare file XML -->
                <label class="btn-secondary" :class="{ disabled: eppoImporting }" style="display: inline-flex; align-items: center; justify-content: center; gap: 8px; cursor: pointer; padding: 10px; text-align: center; margin: 0; width: 100%;">
                  📤 {{ t('btnUploadXmlEppo') }}
                  <input type="file" accept=".xml" :disabled="eppoImporting" @change="handleEppoXmlUpload" style="display: none;" />
                </label>
              </div>

              <!-- Loading / Feedback di avanzamento -->
              <div v-if="eppoImporting" style="margin-top: 15px; padding: 12px; background: rgba(46, 125, 50, 0.05); border: 1px solid rgba(46, 125, 50, 0.1); border-radius: 6px; font-size: 13px; color: var(--primary-dark); text-align: center;">
                <div class="spinner" style="margin-bottom: 6px;">⏳</div>
                {{ t('importingEppo') }}
              </div>
            </div>

            <div style="margin-top: auto; border-top: 1px solid var(--border); padding-top: 16px; display: flex; flex-direction: column; gap: 8px;">
              <p style="font-size: 20px; font-weight: 700; color: var(--primary); margin: 0;">
                {{ t('eppoCountLabel') }} {{ totalEPPOCount }}
              </p>
              <div v-if="lastEppoImportDate" style="font-size: 12px; color: var(--text-light); line-height: 1.4; border-top: 1px dashed var(--border); padding-top: 8px; margin-top: 4px;">
                <div><strong>{{ t('lastImportDateLabel') }}</strong> {{ lastEppoImportDate }}</div>
                <div style="word-break: break-all; margin-top: 2px;"><strong>{{ t('lastImportFileLabel') }}</strong> {{ lastEppoImportFilename }}</div>
              </div>
            </div>
          </div>

          <!-- Barcode CSV Importer (Destra) -->
          <div style="display: flex; flex-direction: column; gap: 30px;">
            <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="glass-panel" style="height: 100%; display: flex; flex-direction: column;">
              <h2 style="color: var(--primary-dark); margin-bottom: 8px;">{{ t('barcodeImporterTitle') }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin-bottom: 16px; line-height: 1.4;">
                {{ t('barcodeImporterDesc') }}
              </p>
              
              <div style="display: flex; flex-direction: column; gap: 12px; margin-top: auto;">
                <label class="btn-secondary" style="display: inline-flex; align-items: center; justify-content: center; gap: 8px; cursor: pointer; padding: 10px; text-align: center; margin: 0; background: rgba(46, 125, 50, 0.1); color: var(--primary-dark); border-color: rgba(46, 125, 50, 0.2);">
                  📁 {{ t('btnUploadBarcodeCSV') }}
                  <input type="file" accept=".csv" @change="handleBarcodeCSVUpload" style="display: none;" />
                </label>
                
                <a href="#" style="font-size: 13px; color: var(--primary); text-align: center; text-decoration: underline; cursor: pointer; font-weight: 500;" @click.prevent="downloadBarcodeExample">
                  📥 {{ t('btnDownloadExample') }}
                </a>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div v-if="(activeTab === 'admin' || activeTab === 'admin_farm') && currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1>{{ t('tabAdminFarm') }}</h1>
            <p>{{ t('adminSubtitle') }}</p>
          </div>
          <Button variant="accent" @click="showFarmModal = true">
            <Plus class="w-4 h-4" />
            <span>{{ t('addNewFarm') }}</span>
          </Button>
        </div>
        
        <div style="display: flex; flex-direction: column; gap: 30px;">
          <!-- Sezione 1: Profilo Azienda Attiva -->
          <div class="glass-panel">
            <div style="display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 20px; border-bottom: 1px solid var(--border); padding-bottom: 15px;">
              <div>
                <h2 style="color: var(--primary-dark); margin: 0; display: flex; align-items: center; gap: 10px; flex-wrap: wrap;">
                  <span>🏢 {{ t('farmProfileLabel') }}</span>
                  <span v-if="activeFarm" class="badge" :class="isHobbyist ? 'badge-success' : 'badge-warning'" style="font-size: 11px;">
                    {{ isHobbyist ? (currentLang === 'it' ? '🌿 Hobbista' : '🌿 Hobbyist') : (currentLang === 'it' ? '🏢 Professionale' : '🏢 Professional') }}
                  </span>
                </h2>
                <p style="color: var(--text-light); font-size: 14px; margin: 4px 0 0 0;">{{ t('adminSubtitle') }}</p>
              </div>
              <Button v-if="activeFarm" variant="outline" size="sm" @click="openEditFarmModal">
                ✏️ {{ t('btnEditFarm') }}
              </Button>
            </div>
            
            <div v-if="activeFarm" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 20px; font-size: 15px;">
              <div style="background: rgba(46, 125, 50, 0.05); padding: 12px; border-radius: 6px; border-left: 3px solid var(--primary);">
                <div style="font-weight: 600; color: var(--primary-dark); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('compNameLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.company_name }}</div>
              </div>
              <div style="background: rgba(0, 0, 0, 0.02); padding: 12px; border-radius: 6px;">
                <div style="font-weight: 600; color: var(--text-light); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('vatLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.vat_number }}</div>
              </div>
              <div style="background: rgba(0, 0, 0, 0.02); padding: 12px; border-radius: 6px;">
                <div style="font-weight: 600; color: var(--text-light); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('taxCodeLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.tax_code || '-' }}</div>
              </div>
              <div style="background: rgba(0, 0, 0, 0.02); padding: 12px; border-radius: 6px;">
                <div style="font-weight: 600; color: var(--text-light); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('ownerLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.owner_name }}</div>
              </div>
              <div style="background: rgba(0, 0, 0, 0.02); padding: 12px; border-radius: 6px;">
                <div style="font-weight: 600; color: var(--text-light); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('addressLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.address || '-' }}</div>
              </div>
              <div style="background: rgba(0, 0, 0, 0.02); padding: 12px; border-radius: 6px;">
                <div style="font-weight: 600; color: var(--text-light); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('cityLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.municipality }} ({{ activeFarm.province }}), {{ activeFarm.postal_code }}</div>
              </div>
            </div>
            <div v-else style="padding: 20px 0; text-align: center;">
              <p style="color: var(--text-light); margin-bottom: 15px;">{{ t('noActiveFarm') }}</p>
              <button @click="showFarmModal = true" class="btn-primary">+ {{ t('addNewFarm') }}</button>
            </div>
          </div>
        </div>
      </div>
      <div v-if="activeTab === 'admin_users' && currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">{{ t('tabAdminUsers') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Gestisci utenti, ruoli, aziende associate e autoregistrazione' : 'Manage users, roles, associated farms and self-registration' }}</p>
          </div>
        </div>

        <div style="display: flex; flex-direction: column; gap: 30px;">
          <!-- Sezione 2: Gestione Utenti e Permessi -->
          <div>
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;">
              <h2 style="color: var(--primary-dark); margin: 0;">👤 {{ t('usersTitle') }}</h2>
              <Button @click="openAddUserModal">
                + {{ t('btnAddUser') }}
              </button>
            </div>

            <div class="glass-panel">
              <div tabindex="0" role="region" aria-label="Tabella dati" class="table-responsive">
                <table>
                  <thead>
                    <tr>
                      <th>{{ t('colEmail') }}</th>
                      <th>{{ t('colPhone') }}</th>
                      <th>{{ t('colRole') }}</th>
                      <th>{{ currentLang === 'it' ? 'Stato Email' : 'Email Status' }}</th>
                      <th>{{ currentLang === 'it' ? 'Approvazione' : 'Approval' }}</th>
                      <th>{{ t('colFarms') }}</th>
                      <th>{{ t('colActions') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="u in users" :key="u.id">
                      <td><strong>{{ u.email }}</strong></td>
                      <td>{{ u.phone_number }}</td>
                      <td>
                        <span class="badge" :class="{
                          'badge-success': u.role === 'admin',
                          'badge-warning': u.role === 'owner',
                          'badge-info': u.role === 'operator',
                          'badge-secondary': u.role === 'read_only'
                        }">
                          {{ u.role }}
                        </span>
                      </td>
                      <td>
                        <span class="badge" :class="u.is_verified ? 'badge-success' : 'badge-danger'" style="display: inline-flex; align-items: center; gap: 4px;">
                          <span>{{ u.is_verified ? '✅' : '✉️' }}</span>
                          <span>{{ u.is_verified ? (currentLang === 'it' ? 'Verificato' : 'Verified') : (currentLang === 'it' ? 'Da verificare' : 'Unverified') }}</span>
                        </span>
                      </td>
                      <td>
                        <span class="badge" :class="u.is_approved ? 'badge-success' : 'badge-warning'" style="display: inline-flex; align-items: center; gap: 4px;">
                          <span>{{ u.is_approved ? '✅' : '⏳' }}</span>
                          <span>{{ u.is_approved ? (currentLang === 'it' ? 'Approvato' : 'Approved') : (currentLang === 'it' ? 'In attesa' : 'Pending') }}</span>
                        </span>
                      </td>
                      <td>
                        <div style="display: flex; flex-wrap: wrap; gap: 6px;">
                          <span v-for="fId in u.farm_ids" :key="fId" class="badge" style="background: rgba(46, 125, 50, 0.1); color: var(--primary-dark); display: inline-flex; align-items: center; gap: 6px; padding: 4px 8px; border-radius: 4px;">
                            {{ farms.find(farm => farm.id === fId)?.company_name || fId }}
                            <span @click.stop="removeUserFromFarm(u, fId)" style="cursor: pointer; font-weight: bold; color: var(--danger); font-size: 14px; margin-left: 4px;" :title="t('btnRemove')">×</span>
                          </span>
                          <span v-if="!u.farm_ids || u.farm_ids.length === 0" style="color: var(--text-light); font-size: 13px; font-style: italic;">-</span>
                        </div>
                      </td>
                      <td>
                        <div style="display: flex; gap: 8px;">
                          <button @click="editUser(u)" class="btn-secondary" style="padding: 6px 12px; font-size: 13px; cursor: pointer;">
                            ✏️ {{ t('btnEdit') }}
                          </button>
                          <button 
                            v-if="currentUser && currentUser.role === 'admin'"
                            @click="deleteUser(u)" 
                            class="btn-secondary" 
                            style="padding: 6px 12px; font-size: 13px; cursor: pointer; color: var(--danger); border-color: rgba(239, 83, 80, 0.3);"
                            :disabled="u.id === currentUser.id"
                            :title="u.id === currentUser.id ? (currentLang === 'it' ? 'Non puoi cancellare te stesso' : 'You cannot delete yourself') : ''"
                          >
                            🗑️ {{ t('btnDelete') }}
                          </button>
                        </div>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <!-- Sezione 2b: Configurazione Autoregistrazione (Solo Admin) -->
          <div v-if="currentUser && currentUser.role === 'admin'" class="glass-panel">
            <div style="border-bottom: 1px solid var(--border); padding-bottom: 15px; margin-bottom: 20px;">
              <h2 style="color: var(--primary-dark); margin: 0;">🛡️ {{ currentLang === 'it' ? 'Autoregistrazione Utenti' : 'User Self-Registration' }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin: 4px 0 0 0;">
                {{ currentLang === 'it' ? 'Consenti o disabilita la possibilità per i visitatori esterni di registrarsi autonomamente alla piattaforma.' : 'Allow or disable the ability for external visitors to register on the platform by themselves.' }}
              </p>
            </div>

            <!-- Feedback Banners -->
            <div v-if="selfRegSuccess" class="alert alert-success animated-fade-in" style="margin-bottom: 20px; padding: 12px; font-size: 14px; border-radius: 6px;">
              <span>✅ {{ selfRegSuccess }}</span>
            </div>
            <div v-if="selfRegError" class="alert alert-danger animated-fade-in" style="margin-bottom: 20px; padding: 12px; font-size: 14px; border-radius: 6px;">
              <span>⚠️ {{ selfRegError }}</span>
            </div>

            <div style="display: flex; flex-direction: column; gap: 16px;">
              <div style="display: flex; align-items: center; gap: 10px; margin-bottom: 10px;">
                <input type="checkbox" id="self-registration-enabled-checkbox" v-model="selfRegistrationEnabled" style="width: 18px; height: 18px; cursor: pointer;" />
                <label for="self-registration-enabled-checkbox" style="font-weight: 600; cursor: pointer; color: var(--primary-dark);">
                  {{ currentLang === 'it' ? 'Abilita autoregistrazione pubblica' : 'Enable public self-registration' }}
                </label>
              </div>

              <div style="display: flex; justify-content: flex-end; margin-top: 10px;">
                <button type="button" @click="saveSelfRegistration" class="btn-primary" :disabled="savingSelfRegistration" style="display: inline-flex; align-items: center; gap: 8px; cursor: pointer;">
                  <span v-if="savingSelfRegistration">⏳</span>
                  <span>{{ currentLang === 'it' ? 'Salva Configurazione' : 'Save Configuration' }}</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div v-if="activeTab === 'admin_notifications' && currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">{{ t('tabAdminNotifications') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Configura il servizio email e le preferenze di notifica' : 'Configure email service and notification preferences' }}</p>
          </div>
        </div>

        <div style="display: flex; flex-direction: column; gap: 30px;">
          <!-- Sezione 3: Configurazione Email & Opt-In (Solo Admin) -->
          <div v-if="currentUser && currentUser.role === 'admin'" class="glass-panel">
            <div style="border-bottom: 1px solid var(--border); padding-bottom: 15px; margin-bottom: 20px;">
              <h2 style="color: var(--primary-dark); margin: 0;">✉️ {{ currentLang === 'it' ? 'Servizio Email & Opt-In' : 'Email Service & Opt-In' }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin: 4px 0 0 0;">
                {{ currentLang === 'it' ? 'Configura il server SMTP per inviare email di verifica alle nuove utenze.' : 'Configure the SMTP server to send verification emails to new users.' }}
              </p>
            </div>

            <!-- Feedback Banners -->
            <div v-if="emailSettingsSuccess" class="alert alert-success animated-fade-in" style="margin-bottom: 20px; padding: 12px; font-size: 14px; border-radius: 6px;">
              <span>✅ {{ emailSettingsSuccess }}</span>
            </div>
            <div v-if="emailSettingsError" class="alert alert-danger animated-fade-in" style="margin-bottom: 20px; padding: 12px; font-size: 14px; border-radius: 6px;">
              <span>⚠️ {{ emailSettingsError }}</span>
            </div>

            <form @submit.prevent="saveEmailSettings" style="display: flex; flex-direction: column; gap: 16px;">
              <div style="display: flex; align-items: center; gap: 10px; margin-bottom: 10px;">
                <input type="checkbox" id="email-opt-in-enabled" v-model="emailSettings.enabled" style="width: 18px; height: 18px; cursor: pointer;" />
                <label for="email-opt-in-enabled" style="font-weight: 600; cursor: pointer; color: var(--primary-dark);">
                  {{ currentLang === 'it' ? 'Richiedi verifica email (opt-in) per i nuovi utenti' : 'Require email verification (opt-in) for new users' }}
                </label>
              </div>

              <!-- SMTP Fields (show only if enabled is checked) -->
              <div v-if="emailSettings.enabled" style="display: flex; flex-direction: column; gap: 16px; border-top: 1px dashed var(--border); padding-top: 16px;">
                <div style="display: grid; grid-template-columns: 2fr 1fr; gap: 16px;">
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">SMTP Host *</label>
                    <input v-model="emailSettings.smtp_host" type="text" placeholder="smtp.esempio.com" required style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  </div>
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">SMTP Port *</label>
                    <input v-model.number="emailSettings.smtp_port" type="number" placeholder="587" required style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  </div>
                </div>

                <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 16px;">
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">Username / Email</label>
                    <input v-model="emailSettings.smtp_user" type="text" placeholder="utente@esempio.com" style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  </div>
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">Password</label>
                    <input v-model="emailSettings.smtp_password" type="password" placeholder="••••••••" style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  </div>
                </div>

                <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 16px;">
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">{{ currentLang === 'it' ? 'Email Mittente *' : 'Sender Email *' }}</label>
                    <input v-model="emailSettings.smtp_from" type="email" placeholder="noreply@esempio.com" required style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  </div>
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">{{ currentLang === 'it' ? 'Sicurezza Connessione' : 'Connection Security' }}</label>
                    <select v-model="emailSettings.smtp_security" style="width: 100%; padding: 8px; border-radius: 4px; border: 1px solid var(--border); background: white; color: black;">
                      <option value="tls">STARTTLS (Port 587)</option>
                      <option value="ssl">SSL/TLS (Port 465)</option>
                      <option value="none">{{ currentLang === 'it' ? 'Nessuna (Plain)' : 'None (Plain)' }}</option>
                    </select>
                  </div>
                </div>

                <div>
                  <label style="display: block; margin-bottom: 6px; font-weight: 500;">
                    {{ currentLang === 'it' ? 'Indirizzo Base dell\'Applicazione *' : 'Application Base URL *' }}
                  </label>
                  <input v-model="emailSettings.app_url_base" type="url" placeholder="http://localhost:8080" required style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  <small style="color: var(--text-light); display: block; margin-top: 4px;">
                    {{ currentLang === 'it' ? 'Utilizzato per generare il link di opt-in (es. https://agrireg.miodominio.it)' : 'Used to generate the opt-in link (e.g., https://agrireg.mydomain.com)' }}
                  </small>
                </div>
              </div>

              <div style="display: flex; justify-content: flex-end; margin-top: 10px;">
                <button type="submit" class="btn-primary" :disabled="savingEmailSettings" style="display: inline-flex; align-items: center; gap: 8px; cursor: pointer;">
                  <span v-if="savingEmailSettings">⏳</span>
                  <span>{{ currentLang === 'it' ? 'Salva Configurazione' : 'Save Configuration' }}</span>
                </button>
              </div>
            </form>
          </div>

          <!-- Preferenze Notifiche Utente (Segnaposto per sviluppi futuri) -->
          <div class="glass-panel">
            <div style="border-bottom: 1px solid var(--border); padding-bottom: 15px; margin-bottom: 16px;">
              <h2 style="color: var(--primary-dark); margin: 0;">🔔 {{ currentLang === 'it' ? 'Preferenze Notifiche Utente' : 'User Notification Preferences' }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin: 4px 0 0 0;">
                {{ currentLang === 'it' ? 'Avvisi automatici per scadenze patentini, assicurazioni, revisioni mezzi e tempi di carenza.' : 'Automated alerts for license expirations, insurance, machinery inspections and safety intervals.' }}
              </p>
            </div>
            <p style="color: var(--text-light); font-size: 14px; margin: 0;">
              {{ currentLang === 'it' ? 'Sezione predisposta per la configurazione delle notifiche email e promemoria personalizzati per ciascun utente.' : 'Section ready for configuring per-user email notifications and custom reminders.' }}
            </p>
          </div>
        </div>
      </div>
</template>
