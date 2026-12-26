<template>
  <div class="app">
    <main class="main-panel">
      <div class="panel-body">
        <section class="section-card toolbar-card top-toolbar-card">
          <div class="toolbar">
            <div class="toolbar-group">
              <button v-if="!running" class="btn btn-run" @click="runFrpc" :disabled="loading">
                <span class="btn-icon" aria-hidden="true">
                  <svg viewBox="0 0 16 16" width="14" height="14"><path fill="currentColor" d="M4 3.5v9l8-4.5-8-4.5z"/></svg>
                </span>启动
              </button>
              <button v-else class="btn btn-stop" @click="openStopConfirm" :disabled="loading">
                <span class="btn-icon" aria-hidden="true">
                  <svg viewBox="0 0 16 16" width="14" height="14"><rect fill="currentColor" x="4" y="4" width="8" height="8" rx="1"/></svg>
                </span>停止
              </button>
              <button class="btn btn-ghost" @click="openLogModal" :disabled="loading" title="运行日志">日志</button>
            </div>
            <div class="status-wrap">
              <span v-if="running" class="status running" :title="`运行中，${runningModeLabel}，PID ${pid}`">
                <span class="status-dot"></span>
                运行中 · {{ runningModeLabel }} · PID {{ pid }}
              </span>
              <span v-else class="status stopped">
                <span class="status-dot"></span>已停止
              </span>
            </div>
          </div>
        </section>

        <div class="config-tabs" role="tablist">
          <button
            :class="['config-tab', { active: activeTab === 'simple' }]"
            role="tab"
            :aria-selected="activeTab === 'simple'"
            @click="requestTab('simple')"
          >简易模式</button>
          <button
            :class="['config-tab', { active: activeTab === 'toml' }]"
            role="tab"
            :aria-selected="activeTab === 'toml'"
            @click="requestTab('toml')"
          >TOML 模式</button>
        </div>

        <section v-show="activeTab === 'simple'" class="tab-panel simple-panel">
          <div class="simple-columns">
            <div class="simple-left">
              <div class="config-tip">
                <span class="config-tip-label">配置说明</span>
                <p>简易模式仅支持 <code>tcp</code>、<code>udp</code> 端口映射；HTTP、HTTPS、STCP、XTCP 等高级协议请在 TOML 模式中配置。</p>
              </div>

              <section class="section-card connection-card">
                <div class="section-head">
                  <span class="section-title section-title--blue">连接配置</span>
                </div>
                <div class="form-grid">
                  <label class="field-block">
                    <span class="field-label">服务器</span>
                    <input v-model="form.serverAddr" type="text" placeholder="IP 或域名" />
                  </label>
                  <label class="field-block field-block--sm">
                    <span class="field-label">端口</span>
                    <input v-model.number="form.serverPort" type="number" min="1" max="65535" />
                  </label>
                  <label class="field-block field-block--wide">
                    <span class="field-label">Token</span>
                    <input v-model="form.auth.token" type="text" placeholder="认证 Token" />
                  </label>
                </div>
              </section>
            </div>

            <section class="section-card proxy-card simple-right">
              <div class="section-head">
                <span class="section-title section-title--green">代理列表</span>
                <button class="add-btn" @click="openProxyModal(-1)">+ 添加代理</button>
              </div>
              <div class="table-wrap">
                <table class="proxy-table">
                  <thead>
                    <tr>
                      <th class="col-name">名称</th>
                      <th class="col-type">类型</th>
                      <th class="col-local-ip">本地地址</th>
                      <th class="col-port">本地端口</th>
                      <th class="col-port">远程端口</th>
                      <th class="col-actions">操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-if="form.proxies.length === 0">
                      <td colspan="6" class="empty-cell">暂无代理，点击「+ 添加」</td>
                    </tr>
                    <tr v-for="(proxy, index) in form.proxies" :key="index">
                      <td class="col-name" :title="proxy.name || ''">{{ proxy.name || '-' }}</td>
                      <td class="col-type"><span class="tag">{{ proxy.type }}</span></td>
                      <td class="col-local-ip">{{ proxy.localIP }}</td>
                      <td class="col-port">{{ proxy.localPort || '-' }}</td>
                      <td class="col-port">{{ proxy.remotePort || '-' }}</td>
                      <td class="col-actions">
                        <button class="link-btn" @click="openRemoteProxy(proxy)" :title="remoteProxyUrl(proxy) || '请先填写服务器地址'">打开</button>
                        <button class="link-btn" @click="openProxyModal(index)">编辑</button>
                        <button class="link-btn danger" @click="removeProxy(index)">删除</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </section>
          </div>

          <div class="tab-actions">
            <button class="btn btn-default" @click="loadSimpleConfig" :disabled="loading">重新加载</button>
            <button class="btn btn-primary" @click="saveSimpleConfig" :disabled="loading || running">保存配置</button>
            <button v-if="running" class="btn btn-restart" @click="saveSimpleAndRestart" :disabled="loading">保存并重启</button>
          </div>
        </section>

        <section v-show="activeTab === 'toml'" class="tab-panel toml-panel">
          <div class="section-card toml-card">
            <div class="section-head">
              <span class="section-title section-title--purple">TOML 配置</span>
            </div>
            <div ref="tomlEditorRef" class="toml-editor"></div>
          </div>

          <div class="tab-actions">
            <button class="btn btn-default" @click="loadTomlConfig" :disabled="loading">重新加载</button>
            <button class="btn btn-primary" @click="saveTomlConfig" :disabled="loading || running">保存配置</button>
            <button v-if="running" class="btn btn-restart" @click="saveTomlAndRestart" :disabled="loading">保存并重启</button>
          </div>
        </section>

        <div v-if="message" :class="['msg', msgType]">{{ message }}</div>
      </div>
    </main>

    <Teleport to="body">
      <div v-if="tabBlockVisible" class="modal-mask" @click.self="closeTabBlock">
        <div class="modal modal-confirm">
          <div class="modal-header">
            <span>无法切换配置</span>
            <button class="modal-close" @click="closeTabBlock">&times;</button>
          </div>
          <div class="modal-body">
            <p class="confirm-text">当前正在运行{{ runningModeLabel }}，请先停止服务后再切换配置。</p>
          </div>
          <div class="modal-footer">
            <button class="btn btn-primary" @click="closeTabBlock">知道了</button>
          </div>
        </div>
      </div>

      <div v-if="privacyModalVisible" class="modal-mask privacy-mask">
        <div class="modal modal-privacy">
          <div class="modal-header">
            <span>隐私政策与用户协议</span>
          </div>
          <div class="modal-body privacy-body">
            <p class="privacy-intro">
              Frpc 客户端是独立的第三方 frp 图形化客户端，与 frp 项目官方、绿联官方均无隶属关系。
              使用前请阅读并同意以下内容：
            </p>
            <ul class="privacy-list">
              <li>应用不创建账号，不收集账号、通讯录、位置或浏览历史等个人信息。</li>
              <li>服务器地址、端口、Token、代理配置和日志仅保存在 NAS 本地应用数据目录。</li>
              <li>启动 frpc 后，配置只会发送到你指定的 frps 服务器，不会上传到开发者服务器。</li>
              <li>Token 以明文 JSON 保存在本地，请保护 NAS 登录权限。</li>
              <li>本应用适合 3 周岁及以上用户使用。</li>
            </ul>
            <p class="privacy-links">
              完整内容：
              <a :href="privacyUrl" target="_blank" rel="noopener">隐私政策</a>
              <span>·</span>
              <a :href="termsUrl" target="_blank" rel="noopener">用户协议</a>
            </p>
            <p v-if="privacyDeclined" class="modal-error">需要同意隐私政策和用户协议后才能使用本应用。</p>
          </div>
          <div class="modal-footer">
            <button @click="declinePrivacy">不同意</button>
            <button class="btn btn-primary" @click="acceptPrivacy">同意并继续</button>
          </div>
        </div>
      </div>

      <div v-if="logModalVisible" class="modal-mask" @click.self="closeLogModal">
        <div class="modal modal-lg">
          <div class="modal-header">
            <span>运行日志</span>
            <div class="modal-header-actions">
              <button class="ghost sm" @click="loadLog()" :disabled="logLoading">刷新</button>
              <button class="modal-close" @click="closeLogModal">&times;</button>
            </div>
          </div>
          <div class="modal-body modal-body-log">
            <pre ref="logBoxRef" class="log" v-html="logHtml"></pre>
          </div>
          <div class="modal-footer">
            <span v-if="running" class="log-hint">最近 256 KB，运行中每 2 秒自动刷新</span>
            <button @click="closeLogModal">关闭</button>
          </div>
        </div>
      </div>

      <div v-if="stopConfirmVisible" class="modal-mask" @click.self="closeStopConfirm">
        <div class="modal modal-confirm">
          <div class="modal-header">
            <span>停止 FRPC</span>
            <button class="modal-close" @click="closeStopConfirm">&times;</button>
          </div>
          <div class="modal-body">
            <p class="confirm-text">确定要停止 FRPC 客户端吗？停止后当前内网穿透连接将中断。</p>
          </div>
          <div class="modal-footer">
            <button @click="closeStopConfirm">取消</button>
            <button class="btn btn-stop" @click="confirmStopFrpc" :disabled="loading">停止</button>
          </div>
        </div>
      </div>

      <div v-if="proxyModalVisible" class="modal-mask" @click.self="closeProxyModal">
        <div class="modal">
          <div class="modal-header">
            <span>{{ editingProxyIndex === -1 ? '添加代理' : '编辑代理' }}</span>
            <button class="modal-close" @click="closeProxyModal">&times;</button>
          </div>
          <div class="modal-body">
            <div class="modal-grid">
              <label class="field">
                <span>名称</span>
                <input v-model="proxyDraft.name" type="text" placeholder="localTest" />
              </label>
              <label class="field">
                <span>类型</span>
                <select v-model="proxyDraft.type">
                  <option value="tcp">tcp</option>
                  <option value="udp">udp</option>
                </select>
              </label>
              <label class="field">
                <span>本地 IP</span>
                <input v-model="proxyDraft.localIP" type="text" placeholder="127.0.0.1" />
              </label>
              <label class="field">
                <span>本地端口</span>
                <input v-model.number="proxyDraft.localPort" type="number" min="1" max="65535" />
              </label>
              <label class="field">
                <span>远程端口</span>
                <input v-model.number="proxyDraft.remotePort" type="number" min="1" max="65535" />
              </label>
            </div>
            <div v-if="modalError" class="modal-error">{{ modalError }}</div>
          </div>
          <div class="modal-footer">
            <button @click="closeProxyModal">取消</button>
            <button class="btn btn-primary" @click="confirmProxyModal">确定</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick, watch } from 'vue'
