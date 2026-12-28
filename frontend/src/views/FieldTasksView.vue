<script setup>
import { inject } from 'vue'

const {
  activeTab,
  currentLang,
  currentUser,
  deleteFieldTask,
  editFieldTask,
  fieldTaskCategoriesInUse,
  fieldTaskCategoryFilter,
  fieldTaskMetrics,
  fieldTaskPriorityFilter,
  fieldTaskSearch,
  fieldTaskStatusFilter,
  filteredFieldTasks,
  openAddFieldTaskModal,
  plots,
  sendTaskToAgronomicDiary,
  t,
  updateFieldTaskStatus,
} = inject('agrireg')

function getPlotName(plotId) {
  if (!plotId) return ''
  return plots.value.find(p => p.id === plotId)?.name || ''
}

function getPriorityStyle(priority) {
  if (priority === 'high') return { bg: 'rgba(220, 38, 38, 0.12)', color: '#DC2626', labelIt: 'Alta', labelEn: 'High', dot: '🔴' }
  if (priority === 'low') return { bg: 'rgba(22, 163, 74, 0.12)', color: '#16A34A', labelIt: 'Bassa', labelEn: 'Low', dot: '🟢' }
  return { bg: 'rgba(217, 119, 6, 0.12)', color: '#D97706', labelIt: 'Media', labelEn: 'Medium', dot: '🟡' }
}

function getStatusBadge(status) {
  if (status === 'completed') return { cls: 'badge-success', labelIt: 'Completato', labelEn: 'Completed' }
  if (status === 'in_progress') return { cls: 'badge-warning', labelIt: 'In corso', labelEn: 'In Progress' }
  return { cls: 'badge-secondary', labelIt: 'Da fare', labelEn: 'To Do' }
}
</script>

