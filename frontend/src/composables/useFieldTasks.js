import { ref, computed } from 'vue'

export function useFieldTasks({
  API_URL,
  currentLang,
  selectedFarmId,
  plots,
  agronomicForm,
  editingAgronomicId,
  showAgronomicModal,
  fetchData,
  t,
}) {
  const fieldTasks = ref([])
  const fieldTaskSearch = ref('')
  const fieldTaskStatusFilter = ref('all')
  const fieldTaskPriorityFilter = ref('all')
  const fieldTaskCategoryFilter = ref('all')
  const showFieldTaskModal = ref(false)
  const editingFieldTaskId = ref('')
  const pendingDiaryTask = ref(null)

  const fieldTaskForm = ref({
    task_number: 0,
    title: '',
    category: '',
    plot_id: '',
    scope: '',
    priority: 'medium',
    status: 'todo',
    due_label: '',
    due_date: '',
    tools_materials: '',
    notes: '',
    agronomic_log_id: '',
    completed_at: ''
  })

  const fieldTaskCategorySuggestions = [
    'Potatura',
    'Concimazione e Cura',
    'Diserbo e Sfalcio',
    'Diserbo e Pulizia',
    'Manutenzione frutteto',
    'Manutenzione terrazzamenti',
    'Manutenzione boschiva',
    'Manutenzione meccanica',
    'Impianto e Coltivazione',
    'Pulizia e Bonifica',
    'Taglio e Bonifica',
    'Gestione scarti',
    'Gestione pollaio',
    'Approvvigionamento idrico',
    'Irrigazione',
    'Osservazione'
  ]

  function mapTaskCategoryToAgronomic(category) {
    const c = (category || '').toLowerCase()
    if (c.includes('potatur') || c.includes('fruttet') || c.includes('taglio') || c.includes('bosch')) return 'pruning'
    if (c.includes('concim') || c.includes('ammend')) return 'fertilization'
    if (c.includes('diserb') || c.includes('sfalci') || c.includes('terrazz') || c.includes('puliz') || c.includes('lavoraz')) return 'tillage'
    if (c.includes('irrig') || c.includes('idric') || c.includes('acqua')) return 'irrigation'
    if (c.includes('impiant') || c.includes('semin') || c.includes('coltiv') || c.includes('trapiant')) return 'sowing'
    return 'observation'
  }

  const fieldTaskCategoriesInUse = computed(() => {
    const cats = new Set()
    for (const ft of fieldTasks.value) {
      if (ft.category) cats.add(ft.category)
    }
    return Array.from(cats).sort((a, b) => a.localeCompare(b))
  })

  const filteredFieldTasks = computed(() => {
    const q = fieldTaskSearch.value.trim().toLowerCase()
    return fieldTasks.value.filter(ft => {
      if (fieldTaskStatusFilter.value !== 'all' && ft.status !== fieldTaskStatusFilter.value) return false
      if (fieldTaskPriorityFilter.value !== 'all' && ft.priority !== fieldTaskPriorityFilter.value) return false
      if (fieldTaskCategoryFilter.value !== 'all' && ft.category !== fieldTaskCategoryFilter.value) return false
      if (!q) return true
      const plotName = (plots.value.find(p => p.id === ft.plot_id)?.name || '').toLowerCase()
      return (
        (ft.title || '').toLowerCase().includes(q) ||
        (ft.category || '').toLowerCase().includes(q) ||
        (ft.scope || '').toLowerCase().includes(q) ||
        (ft.tools_materials || '').toLowerCase().includes(q) ||
        (ft.notes || '').toLowerCase().includes(q) ||
        (ft.due_label || '').toLowerCase().includes(q) ||
        plotName.includes(q)
      )
    })
  })

  const fieldTaskMetrics = computed(() => {
    const total = fieldTasks.value.length
    let todo = 0
    let inProgress = 0
    let completed = 0
    for (const ft of fieldTasks.value) {
      if (ft.status === 'completed') completed++
      else if (ft.status === 'in_progress') inProgress++
      else todo++
    }
    const progressPct = total > 0 ? ((completed / total) * 100).toFixed(1) : '0.0'
    return { total, todo, inProgress, completed, progressPct }
  })

  function openAddFieldTaskModal() {
    editingFieldTaskId.value = ''
    fieldTaskForm.value = {
      task_number: 0,
      title: '',
      category: '',
      plot_id: '',
      scope: '',
      priority: 'medium',
      status: 'todo',
      due_label: '',
      due_date: '',
      tools_materials: '',
      notes: '',
      agronomic_log_id: '',
      completed_at: ''
    }
    showFieldTaskModal.value = true
  }

  function editFieldTask(ft) {
    editingFieldTaskId.value = ft.id
    fieldTaskForm.value = {
      task_number: ft.task_number || 0,
      title: ft.title || '',
      category: ft.category || '',
      plot_id: ft.plot_id || '',
      scope: ft.scope || '',
      priority: ft.priority || 'medium',
      status: ft.status || 'todo',
      due_label: ft.due_label || '',
      due_date: ft.due_date || '',
      tools_materials: ft.tools_materials || '',
      notes: ft.notes || '',
      agronomic_log_id: ft.agronomic_log_id || '',
      completed_at: ft.completed_at || ''
    }
    showFieldTaskModal.value = true
  }

  function onFieldTaskPlotChange() {
    if (!fieldTaskForm.value.plot_id) return
    const plot = plots.value.find(p => p.id === fieldTaskForm.value.plot_id)
    if (plot && !fieldTaskForm.value.scope.trim()) {
      fieldTaskForm.value.scope = plot.name
    }
  }

  async function submitFieldTask() {
    try {
      const payload = {
        ...fieldTaskForm.value,
        farm_id: selectedFarmId.value,
        task_number: fieldTaskForm.value.task_number ? Number(fieldTaskForm.value.task_number) : 0
      }
      let res
      if (editingFieldTaskId.value) {
        payload.id = editingFieldTaskId.value
        res = await fetch(`${API_URL}/field-tasks`, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        })
      } else {
        res = await fetch(`${API_URL}/field-tasks`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        })
      }
      if (res.ok) {
        showFieldTaskModal.value = false
        editingFieldTaskId.value = ''
        await fetchData()
      } else {
        const errData = await res.json()
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  async function updateFieldTaskStatus(ft, newStatus) {
    try {
      const payload = {
        ...ft,
        farm_id: selectedFarmId.value,
        status: newStatus,
        completed_at: newStatus === 'completed' ? (ft.completed_at || new Date().toISOString().slice(0, 10)) : ''
      }
      const res = await fetch(`${API_URL}/field-tasks`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      })
      if (res.ok) {
        await fetchData()
      } else {
        const errData = await res.json()
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  async function deleteFieldTask(id) {
    if (!confirm(currentLang.value === 'it' ? 'Sei sicuro di voler eliminare questa attività?' : 'Are you sure you want to delete this task?')) return
    try {
      const res = await fetch(`${API_URL}/field-tasks?id=${id}&farm_id=${selectedFarmId.value}`, {
        method: 'DELETE'
      })
      if (res.ok) {
        await fetchData()
      } else {
        const errData = await res.json()
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  function sendTaskToAgronomicDiary(ft) {
    pendingDiaryTask.value = ft
    editingAgronomicId.value = ''

    const noteParts = []
    if (ft.scope) noteParts.push(`Ambito: ${ft.scope}`)
    if (ft.category) noteParts.push(`Categoria lavoro: ${ft.category}`)
    if (ft.notes) noteParts.push(ft.notes)

    agronomicForm.value = {
      log_date: ft.completed_at || new Date().toISOString().slice(0, 10),
      category: mapTaskCategoryToAgronomic(ft.category),
      operation_name: ft.title || '',
      plot_id: ft.plot_id || '',
      operator_id: '',
      tractor_id: '',
      product_or_material: ft.tools_materials || '',
      quantity: null,
      unit: 'kg',
      nitrogen_pct: null,
      fertilizer_type: 'organic',
      duration_hours: null,
      update_tractor_hours: true,
      notes: noteParts.join(' — ')
    }
    showAgronomicModal.value = true
  }

  async function linkAgronomicLogToPendingTask(createdLog) {
    const task = pendingDiaryTask.value
    pendingDiaryTask.value = null
    if (!task || !createdLog?.id) return
    try {
      const payload = {
        ...task,
        farm_id: selectedFarmId.value,
        status: 'completed',
        completed_at: task.completed_at || createdLog.log_date || new Date().toISOString().slice(0, 10),
        agronomic_log_id: createdLog.id
      }
      await fetch(`${API_URL}/field-tasks`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      })
    } catch (err) {
      console.error('Failed to link agronomic log to field task:', err)
    }
  }

  return {
    fieldTasks,
    fieldTaskSearch,
    fieldTaskStatusFilter,
    fieldTaskPriorityFilter,
    fieldTaskCategoryFilter,
    fieldTaskCategoriesInUse,
    fieldTaskCategorySuggestions,
    filteredFieldTasks,
    fieldTaskMetrics,
    showFieldTaskModal,
    editingFieldTaskId,
    fieldTaskForm,
    pendingDiaryTask,
    openAddFieldTaskModal,
    editFieldTask,
    onFieldTaskPlotChange,
    submitFieldTask,
    updateFieldTaskStatus,
    deleteFieldTask,
    sendTaskToAgronomicDiary,
    linkAgronomicLogToPendingTask,
  }
}