import { minimalSetup, EditorView } from 'codemirror'
import { lineNumbers, highlightActiveLine, highlightActiveLineGutter } from '@codemirror/view'
import { EditorState } from '@codemirror/state'
import { StreamLanguage, bracketMatching } from '@codemirror/language'
import { toml } from '@codemirror/legacy-modes/mode/toml'
import { oneDark } from '@codemirror/theme-one-dark'
import { ansiToHtml } from './ansi.ts'

const log = ref('')
const logBoxRef = ref(null)
const loading = ref(false)
const logLoading = ref(false)
const logModalVisible = ref(false)
const stopConfirmVisible = ref(false)
const running = ref(false)
const pid = ref(null)
const message = ref('')
const msgType = ref('')
const privacyModalVisible = ref(false)
const privacyDeclined = ref(false)
const tabBlockVisible = ref(false)
const activeTab = ref('simple')
const runningMode = ref('json')
const tomlText = ref('')
const tomlEditorRef = ref(null)

const privacyUrl = 'https://github.com/yougood6/ugreen-frpc-public/blob/main/PRIVACY.md'
const termsUrl = 'https://github.com/yougood6/ugreen-frpc-public/blob/main/USER_AGREEMENT.md'
const PRIVACY_KEY = 'frpc.privacyAccepted.v1'
const TAB_KEY = 'frpc.activeTab.v1'