<template>
  <div v-if="activeTab === 'field_tasks'" class="animated-fade-in">
    <div class="dashboard-hero">
      <div>
        <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">
          📋 {{ t('tabFieldTasks') }}
        </h1>
        <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
          {{ currentLang === 'it' ? 'Registro operativo delle attività agricole, manutenzione, scadenze stagionali e passaggio al Diario Agronomico' : 'Operational checklist of farm activities, maintenance, seasonal deadlines and Agronomic Diary logging' }}
        </p>
      </div>
      <button v-if="currentUser && currentUser.role !== 'read_only'" @click="openAddFieldTaskModal" class="btn-primary" style="margin: 0;">
        + {{ currentLang === 'it' ? 'Nuova Attività' : 'New Task' }}
      </button>
    </div>

    <!-- KPI Cards -->
    <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 16px; margin-bottom: 24px;">
      <div class="glass-panel" style="padding: 16px; border-left: 4px solid var(--primary);">
        <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Attività Totali' : 'Total Tasks' }}</div>
        <div style="font-size: 26px; font-weight: 800; color: var(--text-dark); margin-top: 4px;">{{ fieldTaskMetrics.total }}</div>
      </div>
      <div class="glass-panel" style="padding: 16px; border-left: 4px solid #64748B;">
        <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Da Fare' : 'To Do' }}</div>
        <div style="font-size: 26px; font-weight: 800; color: #475569; margin-top: 4px;">{{ fieldTaskMetrics.todo }}</div>
      </div>
      <div class="glass-panel" style="padding: 16px; border-left: 4px solid #D97706;">
        <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'In Corso' : 'In Progress' }}</div>
        <div style="font-size: 26px; font-weight: 800; color: #D97706; margin-top: 4px;">{{ fieldTaskMetrics.inProgress }}</div>
      </div>
      <div class="glass-panel" style="padding: 16px; border-left: 4px solid #16A34A;">
        <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Completate' : 'Completed' }}</div>
        <div style="font-size: 26px; font-weight: 800; color: #16A34A; margin-top: 4px;">{{ fieldTaskMetrics.completed }}</div>
      </div>
      <div class="glass-panel" style="padding: 16px; border-left: 4px solid #0284C7;">
        <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? '% Avanzamento' : 'Progress %' }}</div>
        <div style="font-size: 26px; font-weight: 800; color: #0284C7; margin-top: 4px;">{{ fieldTaskMetrics.progressPct }}%</div>
        <div style="height: 6px; border-radius: 99px; background: rgba(2, 132, 199, 0.15); margin-top: 8px; overflow: hidden;">
          <div :style="{ width: fieldTaskMetrics.progressPct + '%', height: '100%', background: '#0284C7', transition: 'width 0.3s ease' }"></div>
        </div>
      </div>
    </div>

    <!-- Filters -->
    <div class="glass-panel" style="margin-bottom: 24px; padding: 16px; display: flex; gap: 12px; flex-wrap: wrap; align-items: center;">
      <input
        v-model="fieldTaskSearch"
        type="text"
        :placeholder="currentLang === 'it' ? '🔍 Cerca attività, ambito, attrezzi o note...' : '🔍 Search tasks, scope, tools or notes...'"
        style="flex: 1; min-width: 220px; margin: 0;"
      />
      <select v-model="fieldTaskStatusFilter" style="padding: 8px 12px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
        <option value="all">{{ currentLang === 'it' ? 'Tutti gli stati' : 'All Statuses' }}</option>
        <option value="todo">{{ currentLang === 'it' ? 'Da fare' : 'To Do' }}</option>
        <option value="in_progress">{{ currentLang === 'it' ? 'In corso' : 'In Progress' }}</option>
        <option value="completed">{{ currentLang === 'it' ? 'Completato' : 'Completed' }}</option>
      </select>
      <select v-model="fieldTaskPriorityFilter" style="padding: 8px 12px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
        <option value="all">{{ currentLang === 'it' ? 'Tutte le priorità' : 'All Priorities' }}</option>
        <option value="high">🔴 {{ currentLang === 'it' ? 'Alta' : 'High' }}</option>
        <option value="medium">🟡 {{ currentLang === 'it' ? 'Media' : 'Medium' }}</option>
        <option value="low">🟢 {{ currentLang === 'it' ? 'Bassa' : 'Low' }}</option>
      </select>
      <select v-model="fieldTaskCategoryFilter" style="padding: 8px 12px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
        <option value="all">{{ currentLang === 'it' ? 'Tutte le categorie' : 'All Categories' }}</option>
        <option v-for="cat in fieldTaskCategoriesInUse" :key="cat" :value="cat">{{ cat }}</option>
      </select>
    </div>

    <!-- Table -->
    <div class="glass-panel">
      <div tabindex="0" role="region" aria-label="Tabella lavori nel campo" class="table-responsive">
        <table>
          <thead>
            <tr>
              <th style="width: 48px;">N.</th>
              <th>{{ currentLang === 'it' ? 'Attività & Note operative' : 'Task & Operational Notes' }}</th>
              <th>{{ currentLang === 'it' ? 'Categoria' : 'Category' }}</th>
              <th>{{ currentLang === 'it' ? 'Ambito / Coltura' : 'Scope / Crop' }}</th>
              <th>{{ currentLang === 'it' ? 'Priorità' : 'Priority' }}</th>
              <th>{{ currentLang === 'it' ? 'Stato' : 'Status' }}</th>
              <th>{{ currentLang === 'it' ? 'Scadenza' : 'Due' }}</th>
              <th>{{ currentLang === 'it' ? 'Attrezzi e Materiali' : 'Tools & Materials' }}</th>
              <th style="min-width: 190px;">{{ t('colActions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(ft, idx) in filteredFieldTasks" :key="ft.id" :style="ft.status === 'completed' ? 'opacity: 0.85;' : ''">
              <td style="color: var(--text-light); font-weight: 600;">{{ ft.task_number || idx + 1 }}</td>
              <td style="max-width: 300px;">
                <div :style="{ fontWeight: 700, textDecoration: ft.status === 'completed' ? 'line-through' : 'none' }">
                  {{ ft.title }}
                </div>
                <div v-if="ft.notes" style="font-size: 12px; color: var(--text-light); margin-top: 4px; line-height: 1.35;">
                  {{ ft.notes }}
                </div>
              </td>
              <td>
                <span class="badge" style="background: rgba(46, 125, 50, 0.1); color: var(--primary-dark); font-weight: 600;">
                  {{ ft.category }}
                </span>
              </td>
              <td>
                <div v-if="getPlotName(ft.plot_id)" style="font-weight: 600; font-size: 13px;">📍 {{ getPlotName(ft.plot_id) }}</div>
                <div v-if="ft.scope && ft.scope !== getPlotName(ft.plot_id)" style="font-size: 12.5px; color: var(--text-light);">{{ ft.scope }}</div>
                <span v-if="!getPlotName(ft.plot_id) && !ft.scope" style="color: var(--text-light);">—</span>
              </td>
              <td>
                <span
                  class="badge"
                  :style="{
                    background: getPriorityStyle(ft.priority).bg,
                    color: getPriorityStyle(ft.priority).color,
                    fontWeight: 700
                  }"
                >
                  {{ getPriorityStyle(ft.priority).dot }} {{ currentLang === 'it' ? getPriorityStyle(ft.priority).labelIt : getPriorityStyle(ft.priority).labelEn }}
                </span>
              </td>
              <td>
                <select
                  v-if="currentUser && currentUser.role !== 'read_only'"
                  :value="ft.status"
                  @change="updateFieldTaskStatus(ft, $event.target.value)"
                  style="padding: 4px 8px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white; font-size: 12.5px; font-weight: 600; cursor: pointer;"
                >
                  <option value="todo">{{ currentLang === 'it' ? 'Da fare' : 'To Do' }}</option>
                  <option value="in_progress">{{ currentLang === 'it' ? 'In corso' : 'In Progress' }}</option>
                  <option value="completed">{{ currentLang === 'it' ? 'Completato' : 'Completed' }}</option>
                </select>
                <span v-else class="badge" :class="getStatusBadge(ft.status).cls">
                  {{ currentLang === 'it' ? getStatusBadge(ft.status).labelIt : getStatusBadge(ft.status).labelEn }}
                </span>
              </td>
              <td>
                <div v-if="ft.due_label" style="font-size: 13px; font-weight: 600;">{{ ft.due_label }}</div>
                <div v-if="ft.due_date" style="font-size: 11.5px; color: var(--text-light);">📅 {{ ft.due_date }}</div>
                <span v-if="!ft.due_label && !ft.due_date" style="color: var(--text-light);">—</span>
              </td>
              <td style="max-width: 220px; font-size: 12.5px; color: var(--text-dark);">
                {{ ft.tools_materials || '—' }}
              </td>
              <td>
                <div style="display: flex; gap: 6px; flex-wrap: wrap; align-items: center;">
                  <button
                    v-if="ft.agronomic_log_id"
                    type="button"
                    @click="activeTab = 'agronomic_logs'"
                    class="badge badge-success"
                    style="border: none; cursor: pointer; font-size: 11.5px; padding: 4px 8px;"
                    :title="currentLang === 'it' ? 'Vai al Diario Agronomico' : 'Open Agronomic Diary'"
                  >
                    📒 {{ currentLang === 'it' ? 'In Diario' : 'In Diary' }}
                  </button>
                  <button
                    v-else-if="ft.status === 'completed' && currentUser && currentUser.role !== 'read_only'"
                    type="button"
                    @click="sendTaskToAgronomicDiary(ft)"
                    class="btn-primary"
                    style="padding: 4px 9px; font-size: 11.5px; margin: 0;"
                  >
                    📒 {{ currentLang === 'it' ? 'Registra nel Diario' : 'Log in Diary' }}
                  </button>
                  <button
                    v-if="currentUser && currentUser.role !== 'read_only'"
                    type="button"
                    @click="editFieldTask(ft)"
                    class="btn-secondary"
                    style="padding: 4px 8px; font-size: 12px; margin: 0;"
                  >
                    ✏️
                  </button>
                  <button
                    v-if="currentUser && currentUser.role !== 'read_only'"
                    type="button"
                    @click="deleteFieldTask(ft.id)"
                    class="btn-danger"
                    style="padding: 4px 8px; font-size: 12px; margin: 0;"
                  >
                    🗑️
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="filteredFieldTasks.length === 0">
              <td colspan="9" style="text-align: center; padding: 36px; color: var(--text-light);">
                {{ currentLang === 'it' ? 'Nessuna attività trovata. Clicca "+ Nuova Attività" per iniziare.' : 'No tasks found. Click "+ New Task" to get started.' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
