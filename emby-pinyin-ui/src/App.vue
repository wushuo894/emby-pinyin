<template>
  <v-app class="ep-app">
    <v-main class="ep-main">
      <v-container class="page-shell py-6 py-md-10 px-4">
        <v-card class="app-card" rounded="xl">
          <!-- 顶部品牌与全局操作栏 -->
          <header class="app-header">
            <div class="d-flex flex-wrap align-center justify-space-between ga-4">
              <div class="d-flex align-center ga-3">
                <div class="brand-mark" aria-hidden="true">
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
                    <path d="M5 6.5L13.5 12L5 17.5V6.5Z" fill="var(--ep-accent)"/>
                    <path d="M15.5 7.5H20M15.5 12H19M15.5 16.5H18" stroke="var(--ep-accent)" stroke-width="2" stroke-linecap="round"/>
                  </svg>
                </div>
                <div>
                  <h1 class="brand-title">Emby Pinyin</h1>
                  <p class="brand-subtitle">为 Emby 媒体库生成稳定、可控的中文拼音排序</p>
                </div>
              </div>

              <div class="d-flex align-center ga-2">
                <v-tooltip :text="isDark ? '切换到浅色外观' : '切换到深色外观'">
                  <template #activator="{props}">
                    <v-btn
                        v-bind="props"
                        id="theme-toggle-btn"
                        class="header-btn"
                        :icon="isDark ? 'mdi-weather-sunny' : 'mdi-weather-night'"
                        size="small"
                        :aria-label="isDark ? '切换到浅色外观' : '切换到深色外观'"
                        @click="toggleTheme"
                    />
                  </template>
                </v-tooltip>
                <v-btn
                    id="open-logs-btn"
                    class="header-btn"
                    prepend-icon="mdi-text-box-outline"
                    size="small"
                    height="36"
                    @click="logsRef?.show()"
                >
                  日志
                </v-btn>
                <v-btn
                    id="open-config-btn"
                    class="header-btn"
                    prepend-icon="mdi-cog-outline"
                    size="small"
                    height="36"
                    @click="configRef?.show()"
                >
                  设置
                </v-btn>
              </div>
            </div>
          </header>

          <!-- 主体工作区 -->
          <section class="app-body">
            <v-alert
                v-if="!configReady"
                type="warning"
                variant="tonal"
                rounded="lg"
                class="mb-4"
                closable
            >
              <div class="d-flex flex-wrap align-center justify-space-between ga-3">
                <span class="text-body-2">尚未连接到 Emby 服务，请先在设置中填写服务器地址和 API Key。</span>
                <v-btn size="small" color="warning" variant="flat" @click="configRef?.show()">前往设置</v-btn>
              </div>
            </v-alert>

            <div class="toolbar">
              <div class="toolbar-actions">
                <v-btn
                    id="start-sort-btn"
                    class="primary-action-btn"
                    color="primary"
                    variant="flat"
                    :loading="startLoading"
                    :disabled="!selectedViews.length || status.start || status.loading"
                    prepend-icon="mdi-play"
                    @click="start"
                >
                  {{ selectedViews.length ? `开始排序 (${selectedViews.length})` : '开始排序' }}
                </v-btn>

                <v-btn
                    id="refresh-views-btn"
                    class="subtle-action-btn"
                    variant="tonal"
                    :loading="viewsLoading"
                    prepend-icon="mdi-refresh"
                    @click="getViews"
                >
                  刷新
                </v-btn>

                <v-divider vertical class="mx-1 my-1"/>

                <v-btn
                    id="enable-cron-btn"
                    class="subtle-action-btn"
                    variant="text"
                    :disabled="!nonCronViews.length || cronLoading"
                    :loading="cronLoading"
                    prepend-icon="mdi-calendar-plus-outline"
                    @click="updateCron(true)"
                >
                  设置定时
                </v-btn>

                <v-btn
                    id="disable-cron-btn"
                    class="subtle-action-btn"
                    variant="text"
                    :disabled="!cronViews.length || cronLoading"
                    :loading="cronLoading"
                    prepend-icon="mdi-calendar-remove-outline"
                    @click="updateCron(false)"
                >
                  取消定时
                </v-btn>
              </div>

              <v-text-field
                  v-if="views.length > 0"
                  id="search-views-input"
                  v-model="searchQuery"
                  class="toolbar-search"
                  placeholder="搜索媒体库..."
                  prepend-inner-icon="mdi-magnify"
                  density="compact"
                  hide-details
                  clearable
              />
            </div>

            <div v-if="selectedViews.length > 0" class="selection-bar">
              <div class="d-flex align-center ga-2">
                <v-icon icon="mdi-check-circle-outline" size="16" color="primary"/>
                <span>
                  已选择 <strong>{{ selectedViews.length }}</strong> / {{ views.length }} 个媒体库
                </span>
              </div>
              <v-btn size="x-small" variant="text" color="primary" @click="selectedViews = []">
                取消选择
              </v-btn>
            </div>

            <!-- 媒体库列表 -->
            <div class="table-frame">
              <div v-if="viewsLoading && !views.length" class="pa-4">
                <v-skeleton-loader
                    v-for="n in 5"
                    :key="n"
                    type="list-item-two-line"
                    class="mb-1"
                    color="transparent"
                />
              </div>

              <v-data-table
                  v-else
                  v-model="selectedViews"
                  :headers="headers"
                  :items="filteredViews"
                  item-value="id"
                  show-select
                  return-object
                  hide-default-footer
                  :items-per-page="-1"
                  :loading="viewsLoading"
                  :row-props="getRowProps"
                  class="views-table"
                  @click:row="handleRowClick"
              >
                <template #item.name="{item}">
                  <div class="library-name-cell">
                    <span class="library-icon" :class="{'is-selected': isSelected(item)}">
                      <v-icon :icon="getLibraryIcon(item.name)" size="17"/>
                    </span>
                    <div class="library-text">
                      <span class="library-name">{{ item.name }}</span>
                      <span class="library-id-mobile font-mono tabular-nums">ID {{ item.id }}</span>
                    </div>
                  </div>
                </template>

                <template #item.id="{item}">
                  <span class="id-badge font-mono tabular-nums">{{ item.id }}</span>
                </template>

                <template #item.cron="{item}">
                  <span class="status-pill" :class="item.cron ? 'is-enabled' : 'is-disabled'">
                    <span class="status-dot"/>
                    {{ item.cron ? '已启用' : '未启用' }}
                  </span>
                </template>

                <template #no-data>
                  <div class="empty-state">
                    <div class="empty-icon">
                      <v-icon :icon="searchQuery ? 'mdi-magnify-close' : 'mdi-folder-play-outline'" size="24"/>
                    </div>
                    <div class="text-body-1 font-weight-medium mb-1">
                      {{ searchQuery ? '没有匹配的媒体库' : '暂未读取到媒体库' }}
                    </div>
                    <div class="text-body-2 text-medium-emphasis mb-4">
                      {{ searchQuery ? '请尝试更换关键词，或清空筛选条件。' : '请确认 Emby 地址与 API Key 配置正确，然后重新加载。' }}
                    </div>
                    <v-btn v-if="searchQuery" size="small" variant="tonal" @click="searchQuery = ''">
                      清空搜索
                    </v-btn>
                    <div v-else class="d-inline-flex ga-2">
                      <v-btn size="small" color="primary" variant="flat" prepend-icon="mdi-cog-outline" @click="configRef?.show()">
                        打开设置
                      </v-btn>
                      <v-btn size="small" variant="tonal" prepend-icon="mdi-refresh" @click="getViews">
                        重试连接
                      </v-btn>
                    </div>
                  </div>
                </template>
              </v-data-table>
            </div>
          </section>

          <!-- 底部任务进度栏 -->
          <footer class="progress-footer">
            <div class="progress-meta">
              <div class="d-flex flex-wrap align-center ga-3">
                <span class="progress-state">
                  <v-icon
                      :icon="statusMeta.icon"
                      :color="statusMeta.color"
                      size="18"
                      :class="{'is-spinning': status.loading || status.start}"
                  />
                  <span>{{ statusMeta.label }}</span>
                </span>
                <span v-if="views.length > 0" class="text-caption text-medium-emphasis tabular-nums">
                  共 {{ views.length }} 个媒体库 · {{ enabledCronCount }} 个已启用定时
                </span>
              </div>

              <div class="progress-numbers">
                <span class="text-caption text-medium-emphasis font-mono">
                  {{ status.current }} / {{ status.total }}
                </span>
                <span class="progress-percent font-mono" :class="{'text-primary': status.start || progress >= 100}">
                  {{ progress.toFixed(2) }}%
                </span>
              </div>
            </div>

            <v-progress-linear
                class="progress-track"
                :model-value="progress"
                :indeterminate="status.loading"
                color="primary"
                bg-color="secondary"
                bg-opacity="0.16"
                height="6"
                rounded
            />
          </footer>
        </v-card>
      </v-container>
    </v-main>

    <ConfigDialog ref="configRef" @saved="handleConfigSaved" @ready="configReady = true"/>
    <LogsDialog ref="logsRef"/>

    <v-snackbar
        v-model="snackbar.visible"
        :color="snackbar.color"
        location="bottom right"
        rounded="lg"
        timeout="3200"
    >
      <div class="d-flex align-center ga-2">
        <v-icon :icon="snackbar.color === 'error' ? 'mdi-alert-circle-outline' : 'mdi-check-circle-outline'" size="18"/>
        <span>{{ snackbar.message }}</span>
      </div>
      <template #actions>
        <v-btn variant="text" size="small" @click="snackbar.visible = false">关闭</v-btn>
      </template>
    </v-snackbar>
  </v-app>