const proxyModalVisible = ref(false)
const editingProxyIndex = ref(-1)
const proxyDraft = ref(defaultProxy())
const modalError = ref('')
const jsonText = ref('')
const jsonError = ref('')

let pollTimer = null
let tomlEditor = null
let syncLock = false
let jsonFocused = false
let jsonInputTimer = null
let pendingFormSync = false

function defaultProxy() {
  return {
    name: '',
    type: 'tcp',
    localIP: '127.0.0.1',
    localPort: 80,
    remotePort: 0
  }
}

function defaultForm() {
  return {
    serverAddr: '',
    serverPort: null,
    auth: { token: '' },
    proxies: []
  }
}

const DEFAULT_LOGIN_FAIL_EXIT = false

function ensureLoginFailExit(cfg) {
  if (!cfg || typeof cfg !== 'object' || Array.isArray(cfg)) return cfg
  if (!('loginFailExit' in cfg)) {
    return { ...cfg, loginFailExit: DEFAULT_LOGIN_FAIL_EXIT }
  }
  return cfg
}

const form = ref(defaultForm())

const runningModeLabel = computed(() => (runningMode.value === 'toml' ? 'TOML 模式' : '简易模式'))

const logHtml = computed(() => {
  if (!log.value) return '<span class="log-empty">暂无日志</span>'
  return ansiToHtml(log.value)
})

