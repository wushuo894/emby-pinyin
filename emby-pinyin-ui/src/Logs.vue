<template>
  <v-dialog v-model="visible" max-width="1040" scrollable>
    <v-card class="ep-dialog-card" rounded="xl">
      <div class="ep-dialog-header">
        <div class="d-flex align-center ga-3">
          <v-avatar color="primary" variant="tonal" size="38" rounded="lg">
            <v-icon icon="mdi-console-line" size="20"/>
          </v-avatar>
          <div>
            <div class="d-flex align-center ga-2">
              <span class="text-h6 font-weight-bold" style="line-height: 1.25">运行日志</span>
              <v-chip size="x-small" variant="tonal" class="font-mono tabular-nums">
                {{ filteredEntries.length }} / {{ logs.length }}
              </v-chip>
            </div>
            <div class="text-caption text-medium-emphasis mt-1">实时查看服务端任务调度、排序记录与异常信息</div>
          </div>
        </div>
        <v-btn icon="mdi-close" variant="text" size="small" aria-label="关闭日志" @click="visible = false"/>
      </div>

      <v-card-text class="px-6 py-4">
        <div class="d-flex flex-wrap align-center justify-space-between ga-3 mb-4">
          <div class="d-flex flex-wrap align-center ga-2">
            <v-chip
                v-for="level in levels"
                :key="level"
                size="small"
                :color="isLevelSelected(level) ? levelColor(level) : undefined"
                :variant="isLevelSelected(level) ? 'tonal' : 'outlined'"
                class="font-mono"
                @click="toggleLevel(level)"
            >
              {{ level }}
              <span class="ml-1 opacity-70 tabular-nums">{{ levelCounts[level] || 0 }}</span>
            </v-chip>
          </div>

          <div class="d-flex flex-wrap align-center ga-2">
            <v-text-field
                v-model="keyword"
                placeholder="筛选关键字..."
                prepend-inner-icon="mdi-magnify"
                density="compact"
                hide-details
                clearable
                style="width: 190px"
            />
            <v-select
                v-model="selectedLoggerNames"
                :items="loggerNames"
                label="Logger"
                multiple
                clearable
                hide-details
                density="compact"
                style="width: 190px"
            />
            <v-tooltip :text="copied ? '已复制日志' : '复制当前日志'">
              <template #activator="{props}">
                <v-btn
                    v-bind="props"
                    :icon="copied ? 'mdi-check' : 'mdi-content-copy'"
                    :color="copied ? 'success' : undefined"
                    variant="tonal"
                    size="small"
                    :disabled="!filteredEntries.length"
                    aria-label="复制当前日志"
                    @click="copyLogs"
                />
              </template>
            </v-tooltip>
            <v-tooltip text="刷新日志">
              <template #activator="{props}">
                <v-btn
                    v-bind="props"
                    icon="mdi-refresh"
                    variant="tonal"
                    size="small"
                    :loading="loading"
                    aria-label="刷新日志"
                    @click="getLogs"
                />
              </template>
            </v-tooltip>
            <v-tooltip text="清空日志">
              <template #activator="{props}">
                <v-btn
                    v-bind="props"
                    icon="mdi-delete-outline"
                    variant="tonal"
                    color="error"
                    size="small"
                    :loading="clearing"
                    :disabled="!logs.length"
                    aria-label="清理日志"
                    @click="clearLogs"
                />
              </template>
            </v-tooltip>
          </div>
        </div>

        <v-alert v-if="errorMessage" type="error" variant="tonal" rounded="lg" class="mb-3">
          {{ errorMessage }}
        </v-alert>

        <div class="log-console">
          <v-progress-linear v-if="loading" indeterminate color="primary" height="2"/>

          <div v-if="!filteredEntries.length && !loading" class="log-empty">
            <v-icon icon="mdi-text-box-remove-outline" size="28"/>
            <span>{{ logs.length ? '没有符合当前筛选条件的日志' : '暂无运行日志' }}</span>
          </div>

          <div v-for="(entry, index) in filteredEntries" :key="index" class="log-row">
            <span v-if="entry.time" class="log-time">{{ entry.time }}</span>
            <span class="log-level" :class="`log-level-${entry.level}`">{{ entry.level }}</span>
            <span v-if="entry.loggerName" class="log-logger">[{{ entry.loggerName }}]</span>
            <span class="log-message">{{ entry.body }}</span>
          </div>
        </div>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

