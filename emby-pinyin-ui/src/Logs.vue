<template>
  <v-dialog v-model="visible" max-width="1100" scrollable>
    <v-card rounded="xl">
      <v-card-title class="d-flex align-center justify-space-between px-6 pt-6">
        <span class="text-h6">运行日志</span>
        <v-btn icon="mdi-close" variant="text" @click="visible = false"/>
      </v-card-title>
      <v-card-text class="px-6 pt-3">
        <div class="d-flex flex-wrap align-center justify-space-between ga-3 mb-4">
          <div class="d-flex flex-wrap ga-1">
            <v-checkbox v-for="level in levels" :key="level" v-model="selectedLevels" :label="level" :value="level"
                        density="compact" hide-details color="primary" @change="renderLogs"/>
          </div>
          <div class="d-flex align-center ga-2">
            <v-select v-model="selectedLoggerNames" :items="loggerNames" label="Logger" multiple clearable hide-details
                      density="compact" max-width="280" @update:model-value="renderLogs"/>
            <v-btn icon="mdi-refresh" variant="tonal" :loading="loading" aria-label="刷新日志" @click="getLogs"/>
            <v-btn icon="mdi-delete-outline" variant="tonal" :loading="clearing" aria-label="清理日志" @click="clearLogs"/>
          </div>
        </div>
        <div class="log-console">
          <v-progress-linear v-if="loading" indeterminate color="primary"/>
          <div v-if="errorMessage" class="text-error text-body-2 mb-2">{{ errorMessage }}</div>
          <pre>{{ filteredText }}</pre>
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
const errorMessage = ref('')
const logs = ref([])
const levels = ['DEBUG', 'INFO', 'WARN', 'ERROR']
const selectedLevels = ref([...levels])
const selectedLoggerNames = ref([])
const loggerNames = computed(() => [...new Set(logs.value.map((entry) => entry.loggerName))])
const filteredText = computed(() => logs.value
    .filter((entry) => selectedLevels.value.includes(entry.level))
    .filter((entry) => !selectedLoggerNames.value.length || selectedLoggerNames.value.includes(entry.loggerName))
    .map((entry) => entry.message).join('\n'))

// 拉取日志并交给计算属性完成等级和 logger 过滤。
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

// 保留方法名供筛选控件触发，实际文本由 computed 自动更新。
const renderLogs = () => filteredText.value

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
  selectedLevels.value = [...levels]
  selectedLoggerNames.value = []
  getLogs()
}

defineExpose({show})
</script>