function scrollLogToBottom() {
  const el = logBoxRef.value
  if (!el) return
  el.scrollTop = el.scrollHeight
}

function showMsg(text, type = 'info') {
  message.value = text
  msgType.value = type
  setTimeout(() => { message.value = '' }, 3000)
}

async function api(url, options = {}) {
  const res = await fetch(url, options)
  return await res.json()
}

function requestTab(tab) {
  if (tab === activeTab.value) return
  if (running.value) {
    tabBlockVisible.value = true
    return
  }
  activeTab.value = tab
  try {
    localStorage.setItem(TAB_KEY, tab)
  } catch {}
}

function closeTabBlock() {
  tabBlockVisible.value = false
}

function createTomlEditor() {
  if (tomlEditor || !tomlEditorRef.value) return
  tomlEditor = new EditorView({
    state: EditorState.create({
      doc: tomlText.value,
      extensions: [
        minimalSetup,
        lineNumbers(),
        highlightActiveLineGutter(),
        highlightActiveLine(),
        bracketMatching(),
        StreamLanguage.define(toml),
        oneDark,
        EditorView.theme({
          '&': { height: '100%', fontSize: '13px' },
          '.cm-scroller': {
            fontFamily: '"Cascadia Code", "Fira Code", Consolas, monospace',
            lineHeight: '1.6',
            overflow: 'auto'
          },
          '.cm-content': { padding: '10px 0' },
          '.cm-gutters': { borderRight: '1px solid #2d333b' }
        }),
        EditorView.updateListener.of((update) => {
          if (update.docChanged) {
            tomlText.value = update.state.doc.toString()
          }
        })
      ]
    }),
    parent: tomlEditorRef.value
  })
}

function setTomlText(text) {
  tomlText.value = text || ''
  if (tomlEditor) {
    tomlEditor.dispatch({
      changes: { from: 0, to: tomlEditor.state.doc.length, insert: tomlText.value }
    })
  }
}

function normalizeConfig(data) {
  const base = defaultForm()
  if (!data || typeof data !== 'object') return base

  const auth = data.auth && typeof data.auth === 'object' ? data.auth : {}
  const proxies = Array.isArray(data.proxies)
    ? data.proxies.map(p => ({
        name: p.name || '',
        type: p.type || 'tcp',
        localIP: p.localIP || '127.0.0.1',
        localPort: Number(p.localPort) || 0,
        remotePort: Number(p.remotePort) || 0
      }))
    : []

  return {
    serverAddr: data.serverAddr || '',
    serverPort: Number(data.serverPort) || 15443,
    auth: { token: auth.token || '' },
    proxies
  }
}

function validateProxy(p, label) {
  if (!p.name.trim()) return `${label}缺少名称`
  if (!p.localIP.trim()) return `${label}缺少本地 IP`
  if (!p.localPort || p.localPort < 1) return `${label}本地端口无效`
  if (!p.remotePort || p.remotePort < 1) return `${label}远程端口无效`
  return ''
}

function validateForm() {
  if (!form.value.serverAddr.trim()) return '请填写服务器地址'
  if (!form.value.auth.token.trim()) return '请填写 Token'
  if (form.value.proxies.length === 0) return '请至少添加一个代理'
  for (let i = 0; i < form.value.proxies.length; i++) {
    const err = validateProxy(form.value.proxies[i], `代理 #${i + 1} `)
    if (err) return err
  }
  return ''
}

