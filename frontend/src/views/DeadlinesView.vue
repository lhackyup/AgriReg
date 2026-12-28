<script setup>
import { inject } from 'vue'

const {
  activeTab,
  currentLang,
  currentUser,
  deadlineCategoryFilter,
  deadlineStatusFilter,
  filteredUnifiedDeadlines,
  isHobbyist,
  openAddMaintenanceModal,
  t,
  unifiedDeadlines
} = inject('agrireg')
</script>

<template>
      <div v-if="activeTab === 'deadlines'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">
              ⏰ {{ currentLang === 'it' ? 'Scadenzario Unificato' : 'Unified Deadlines' }}
            </h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ currentLang === 'it' ? 'Tutte le scadenze di mezzi (assicurazioni, revisioni, tagliandi a ore, tarature), operatori e contratti' : 'All machinery, operator and lease deadlines in one place' }}
            </p>
          </div>
          <button v-if="currentUser && currentUser.role !== 'read_only'" @click="openAddMaintenanceModal" class="btn-primary" style="margin: 0;">
            + {{ currentLang === 'it' ? 'Registra Manutenzione' : 'Log Maintenance' }}
          </button>
        </div>

        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(170px, 1fr)); gap: 16px; margin-bottom: 24px;">
          <div class="glass-panel" style="padding: 16px; border-left: 4px solid #DC2626;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">🔴 {{ currentLang === 'it' ? 'Scaduti / Superati' : 'Expired / Overdue' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: #DC2626; margin-top: 4px;">{{ unifiedDeadlines.filter(d => d.status === 'expired').length }}</div>
          </div>
          <div class="glass-panel" style="padding: 16px; border-left: 4px solid #D97706;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">🟡 {{ currentLang === 'it' ? 'In Scadenza (≤60gg / ≤25h)' : 'Due Soon' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: #D97706; margin-top: 4px;">{{ unifiedDeadlines.filter(d => d.status === 'soon').length }}</div>
          </div>
          <div class="glass-panel" style="padding: 16px; border-left: 4px solid #16A34A;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">🟢 {{ currentLang === 'it' ? 'In Regola' : 'Up to Date' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: #16A34A; margin-top: 4px;">{{ unifiedDeadlines.filter(d => d.status === 'ok').length }}</div>
          </div>
        </div>

        <div class="glass-panel" style="margin-bottom: 24px; padding: 16px; display: flex; gap: 12px; flex-wrap: wrap; align-items: center;">
          <select v-model="deadlineCategoryFilter" style="padding: 8px 12px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
            <option value="all">{{ currentLang === 'it' ? 'Tutte le categorie' : 'All Categories' }}</option>
            <option value="machinery">🚜 {{ currentLang === 'it' ? 'Mezzi & Tagliandi' : 'Machinery' }}</option>
            <option value="operator">👤 {{ currentLang === 'it' ? 'Operatori & Patentini' : 'Operators' }}</option>
            <option v-if="!isHobbyist" value="plot">📍 {{ currentLang === 'it' ? 'Contratti Terreni' : 'Plot Leases' }}</option>
            <option value="field_task">📋 {{ currentLang === 'it' ? 'Lavori nel campo' : 'Field Tasks' }}</option>
          </select>
          <select v-model="deadlineStatusFilter" style="padding: 8px 12px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
            <option value="all">{{ currentLang === 'it' ? 'Tutti gli stati' : 'All Statuses' }}</option>
            <option value="expired">🔴 {{ currentLang === 'it' ? 'Scaduti' : 'Expired' }}</option>
            <option value="soon">🟡 {{ currentLang === 'it' ? 'In scadenza' : 'Due Soon' }}</option>
            <option value="ok">🟢 {{ currentLang === 'it' ? 'In regola' : 'Up to Date' }}</option>
          </select>
        </div>

        <div class="glass-panel">
          <div tabindex="0" role="region" aria-label="Tabella dati" class="table-responsive">
            <table>
              <thead>
                <tr>
                  <th>{{ currentLang === 'it' ? 'Stato' : 'Status' }}</th>
                  <th>{{ currentLang === 'it' ? 'Elemento' : 'Item' }}</th>
                  <th>{{ currentLang === 'it' ? 'Scadenza' : 'Deadline' }}</th>
                  <th>{{ currentLang === 'it' ? 'Data / Soglia' : 'Due Date / Hours' }}</th>
                  <th>{{ currentLang === 'it' ? 'Rimanente' : 'Remaining' }}</th>
                  <th v-if="currentUser && currentUser.role !== 'read_only'">{{ t('colActions') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="d in filteredUnifiedDeadlines" :key="d.id">
                  <td>
                    <span v-if="d.status === 'expired'" class="badge badge-danger">🔴 {{ currentLang === 'it' ? 'Scaduto' : 'Expired' }}</span>
                    <span v-else-if="d.status === 'soon'" class="badge badge-warning">🟡 {{ currentLang === 'it' ? 'In scadenza' : 'Due Soon' }}</span>
                    <span v-else class="badge badge-success">🟢 {{ currentLang === 'it' ? 'OK' : 'OK' }}</span>
                  </td>
                  <td><strong>{{ d.itemName }}</strong></td>
                  <td>{{ d.label }}</td>
                  <td><strong>{{ d.dueLabel }}</strong></td>
                  <td>
                    <span v-if="d.isHours">{{ d.diffDays <= 0 ? (currentLang === 'it' ? 'Superato' : 'Exceeded') : `${d.diffDays} h` }}</span>
                    <span v-else>{{ d.diffDays <= 0 ? (currentLang === 'it' ? `Da ${Math.abs(d.diffDays)} gg` : `${Math.abs(d.diffDays)}d ago`) : `${d.diffDays} gg` }}</span>
                  </td>
                  <td v-if="currentUser && currentUser.role !== 'read_only'">
                    <button @click="d.actionFn()" class="btn-secondary" style="padding: 4px 10px; font-size: 12px; margin: 0;">
                      {{ currentLang === 'it' ? 'Aggiorna / Rinnova' : 'Update / Renew' }}
                    </button>
                  </td>
                </tr>
                <tr v-if="filteredUnifiedDeadlines.length === 0">
                  <td :colspan="currentUser && currentUser.role !== 'read_only' ? 6 : 5" style="text-align: center; padding: 30px; color: var(--text-light);">
                    {{ currentLang === 'it' ? 'Nessuna scadenza trovata per i filtri selezionati.' : 'No deadlines found.' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
</template>
