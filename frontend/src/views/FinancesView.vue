<script setup>
import { inject } from 'vue'

const {
  activeTab,
  currentLang,
  currentUser,
  deleteTransaction,
  editTransaction,
  exportTransactionsCSV,
  filteredFinancialEntries,
  financeExpenseBreakdown,
  financeSearch,
  financeSummaryMetrics,
  financeTypeFilter,
  financeYearFilter,
  financeYearlyComparison,
  financeYears,
  getFinanceCategoryInfo,
  openAddTransactionModal,
  plots,
  t
} = inject('agrireg')
</script>

<template>
      <div v-if="activeTab === 'finances'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">
              💶 {{ currentLang === 'it' ? 'Bilancio Semplificato' : 'Simplified Farm Finances' }}
            </h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ currentLang === 'it' ? 'Costi, ricavi, autoconsumo e costo reale di produzione (include automaticamente le spese di manutenzione mezzi)' : 'Expenses, income and real production unit cost (automatically includes machinery maintenance costs)' }}
            </p>
          </div>
          <div style="display: flex; gap: 10px; align-items: center; flex-wrap: wrap;">
            <button v-if="filteredFinancialEntries.length > 0" @click="exportTransactionsCSV" class="btn-secondary" style="background: rgba(255,255,255,0.14); color: white; border-color: rgba(255,255,255,0.3); margin: 0;">
              📥 {{ currentLang === 'it' ? 'Esporta CSV' : 'Export CSV' }}
            </button>
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="openAddTransactionModal('expense')" class="btn-primary" style="margin: 0;">
              + {{ currentLang === 'it' ? 'Registra Movimento' : 'Add Entry' }}
            </button>
          </div>
        </div>

        <!-- KPI Summary Cards -->
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 16px; margin-bottom: 24px;">
          <div class="glass-panel" style="padding: 16px; border-left: 4px solid #16A34A;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Entrate Totali' : 'Total Income' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: #16A34A; margin-top: 4px;">€ {{ financeSummaryMetrics.totalIncome }}</div>
          </div>
          <div class="glass-panel" style="padding: 16px; border-left: 4px solid #DC2626;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Uscite Totali' : 'Total Expenses' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: #DC2626; margin-top: 4px;">€ {{ financeSummaryMetrics.totalExpense }}</div>
          </div>
          <div class="glass-panel" style="padding: 16px;" :style="{ borderLeft: '4px solid ' + (financeSummaryMetrics.netMarginPositive ? '#16A34A' : '#DC2626') }">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Margine Netto' : 'Net Margin' }}</div>
            <div style="font-size: 26px; font-weight: 800; margin-top: 4px;" :style="{ color: financeSummaryMetrics.netMarginPositive ? '#16A34A' : '#DC2626' }">
              € {{ financeSummaryMetrics.netMargin }}
            </div>
          </div>
          <div class="glass-panel" style="padding: 16px; border-left: 4px solid #D97706;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Costo Unitario Stimato' : 'Est. Unit Cost' }}</div>
            <div style="font-size: 18px; font-weight: 800; color: #b45309; margin-top: 8px;">{{ financeSummaryMetrics.unitCostLabel || '—' }}</div>
          </div>
        </div>

        <!-- Breakdown + Yearly Comparison -->
        <div v-if="financeExpenseBreakdown.length > 0 || financeYearlyComparison.length > 0" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 20px; margin-bottom: 24px;">
          <div v-if="financeExpenseBreakdown.length > 0" class="glass-panel" style="padding: 18px;">
            <h3 style="margin: 0 0 12px 0; color: var(--primary-dark); font-size: 15px;">📊 {{ currentLang === 'it' ? 'Ripartizione Spese per Categoria' : 'Expenses by Category' }}</h3>
            <div v-for="b in financeExpenseBreakdown" :key="b.category" style="margin-bottom: 10px;">
              <div style="display: flex; justify-content: space-between; font-size: 13px; margin-bottom: 3px;">
                <span>{{ b.info.icon }} {{ currentLang === 'it' ? b.info.it : b.info.en }}</span>
                <strong>€ {{ b.amount }} ({{ b.pct }}%)</strong>
              </div>
              <div style="width: 100%; height: 7px; background: #e2e8f0; border-radius: 99px; overflow: hidden;">
                <div :style="{ width: b.pct + '%', height: '100%', background: 'var(--primary)', borderRadius: '99px' }"></div>
              </div>
            </div>
          </div>

          <div v-if="financeYearlyComparison.length > 0" class="glass-panel" style="padding: 18px;">
            <h3 style="margin: 0 0 12px 0; color: var(--primary-dark); font-size: 15px;">📅 {{ currentLang === 'it' ? 'Confronto Anno su Anno' : 'Year-over-Year' }}</h3>
            <table>
              <thead>
                <tr>
                  <th>{{ currentLang === 'it' ? 'Anno' : 'Year' }}</th>
                  <th>{{ currentLang === 'it' ? 'Entrate' : 'Income' }}</th>
                  <th>{{ currentLang === 'it' ? 'Uscite' : 'Expenses' }}</th>
                  <th>{{ currentLang === 'it' ? 'Margine' : 'Margin' }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="y in financeYearlyComparison" :key="y.year">
                  <td><strong>{{ y.year }}</strong></td>
                  <td style="color: #16A34A;">€ {{ y.income.toFixed(2) }}</td>
                  <td style="color: #DC2626;">€ {{ y.expense.toFixed(2) }}</td>
                  <td><strong :style="{ color: y.margin >= 0 ? '#16A34A' : '#DC2626' }">€ {{ y.margin.toFixed(2) }}</strong></td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Filters -->
        <div class="glass-panel" style="margin-bottom: 24px; padding: 18px;">
          <div style="display: flex; gap: 12px; flex-wrap: wrap; align-items: center;">
            <div style="flex: 2; min-width: 200px; position: relative;">
              <span style="position: absolute; left: 12px; top: 50%; transform: translateY(-50%); color: var(--text-light)">🔍</span>
              <input v-model="financeSearch" type="text" :placeholder="currentLang === 'it' ? 'Cerca descrizione, fornitore, coltura...' : 'Search description, counterparty, crop...'" style="width: 100%; padding: 10px 12px 10px 36px; border: 1px solid var(--border); border-radius: var(--radius-sm); outline: none; font-size: 14px;" />
            </div>
            <select v-model="financeTypeFilter" style="flex: 1; min-width: 130px; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
              <option value="all">{{ currentLang === 'it' ? 'Tutti i movimenti' : 'All Types' }}</option>
              <option value="expense">🔴 {{ currentLang === 'it' ? 'Solo Uscite' : 'Expenses Only' }}</option>
              <option value="income">🟢 {{ currentLang === 'it' ? 'Solo Entrate' : 'Income Only' }}</option>
            </select>
            <select v-model="financeYearFilter" style="flex: 0.8; min-width: 120px; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
              <option value="all">{{ currentLang === 'it' ? 'Tutti gli anni' : 'All Years' }}</option>
              <option v-for="y in financeYears" :key="y" :value="y">{{ y }}</option>
            </select>
          </div>
        </div>

        <!-- Transactions Table -->
        <div class="glass-panel">
          <div tabindex="0" role="region" aria-label="Tabella dati" class="table-responsive">
            <table>
              <thead>
                <tr>
                  <th>{{ currentLang === 'it' ? 'Data' : 'Date' }}</th>
                  <th>{{ currentLang === 'it' ? 'Categoria & Descrizione' : 'Category & Description' }}</th>
                  <th>{{ currentLang === 'it' ? 'Appezzamento / Coltura' : 'Plot / Crop' }}</th>
                  <th>{{ currentLang === 'it' ? 'Fornitore / Cliente' : 'Counterparty' }}</th>
                  <th>{{ currentLang === 'it' ? 'Importo' : 'Amount' }}</th>
                  <th v-if="currentUser && currentUser.role !== 'read_only'">{{ t('colActions') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="e in filteredFinancialEntries" :key="e.id">
                  <td style="white-space: nowrap;"><strong>{{ e.transaction_date }}</strong></td>
                  <td>
                    <span class="badge" :class="e.transaction_type === 'income' ? 'badge-success' : 'badge-danger'" style="margin-bottom: 4px; display: inline-block;">
                      {{ getFinanceCategoryInfo(e.transaction_type, e.category).icon }}
                      {{ currentLang === 'it' ? getFinanceCategoryInfo(e.transaction_type, e.category).it : getFinanceCategoryInfo(e.transaction_type, e.category).en }}
                    </span>
                    <span v-if="e.isAutoMaintenance" class="badge" style="margin-left: 4px; background: rgba(59,130,246,0.1); color: #1d4ed8; font-size: 10px;">
                      Auto
                    </span>
                    <div style="font-weight: 600;">{{ e.description }}</div>
                  </td>
                  <td>
                    <div v-if="e.plot_id">📍 {{ plots.find(p => p.id === e.plot_id)?.name || '' }}</div>
                    <div v-if="e.crop_name" style="font-size: 12px; color: var(--primary-dark);">🌱 {{ e.crop_name }}</div>
                    <span v-if="!e.plot_id && !e.crop_name" style="color: var(--text-light);">—</span>
                  </td>
                  <td>{{ e.counterparty || '—' }}</td>
                  <td style="white-space: nowrap;">
                    <strong :style="{ color: e.transaction_type === 'income' ? '#16A34A' : '#DC2626' }">
                      {{ e.transaction_type === 'income' ? '+' : '-' }} € {{ Number(e.amount_eur).toFixed(2) }}
                    </strong>
                  </td>
                  <td v-if="currentUser && currentUser.role !== 'read_only'" style="white-space: nowrap;">
                    <template v-if="!e.isAutoMaintenance">
                      <button @click="editTransaction(e)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnEdit')">✏️</button>
                      <button @click="deleteTransaction(e.id)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnDelete')">🗑️</button>
                    </template>
                    <button v-else @click="activeTab = 'masterdata_maintenance'" class="btn-secondary" style="padding: 3px 8px; font-size: 11px; margin: 0;">
                      {{ currentLang === 'it' ? 'Vedi Manut.' : 'View Maint.' }}
                    </button>
                  </td>
                </tr>
                <tr v-if="filteredFinancialEntries.length === 0">
                  <td :colspan="currentUser && currentUser.role !== 'read_only' ? 6 : 5" style="text-align: center; padding: 30px; color: var(--text-light);">
                    {{ currentLang === 'it' ? 'Nessun movimento registrato.' : 'No financial entries yet.' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
</template>