function buildPayload() {
  return {
    serverAddr: form.value.serverAddr.trim(),
    serverPort: form.value.serverPort,
    auth: { token: form.value.auth.token.trim() },
    proxies: form.value.proxies.map(p => ({
      name: p.name.trim(),
      type: p.type,
      localIP: p.localIP.trim(),
      localPort: p.localPort,
      remotePort: p.remotePort
    }))
  }
}

function mergeConfig(base, payload) {
  const merged = { ...base, ...payload }
  merged.auth = { ...(base.auth && typeof base.auth === 'object' ? base.auth : {}), ...payload.auth }
  const baseProxies = Array.isArray(base.proxies) ? base.proxies : []
  const maxLen = Math.max(baseProxies.length, payload.proxies.length)
  merged.proxies = Array.from({ length: maxLen }, (_, i) => ({
    ...(baseProxies[i] && typeof baseProxies[i] === 'object' ? baseProxies[i] : {}),
    ...(payload.proxies[i] || {})
  }))
  return ensureLoginFailExit(merged)
}

function syncEditorFromForm() {
  if (syncLock || jsonFocused) {
    pendingFormSync = true
    return
  }
  syncLock = true
  let base = {}
  try {
    if (jsonText.value.trim()) base = JSON.parse(jsonText.value)
  } catch {}
  jsonText.value = JSON.stringify(mergeConfig(base, buildPayload()), null, 2)
  jsonError.value = ''
  syncLock = false
  pendingFormSync = false
}

function syncFormFromEditor() {
  if (syncLock) return false
  try {
    const data = ensureLoginFailExit(JSON.parse(jsonText.value))
    syncLock = true
    form.value = normalizeConfig(data)
    jsonText.value = JSON.stringify(data, null, 2)
    jsonError.value = ''
    syncLock = false
    return true
  } catch (e) {
    jsonError.value = 'JSON 格式错误: ' + e.message
    return false
  }
}

function onJsonFocus() {
  jsonFocused = true
}

function onJsonBlur() {
  jsonFocused = false
  if (jsonInputTimer) {
    clearTimeout(jsonInputTimer)
    jsonInputTimer = null
  }
  syncFormFromEditor()
  if (pendingFormSync) {
    syncEditorFromForm()
  }
}

function onJsonInput() {
  if (jsonInputTimer) clearTimeout(jsonInputTimer)
  jsonInputTimer = setTimeout(() => {
    jsonInputTimer = null
    try {
      JSON.parse(jsonText.value)
      jsonError.value = ''
    } catch (e) {
      jsonError.value = 'JSON 格式错误: ' + e.message
    }
  }, 300)
}

function getConfigForSave() {
  try {
    const data = ensureLoginFailExit(mergeConfig(JSON.parse(jsonText.value), buildPayload()))
    syncLock = true
    form.value = normalizeConfig(data)
    syncLock = false
    jsonError.value = ''
    const err = validateForm()
    if (err) return { err }
    return { data }
  } catch (e) {
    return { err: 'JSON 格式错误: ' + e.message }
  }
}

watch(form, syncEditorFromForm, { deep: true })

function openProxyModal(index) {
  editingProxyIndex.value = index
  modalError.value = ''
  if (index === -1) {
    proxyDraft.value = defaultProxy()
  } else {
    proxyDraft.value = { ...form.value.proxies[index] }
  }
  proxyModalVisible.value = true
}

function closeProxyModal() {
  proxyModalVisible.value = false
  modalError.value = ''
}

function confirmProxyModal() {
  const err = validateProxy(proxyDraft.value, '')
  if (err) {
    modalError.value = err
    return
  }
  const item = {
    name: proxyDraft.value.name.trim(),
    type: proxyDraft.value.type,
    localIP: proxyDraft.value.localIP.trim(),
    localPort: proxyDraft.value.localPort,
    remotePort: proxyDraft.value.remotePort
  }
  if (editingProxyIndex.value === -1) {
    form.value.proxies.push(item)
  } else {
    form.value.proxies[editingProxyIndex.value] = item
  }
  closeProxyModal()
}

function removeProxy(index) {
  form.value.proxies.splice(index, 1)
}