</template>

<script setup>
import {computed, onMounted, onUnmounted, ref, watch} from 'vue'
import {useTheme} from 'vuetify'
import api from './api.js'
import ConfigDialog from './Config.vue'
import LogsDialog from './Logs.vue'

const THEME_STORAGE_KEY = 'emby-pinyin-theme'
const theme = useTheme()

const headers = [
  {title: '媒体库名称', key: 'name'},
  {title: '媒体库 ID', key: 'id', width: '24%'},
  {title: '定时任务', key: 'cron', align: 'end', width: '124px'},
]

const views = ref([])
const selectedViews = ref([])
const searchQuery = ref('')
const viewsLoading = ref(false)
const startLoading = ref(false)
const cronLoading = ref(false)
const configReady = ref(true)
const configRef = ref()
const logsRef = ref()
const timer = ref()
const status = ref({total: 0, current: 0, loading: false, start: false})
const snackbar = ref({visible: false, message: '', color: 'success'})

const isDark = computed(() => theme.global.current.value.dark)
const enabledCronCount = computed(() => views.value.filter((item) => item.cron).length)
const cronViews = computed(() => selectedViews.value.filter((item) => item.cron))
const nonCronViews = computed(() => selectedViews.value.filter((item) => !item.cron))
const selectedIdSet = computed(() => new Set(selectedViews.value.map((item) => item.id)))