<script setup>
import {computed, ref} from 'vue'
import api from './api.js'

const visible = ref(false)
const loading = ref(false)
const clearing = ref(false)
const copied = ref(false)
const errorMessage = ref('')
const keyword = ref('')
const logs = ref([])
const levels = ['DEBUG', 'INFO', 'WARN', 'ERROR']
const selectedLevels = ref([...levels])
const selectedLoggerNames = ref([])

const loggerNames = computed(() => [...new Set(logs.value.map((entry) => entry.loggerName).filter(Boolean))])

const levelCounts = computed(() => {
  const counts = {DEBUG: 0, INFO: 0, WARN: 0, ERROR: 0}
  logs.value.forEach((entry) => {
    if (entry.level in counts) counts[entry.level] += 1
  })
  return counts
})

// 解析服务端统一格式的日志行：YYYY-MM-DD HH:MM:SS LEVEL logger - message
const parseLogEntry = (entry) => {
  const raw = String(entry.message || '')
  const match = raw.match(/^(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2})\s+(DEBUG|INFO|WARN|ERROR)\s+(\S+)\s+-\s+([\s\S]*)$/)
  if (match) {
    return {
      raw,
      time: match[1],
      level: entry.level || match[2],
      loggerName: entry.loggerName || match[3],
      body: match[4],
    }
  }
  return {
    raw,
    time: '',
    level: entry.level || 'INFO',
    loggerName: entry.loggerName || '',
    body: raw,
  }
}

const filteredEntries = computed(() => {
  const search = (keyword.value || '').trim().toLowerCase()
  return logs.value
      .filter((entry) => selectedLevels.value.includes(entry.level))
      .filter((entry) => !selectedLoggerNames.value.length || selectedLoggerNames.value.includes(entry.loggerName))
      .filter((entry) => !search || String(entry.message || '').toLowerCase().includes(search))
      .map(parseLogEntry)
})

const isLevelSelected = (level) => selectedLevels.value.includes(level)

const toggleLevel = (level) => {
  if (isLevelSelected(level)) {
    selectedLevels.value = selectedLevels.value.filter((item) => item !== level)
  } else {
    selectedLevels.value = [...selectedLevels.value, level]
  }
}

const levelColor = (level) => {
  if (level === 'ERROR') return 'error'
  if (level === 'WARN') return 'warning'
  if (level === 'INFO') return 'success'
  return 'secondary'
}

// 拉取日志并交给计算属性完成等级、logger 与关键字过滤。
const getLogs = async () => {
  loading.value = true
  errorMessage.value = ''
  try {
    const result = await api.get('/api/logs')
    logs.value = result.data || []
  } catch (error) {
    errorMessage.value = error.message
  } finally {
    loading.value = false
  }
}

const copyLogs = async () => {
  try {
    const text = filteredEntries.value.map((entry) => entry.raw).join('\n')
    await navigator.clipboard.writeText(text)
    copied.value = true
    window.setTimeout(() => {
      copied.value = false
    }, 2000)
  } catch {
    // 忽略受限环境下的剪贴板限制。
  }
}

// 清空内存日志后立即刷新显示，避免页面保留已删除内容。
const clearLogs = async () => {
  clearing.value = true
  try {
    await api.del('/api/logs')
    await getLogs()
  } catch (error) {
    errorMessage.value = error.message
  } finally {
    clearing.value = false
  }
}

const show = () => {
  visible.value = true
  errorMessage.value = ''
  keyword.value = ''
  copied.value = false
  selectedLevels.value = [...levels]
  selectedLoggerNames.value = []
  getLogs()
}

defineExpose({show})
</script>