function remoteProxyUrl(proxy) {
  const addr = String(form.value.serverAddr || '').trim().replace(/^https?:\/\//i, '').replace(/\/+$/, '')
  const port = Number(proxy.remotePort) || 0
  if (!addr || port < 1) return ''
  return `http://${addr}:${port}`
}

function openRemoteProxy(proxy) {
  if (!String(form.value.serverAddr || '').trim()) {
    showMsg('请先填写服务器地址', 'error')
    return
  }
  const url = remoteProxyUrl(proxy)
  if (!url) {
    showMsg('该代理缺少远程端口', 'error')
    return
  }
  window.open(url, '_blank', 'noopener,noreferrer')
}

async function checkStatus() {
  try {
    const res = await api('/frpc/status')
    if (res.code === 200 && res.data) {
      running.value = res.data.running
      pid.value = res.data.pid || null
      runningMode.value = res.data.configType === 'toml' ? 'toml' : 'json'
      if (running.value) {
        activeTab.value = runningMode.value === 'toml' ? 'toml' : 'simple'
        startPolling()
      }
    }
  } catch {}
}

async function loadSimpleConfig() {
  loading.value = true
  message.value = ''
  try {
    const res = await api('/frpc/config/json')
    if (res.code === 200) {
      syncLock = true
      const raw = res.data && typeof res.data === 'object' ? res.data : {}
      const data = ensureLoginFailExit(raw)
      form.value = normalizeConfig(data)
      jsonText.value = JSON.stringify(data, null, 2)
      jsonError.value = ''
      syncLock = false
    } else {
      showMsg(res.msg || '加载失败', 'error')
    }
  } catch (e) {
    showMsg('加载失败: ' + e.message, 'error')
  }
  loading.value = false
}

async function loadTomlConfig() {
  loading.value = true
  message.value = ''
  try {
    const res = await api('/frpc/config/toml')
    if (res.code === 200) {
      setTomlText(typeof res.data === 'string' ? res.data : '')
    } else {
      showMsg(res.msg || '加载失败', 'error')
    }
  } catch (e) {
    showMsg('加载失败: ' + e.message, 'error')
  }
  loading.value = false
}

async function saveSimpleConfig() {
  if (running.value) {
    showMsg('运行中请使用「保存并重启」', 'error')
    return
  }
  const { data, err } = getConfigForSave()
  if (err) {
    showMsg(err, 'error')
    return
  }
  loading.value = true
  message.value = ''
  try {
    const res = await api('/frpc/config/json', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    showMsg(res.code === 200 ? '保存成功' : res.msg, res.code === 200 ? 'info' : 'error')
  } catch (e) {
    showMsg('保存失败: ' + e.message, 'error')
  }
  loading.value = false
}

async function saveSimpleAndRestart() {
  const { data, err } = getConfigForSave()
  if (err) {
    showMsg(err, 'error')
    return
  }
  loading.value = true
  message.value = ''
  try {
    const res = await api('/frpc/config/json?restart=1', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    if (res.code === 200) {
      running.value = true
      runningMode.value = 'json'
      showMsg(res.msg || '已保存并重启', 'info')
      await checkStatus()
      startPolling()
    } else {
      showMsg(res.msg || '保存并重启失败', 'error')
      await checkStatus()
    }
  } catch (e) {
    showMsg('保存并重启失败: ' + e.message, 'error')
  }
  loading.value = false
}

async function saveTomlConfig() {
  if (running.value) {
    showMsg('运行中请使用「保存并重启」', 'error')
    return
  }
  if (!tomlText.value.trim()) {
    showMsg('TOML 配置不能为空', 'error')
    return
  }
  loading.value = true
  message.value = ''
  try {
    const res = await api('/frpc/config/toml', {
      method: 'POST',
      headers: { 'Content-Type': 'text/plain; charset=utf-8' },
      body: tomlText.value
    })
    showMsg(res.code === 200 ? '保存成功' : res.msg, res.code === 200 ? 'info' : 'error')
  } catch (e) {
    showMsg('保存失败: ' + e.message, 'error')
  }
  loading.value = false
}

async function saveTomlAndRestart() {
  if (!tomlText.value.trim()) {
    showMsg('TOML 配置不能为空', 'error')
    return
  }
  loading.value = true
  message.value = ''
  try {
    const res = await api('/frpc/config/toml?restart=1', {
      method: 'POST',
      headers: { 'Content-Type': 'text/plain; charset=utf-8' },
      body: tomlText.value
    })
    if (res.code === 200) {
      running.value = true
      runningMode.value = 'toml'
      showMsg(res.msg || '已保存并重启', 'info')
      await checkStatus()
      startPolling()
    } else {
      showMsg(res.msg || '保存并重启失败', 'error')
      await checkStatus()
    }
  } catch (e) {
    showMsg('保存并重启失败: ' + e.message, 'error')
  }
  loading.value = false
}

async function runFrpc() {
  const configType = activeTab.value === 'toml' ? 'toml' : 'json'
  let body = ''
  if (configType === 'toml') {
    if (!tomlText.value.trim()) {
      showMsg('TOML 配置不能为空', 'error')
      return
    }
    body = tomlText.value
  } else {
    const { data, err } = getConfigForSave()
    if (err) {
      showMsg(err, 'error')
      return
    }
    body = JSON.stringify(data)
  }

  loading.value = true
  message.value = ''
  try {
    const saveRes = await api(`/frpc/config/${configType}`, {
      method: 'POST',
      headers: { 'Content-Type': configType === 'toml' ? 'text/plain; charset=utf-8' : 'application/json' },
      body
    })
    if (saveRes.code !== 200) {
      showMsg(saveRes.msg, 'error')
      loading.value = false
      return
    }
    const res = await api('/frpc/run', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ type: configType })
    })
    if (res.code === 200) {
      running.value = true
      runningMode.value = configType
      showMsg('启动成功', 'info')
      await checkStatus()
      startPolling()
    } else {
      showMsg(res.msg, 'error')
    }
  } catch (e) {
    showMsg('启动失败: ' + e.message, 'error')
  }
  loading.value = false
}