const filteredViews = computed(() => {
  const keyword = (searchQuery.value || '').trim().toLowerCase()
  if (!keyword) return views.value
  return views.value.filter((item) =>
      String(item.name || '').toLowerCase().includes(keyword) ||
      String(item.id || '').toLowerCase().includes(keyword),
  )
})

const progress = computed(() => {
  if (status.value.total > 0) return Math.min(100, (status.value.current / status.value.total) * 100)
  return status.value.loading ? 50 : 0
})

const statusMeta = computed(() => {
  if (status.value.loading) {
    return {label: '正在读取媒体项目…', icon: 'mdi-loading', color: 'primary'}
  }
  if (status.value.start) {
    return {label: '正在更新拼音排序…', icon: 'mdi-sync', color: 'primary'}
  }
  if (status.value.total > 0 && status.value.current >= status.value.total) {
    return {label: '排序任务已完成', icon: 'mdi-check-circle', color: 'success'}
  }
  return {label: '等待任务', icon: 'mdi-check-circle-outline', color: 'secondary'}
})

// 同步 HTML 根属性和浏览器地址栏主题色，确保自定义 CSS 变量与 Vuetify 主题一致。
const syncThemeAttributes = (mode) => {
  document.documentElement.dataset.theme = mode
  const meta = document.querySelector('meta[name="theme-color"]')
  if (meta) meta.setAttribute('content', mode === 'dark' ? '#0d1117' : '#f3f5f8')
}

const toggleTheme = () => {
  const next = isDark.value ? 'light' : 'dark'
  if (typeof theme.change === 'function') {
    theme.change(next)
  } else {
    theme.global.name.value = next
  }
  try {
    window.localStorage.setItem(THEME_STORAGE_KEY, next)
  } catch {
    // 忽略受限环境下的本地存储错误。
  }
}

watch(() => theme.global.name.value, syncThemeAttributes, {immediate: true})

const isSelected = (item) => selectedIdSet.value.has(item.id)

const getRowProps = ({item}) => ({
  class: isSelected(item) ? 'ep-row-selected' : '',
})

const handleRowClick = (event, {item}) => {
  if (event?.target?.closest('input, button, .v-selection-control')) return
  if (isSelected(item)) {
    selectedViews.value = selectedViews.value.filter((selected) => selected.id !== item.id)
  } else {
    selectedViews.value = [...selectedViews.value, item]
  }
}

// 根据常见中文媒体库名称匹配更直观的图标，未命中时使用通用媒体库图标。
const getLibraryIcon = (name = '') => {
  if (/电影|影片|movie|film/i.test(name)) return 'mdi-movie-open-outline'
  if (/剧|番|动画|动漫|anime|tv|series/i.test(name)) return 'mdi-television-classic'
  if (/音乐|歌曲|music|audio/i.test(name)) return 'mdi-music-note-outline'
  if (/纪录|记录|doc/i.test(name)) return 'mdi-earth'
  if (/照片|相册|photo|image/i.test(name)) return 'mdi-image-multiple-outline'
  return 'mdi-folder-play-outline'
}

// 读取媒体库列表，页面刷新和配置保存都会调用此方法。
const getViews = async () => {
  viewsLoading.value = true
  try {
    const result = await api.get('/api/views')
    views.value = result.data || []
    configReady.value = true
    selectedViews.value = selectedViews.value.filter((selected) => views.value.some((view) => view.id === selected.id))
  } catch (error) {
    configReady.value = false
    notify(error.message, 'error')
  } finally {
    viewsLoading.value = false
  }
}

const handleConfigSaved = async () => {
  notify('设置已保存')
  await getViews()
}

// 启动后台排序任务，Go 服务会立即返回并由轮询更新进度。
const start = async () => {
  startLoading.value = true
  try {
    const result = await api.post('/api/pinyin', selectedViews.value)
    notify(result.message)
    await pollStatus()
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
