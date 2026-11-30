<template>
  <v-app>
    <v-main>
      <v-container class="page-shell py-8 py-md-12">
        <v-card class="app-card" rounded="xl" elevation="8">
          <v-card-item class="pa-6 pa-md-8 pb-3">
            <div class="d-flex flex-wrap align-center justify-space-between ga-4">
              <div class="d-flex align-center ga-3">
                <v-avatar color="primary" variant="tonal" size="42">
                  <v-icon icon="mdi-sort-alphabetical-variant"/>
                </v-avatar>
                <div>
                  <h1 class="text-h5 text-md-h4 font-weight-bold">Emby Pinyin</h1>
                  <p class="text-body-2 text-medium-emphasis mt-1">为媒体库生成稳定、可控的中文拼音排序</p>
                </div>
              </div>
              <div class="d-flex ga-2">
                <v-btn variant="tonal" prepend-icon="mdi-text-box-outline" @click="logsRef?.show()">日志</v-btn>
                <v-btn variant="tonal" prepend-icon="mdi-tune-variant" @click="configRef?.show()">设置</v-btn>
              </div>
            </div>
          </v-card-item>

          <v-card-text class="px-6 px-md-8 pt-2">
            <div class="toolbar d-flex flex-wrap align-center justify-space-between ga-3 mb-5">
              <div class="d-flex flex-wrap align-center ga-2">
                <v-btn color="primary" :loading="startLoading" :disabled="!selectedViews.length || status.start || status.loading"
                       prepend-icon="mdi-play" @click="start">开始排序</v-btn>
                <v-btn variant="text" :loading="viewsLoading" prepend-icon="mdi-refresh" @click="getViews">刷新</v-btn>
                <v-divider vertical class="mx-1"/>
                <v-btn variant="text" :disabled="!cronViews.length || cronLoading" :loading="cronLoading"
                       prepend-icon="mdi-calendar-remove-outline" @click="updateCron(false)">取消定时</v-btn>
                <v-btn variant="text" :disabled="!nonCronViews.length || cronLoading" :loading="cronLoading"
                       prepend-icon="mdi-calendar-plus-outline" @click="updateCron(true)">设置定时</v-btn>
              </div>
              <v-chip :color="status.start || status.loading ? 'primary' : 'secondary'" variant="tonal" size="small">
                <v-icon start :icon="status.start || status.loading ? 'mdi-progress-clock' : 'mdi-check-circle-outline'"/>
                {{ status.loading ? '正在读取媒体项目' : status.start ? '正在更新排序' : '等待任务' }}
              </v-chip>
            </div>

            <v-alert v-if="!configReady" type="info" variant="tonal" class="mb-4" closable>
              请先打开设置，填写 Emby 地址和 API Key。
            </v-alert>

            <v-data-table
                v-model="selectedViews"
                :headers="headers"
                :items="views"
                item-value="id"
                show-select
                return-object
                :loading="viewsLoading"
                loading-text="正在读取媒体库"
                no-data-text="没有读取到媒体库，请检查连接配置"
                class="views-table"
            >
              <template #item.id="{item}">
                <span class="font-mono text-medium-emphasis">{{ item.id }}</span>
              </template>
              <template #item.cron="{item}">
                <v-chip :color="item.cron ? 'primary' : undefined" :variant="item.cron ? 'tonal' : 'outlined'" size="small">
                  {{ item.cron ? '已启用' : '未启用' }}
                </v-chip>
              </template>
            </v-data-table>

            <div class="progress-panel mt-6">
              <div class="d-flex justify-space-between align-center mb-2 text-body-2">
                <span class="text-medium-emphasis">任务进度</span>
                <span class="font-weight-medium">{{ status.current }} / {{ status.total }}</span>
              </div>
              <v-progress-linear :model-value="progress" :indeterminate="status.loading" color="primary" height="8" rounded/>
              <div class="text-caption text-medium-emphasis text-right mt-2">{{ progress.toFixed(2) }}%</div>
            </div>
          </v-card-text>
        </v-card>
      </v-container>
    </v-main>

    <ConfigDialog ref="configRef" @saved="getViews" @ready="configReady = true"/>
    <LogsDialog ref="logsRef"/>
    <v-snackbar v-model="snackbar.visible" :color="snackbar.color" timeout="3200">
      {{ snackbar.message }}
      <template #actions>
        <v-btn variant="text" @click="snackbar.visible = false">关闭</v-btn>
      </template>
    </v-snackbar>
  </v-app>
</template>

<script setup>
import {computed, onMounted, onUnmounted, ref} from 'vue'
import api from './api.js'
import ConfigDialog from './Config.vue'
import LogsDialog from './Logs.vue'

const headers = [
  {title: '媒体库 ID', key: 'id', width: '30%'},
  {title: '媒体库名称', key: 'name'},
  {title: '定时任务', key: 'cron', align: 'end'},
]
const views = ref([])
const selectedViews = ref([])
const viewsLoading = ref(false)
const startLoading = ref(false)
const cronLoading = ref(false)
const configReady = ref(true)
const configRef = ref()
const logsRef = ref()
const timer = ref()
const status = ref({total: 0, current: 0, loading: false, start: false})
const snackbar = ref({visible: false, message: '', color: 'success'})

const cronViews = computed(() => selectedViews.value.filter((item) => item.cron))
const nonCronViews = computed(() => selectedViews.value.filter((item) => !item.cron))
const progress = computed(() => {
  if (status.value.total > 0) return Math.min(100, (status.value.current / status.value.total) * 100)
  return status.value.loading ? 50 : 0
})

// 读取媒体库列表，页面刷新和配置保存都会调用此方法。
const getViews = async () => {
  viewsLoading.value = true
  try {
    const result = await api.get('/api/views')
    views.value = result.data || []
    selectedViews.value = selectedViews.value.filter((selected) => views.value.some((view) => view.id === selected.id))
  } catch (error) {
    configReady.value = false
    notify(error.message, 'error')
  } finally {
    viewsLoading.value = false
  }
}

// 启动后台排序任务，Go 服务会立即返回并由轮询更新进度。
const start = async () => {
  startLoading.value = true
  try {
    const result = await api.post('/api/pinyin', selectedViews.value)
    notify(result.message)
  } catch (error) {
    notify(error.message, 'error')
  } finally {
    startLoading.value = false
  }
}

// 根据当前选中的媒体库更新持久化的 cronIds。
const updateCron = async (enabled) => {
  cronLoading.value = true
  try {
    const result = await api.get('/api/config')
    const current = result.data || {}
    const selectedIds = selectedViews.value.map((item) => item.id)
    const ids = new Set(current.cronIds || [])
    selectedIds.forEach((id) => enabled ? ids.add(id) : ids.delete(id))
    await api.post('/api/config', {...current, cronIds: [...ids]})
    notify(enabled ? '定时任务已设置' : '定时任务已取消')
    await getViews()
  } catch (error) {
    notify(error.message, 'error')
  } finally {
    cronLoading.value = false
  }
}

// 每秒读取状态，组件销毁时清理定时器避免后台请求泄漏。
const pollStatus = async () => {
  try {
    const result = await api.get('/api/status')
    status.value = result.data || status.value
  } catch {
    // 后端重启期间忽略单次轮询错误，下一秒自动恢复。
  }
}

const notify = (message, color = 'success') => {
  snackbar.value = {visible: true, message, color}
}

onMounted(() => {
  getViews()
  pollStatus()
  timer.value = window.setInterval(pollStatus, 1000)
})
onUnmounted(() => window.clearInterval(timer.value))
</script>