async function stopFrpc() {
  loading.value = true
  message.value = ''
  try {
    const res = await api('/frpc/stop', { method: 'POST' })
    running.value = false
    pid.value = null
    stopPolling()
    showMsg(res.code === 200 ? '已停止' : res.msg, res.code === 200 ? 'info' : 'error')
  } catch (e) {
    showMsg('停止失败: ' + e.message, 'error')
  }
  loading.value = false
}

function openStopConfirm() {
  stopConfirmVisible.value = true
}

function closeStopConfirm() {
  stopConfirmVisible.value = false
}

async function confirmStopFrpc() {
  closeStopConfirm()
  await stopFrpc()
}

async function loadLog(silent = false) {
  if (!silent) logLoading.value = true
  try {
    const res = await api('/frpc/log?tail=262144')
    log.value = res.code === 200 && res.data ? res.data : res.msg || ''
  } catch (e) {
    log.value = '加载失败: ' + e.message
  }
  if (!silent) logLoading.value = false
  await nextTick()
  scrollLogToBottom()
}

async function openLogModal() {
  logModalVisible.value = true
  await loadLog()
  if (running.value) startPolling()
}

function closeLogModal() {
  logModalVisible.value = false
  if (!running.value) stopPolling()
}

function startPolling() {
  stopPolling()
  pollTimer = setInterval(async () => {
    try {
      const res = await api('/frpc/status')
      if (res.code === 200 && res.data) {
        running.value = res.data.running
        pid.value = res.data.pid || null
        runningMode.value = res.data.configType === 'toml' ? 'toml' : 'json'
        if (running.value) {
          activeTab.value = runningMode.value === 'toml' ? 'toml' : 'simple'
        }
        if (!running.value) {
          if (!logModalVisible.value) stopPolling()
        }
      }
    } catch {}
    if (logModalVisible.value) await loadLog(true)
  }, 2000)
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

async function initApp() {
  await checkStatus()
  try {
    const savedTab = localStorage.getItem(TAB_KEY)
    if (!running.value && (savedTab === 'simple' || savedTab === 'toml')) {
      activeTab.value = savedTab
    }
  } catch {}
  await Promise.all([loadSimpleConfig(), loadTomlConfig()])
  await nextTick()
  createTomlEditor()
}

function acceptPrivacy() {
  try {
    localStorage.setItem(PRIVACY_KEY, '1')
  } catch {}
  privacyModalVisible.value = false
  privacyDeclined.value = false
  initApp()
}

function declinePrivacy() {
  privacyDeclined.value = true
}

onMounted(async () => {
  try {
    if (localStorage.getItem(PRIVACY_KEY) === '1') {
      await initApp()
      return
    }
  } catch {}
  privacyModalVisible.value = true
})
</script>
