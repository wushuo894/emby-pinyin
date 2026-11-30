<template>
  <v-dialog v-model="visible" max-width="680" scrollable>
    <v-card rounded="xl">
      <v-card-title class="d-flex align-center justify-space-between px-6 pt-6">
        <span class="text-h6">服务设置</span>
        <v-btn icon="mdi-close" variant="text" @click="visible = false"/>
      </v-card-title>
      <v-card-text class="px-6 pt-4">
        <v-alert v-if="saveError" type="error" variant="tonal" class="mb-4">{{ saveError }}</v-alert>
        <v-form @submit.prevent="save">
          <v-text-field v-model="config.host" label="Emby Host" placeholder="http://192.168.1.10:8096"
                        prepend-inner-icon="mdi-server-outline" hint="可以填写带或不带 http:// 的地址" persistent-hint/>
          <v-text-field v-model="config.key" class="mt-3" label="API Key" type="password"
                        prepend-inner-icon="mdi-key-outline"/>
          <v-divider class="my-5"/>
          <div class="text-subtitle-2 mb-2">排序策略</div>
          <v-select v-model="config.pinyinMode" :items="pinyinModes" item-title="title" item-value="value"
                    label="Pinyin Mode" prepend-inner-icon="mdi-sort-alphabetical-ascending"/>
          <div class="text-subtitle-2 mt-3 mb-1">定时任务</div>
          <div class="d-flex align-center ga-3">
            <v-switch v-model="config.cron" color="primary" hide-details inset/>
            <v-text-field v-model="config.cronStr" :disabled="!config.cron" label="Cron 表达式"
                          placeholder="0 1 * * *" hide-details/>
          </div>
          <v-switch v-model="config.isInnerIP" class="mt-3" color="primary" label="仅允许内网访问" hide-details/>
          <v-switch v-model="config.debug" color="primary" label="Debug 日志" hide-details/>
          <div class="d-flex align-center justify-space-between mt-6 text-body-2 text-medium-emphasis">
            <span>当前版本</span><span class="font-mono">{{ version }}</span>
          </div>
        </v-form>
      </v-card-text>
      <v-card-actions class="px-6 pb-6">
        <v-spacer/>
        <v-btn variant="text" @click="visible = false">取消</v-btn>
        <v-btn color="primary" :loading="saving" prepend-icon="mdi-content-save-outline" @click="save">保存设置</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script setup>
import {ref} from 'vue'
import api from './api.js'

const emit = defineEmits(['saved', 'ready'])
const visible = ref(false)
const saving = ref(false)
const saveError = ref('')
const version = ref('—')
const pinyinModes = [
  {title: '全拼（chu men de shi jie）', value: 'PINYIN'},
  {title: '首字母（c m d s j）', value: 'FIRST_LETTER'},
  {title: '前置字母（c_楚门的世界）', value: 'PREFIX'},
  {title: '默认（保持原名）', value: 'DEFAULT'},
]
const config = ref({host: '', key: '', debug: false, cron: false, cronStr: '0 1 * * *', pinyinMode: 'PINYIN', isInnerIP: false, cronIds: []})

// 打开设置时同时读取配置和版本，保持弹窗内容与服务端一致。
const show = async () => {
  visible.value = true
  saveError.value = ''
  try {
    const [configResult, versionResult] = await Promise.all([api.get('/api/config'), api.get('/api/version')])
    config.value = {...config.value, ...(configResult.data || {})}
    version.value = versionResult.data || '—'
    emit('ready')
  } catch {
    // 主页面会展示连接错误，弹窗保留默认值以便用户修正配置。
  }
}

// 保存配置后通知主页面重新获取媒体库。
const save = async () => {
  saving.value = true
  saveError.value = ''
  try {
    await api.post('/api/config', config.value)
    visible.value = false
    emit('saved')
  } catch (error) {
    saveError.value = error.message
  } finally {
    saving.value = false
  }
}

defineExpose({show})
</script>
