<template>
  <v-dialog v-model="visible" max-width="640" scrollable>
    <v-card class="ep-dialog-card" rounded="xl">
      <div class="ep-dialog-header">
        <div class="d-flex align-center ga-3">
          <v-avatar color="primary" variant="tonal" size="38" rounded="lg">
            <v-icon icon="mdi-cog-outline" size="20"/>
          </v-avatar>
          <div>
            <div class="text-h6 font-weight-bold" style="line-height: 1.25">服务设置</div>
            <div class="text-caption text-medium-emphasis mt-1">配置 Emby 连接信息、排序策略与定时同步计划</div>
          </div>
        </div>
        <v-btn icon="mdi-close" variant="text" size="small" aria-label="关闭设置" @click="visible = false"/>
      </div>

      <v-card-text class="px-6 py-5">
        <v-alert v-if="saveError" type="error" variant="tonal" rounded="lg" class="mb-5">
          {{ saveError }}
        </v-alert>

        <v-form @submit.prevent="save">
          <!-- Emby 连接配置 -->
          <div class="settings-section">
            <div class="settings-section-title">
              <v-icon icon="mdi-server-network-outline" size="16"/>
              <span>Emby 连接</span>
            </div>

            <v-text-field
                id="config-host-input"
                v-model="config.host"
                label="Emby Host"
                placeholder="http://192.168.1.10:8096"
                prepend-inner-icon="mdi-web"
                hint="支持完整地址或直接填写 IP:端口（默认按 http:// 处理）"
                persistent-hint
            />

            <v-text-field
                id="config-key-input"
                v-model="config.key"
                class="mt-4"
                label="API Key"
                :type="showKey ? 'text' : 'password'"
                prepend-inner-icon="mdi-key-variant"
                :append-inner-icon="showKey ? 'mdi-eye-off-outline' : 'mdi-eye-outline'"
                hide-details="auto"
                @click:append-inner="showKey = !showKey"
            />
          </div>

          <!-- 排序策略 -->
          <div class="settings-section">
            <div class="settings-section-title">
              <v-icon icon="mdi-sort-alphabetical-ascending" size="16"/>
              <span>排序策略</span>
            </div>

            <div class="mode-grid" role="radiogroup" aria-label="拼音排序模式">
              <button
                  v-for="mode in pinyinModes"
                  :key="mode.value"
                  type="button"
                  class="mode-option"
                  :class="{'is-active': config.pinyinMode === mode.value}"
                  :aria-pressed="config.pinyinMode === mode.value"
                  @click="config.pinyinMode = mode.value"
              >
                <div class="mode-option-head">
                  <span class="mode-option-title">{{ mode.title }}</span>
                  <v-icon
                      v-if="config.pinyinMode === mode.value"
                      icon="mdi-check-circle"
                      color="primary"
                      size="17"
                  />
                </div>
                <span class="mode-option-example font-mono">{{ mode.example }}</span>
              </button>
            </div>
            <div class="text-caption text-medium-emphasis mt-2">
              排序标题以 <code class="font-mono">#lock</code> 结尾的媒体项目将自动跳过修改。
            </div>
          </div>

          <!-- 定时与系统选项 -->
          <div class="settings-section">
            <div class="settings-section-title">
              <v-icon icon="mdi-calendar-clock-outline" size="16"/>
              <span>定时与访问控制</span>
            </div>

            <div class="setting-row">
              <div>
                <div class="setting-row-title">启用定时任务</div>
                <div class="setting-row-desc">按 Cron 计划自动对已启用定时的媒体库执行拼音排序</div>
              </div>
              <v-switch v-model="config.cron" color="primary" hide-details inset/>
            </div>

            <div v-if="config.cron" class="pb-3">
              <v-text-field
                  id="config-cron-input"
                  v-model="config.cronStr"
                  label="Cron 表达式（5 位：分 时 日 月 周）"
                  placeholder="0 1 * * *"
                  prepend-inner-icon="mdi-clock-outline"
                  class="font-mono"
                  hide-details
              />
              <div class="cron-presets">
                <v-chip
                    v-for="preset in cronPresets"
                    :key="preset.value"
                    size="small"
                    :color="config.cronStr === preset.value ? 'primary' : undefined"
                    :variant="config.cronStr === preset.value ? 'tonal' : 'outlined'"
                    @click="config.cronStr = preset.value"
                >
                  {{ preset.label }}
                </v-chip>
              </div>
            </div>

            <div class="setting-row">
              <div>
                <div class="setting-row-title">仅允许内网访问</div>
                <div class="setting-row-desc">开启后仅放行本机与局域网私网 IP 访问管理页面和 API</div>
              </div>
              <v-switch v-model="config.isInnerIP" color="primary" hide-details inset/>
            </div>

            <div class="setting-row">
              <div>
                <div class="setting-row-title">Debug 日志</div>
                <div class="setting-row-desc">记录更详细的 Emby 请求与拼音转换过程，便于排查问题</div>
              </div>
              <v-switch v-model="config.debug" color="primary" hide-details inset/>
            </div>
          </div>

          <!-- Webhook 快捷信息 -->
          <div class="settings-section">
            <div class="settings-section-title">
              <v-icon icon="mdi-webhook" size="16"/>
              <span>Emby Webhook 地址</span>
            </div>
            <div class="webhook-box">
              <span class="webhook-url font-mono">{{ webhookUrl }}</span>
              <v-btn
                  size="small"
                  variant="tonal"
                  :color="copied ? 'success' : undefined"
                  :prepend-icon="copied ? 'mdi-check' : 'mdi-content-copy'"
                  @click="copyWebhook"
              >
                {{ copied ? '已复制' : '复制' }}
              </v-btn>
            </div>
          </div>
        </v-form>
      </v-card-text>

      <div class="ep-dialog-footer">
        <span class="text-caption text-medium-emphasis font-mono">版本 v{{ version }}</span>
        <div class="d-flex align-center ga-2">
          <v-btn variant="text" @click="visible = false">取消</v-btn>
          <v-btn
              id="save-config-btn"
              color="primary"
              variant="flat"
              :loading="saving"
              prepend-icon="mdi-content-save-outline"
              @click="save"
          >
            保存设置
          </v-btn>
        </div>
      </div>
    </v-card>
  </v-dialog>
</template>

<script setup>
import {computed, ref} from 'vue'
import api from './api.js'

const emit = defineEmits(['saved', 'ready'])
const visible = ref(false)
const saving = ref(false)
const saveError = ref('')
const showKey = ref(false)
const copied = ref(false)
const version = ref('—')

const pinyinModes = [
  {title: '全拼', value: 'PINYIN', example: 'chu men de shi jie'},
  {title: '首字母', value: 'FIRST_LETTER', example: 'c m d s j'},
  {title: '前置字母', value: 'PREFIX', example: 'c_楚门的世界'},
  {title: '默认（保持原名）', value: 'DEFAULT', example: '楚门的世界'},
]

const cronPresets = [
  {label: '每天 01:00', value: '0 1 * * *'},
  {label: '每 6 小时', value: '0 */6 * * *'},
  {label: '每周日 03:00', value: '0 3 * * 0'},
]

const config = ref({
  host: '',
  key: '',
  debug: false,
  cron: false,
  cronStr: '0 1 * * *',
  pinyinMode: 'PINYIN',
  isInnerIP: false,
  cronIds: [],
})

const webhookUrl = computed(() => `${window.location.origin}/api/web_hook`)

const copyWebhook = async () => {
  try {
    await navigator.clipboard.writeText(webhookUrl.value)
    copied.value = true
    window.setTimeout(() => {
      copied.value = false
    }, 2000)
  } catch {
    // 忽略非安全上下文下的剪贴板限制。
  }
}

// 打开设置时同时读取配置和版本，保持弹窗内容与服务端一致。
const show = async () => {
  visible.value = true
  saveError.value = ''
  showKey.value = false
  copied.value = false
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
