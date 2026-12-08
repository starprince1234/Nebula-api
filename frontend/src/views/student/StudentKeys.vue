<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { studentAPI } from '../../api/student'
import type { ApiKey, Model, Organization, Project, QuotaRequest, RequestedModel } from '../../api/types'
import { APIError } from '../../api/client'
import StatusProgress from '../../components/StatusProgress.vue'
import StatusBadge from '../../components/StatusBadge.vue'
import AppDialog from '../../components/AppDialog.vue'
import LoadingRegion from '../../components/LoadingRegion.vue'
import { useLoadState } from '../../composables/useLoadState'
import { useToast } from '../../composables/useToast'
import { changedApiKeyID } from '../../utils/keyStatusEvents'

const orgs = ref<Organization[]>([]), projects = ref<Project[]>([]), models = ref<Model[]>([]), keys = ref<ApiKey[]>([]), quotaRequests = ref<QuotaRequest[]>([])
const detail = ref<ApiKey | null>(null), secret = ref(''), copied = ref(false), claimConfirm = ref<ApiKey | null>(null), claimingKeyID = ref<string | null>(null), claimedKeyName = ref('')
const modelDialog = ref(false), marketOpen = ref(false), error = ref(''), modelError = ref(''), claimError = ref('')
const quotaTarget = ref<ApiKey | null>(null), quotaError = ref(''), quotaForm = reactive({ requested_monthly_credits: '', reason: '' })
const modelQuery = ref(''), marketPage = ref(1), nameTouched = ref(false), creditsTouched = ref(false)
const toast = useToast(), loadState = useLoadState()
const form = reactive({ organization_id: '', project_id: '', models: [] as RequestedModel[], name: '', requested_monthly_credits: '2000.000' })
const custom = reactive({ model_id: '', display_name: '' })
const selectedKeys = computed(() => new Set(form.models.map(model => model.model_id.toLowerCase())))
const commonModels = computed(() => models.value.filter(model => model.is_common))
const filteredModels = computed(() => models.value.filter(model => !modelQuery.value || `${model.display_name} ${model.model_id} ${model.capabilities.join(' ')}`.toLowerCase().includes(modelQuery.value.toLowerCase())))
const pageSize = 10, totalPages = computed(() => Math.max(1, Math.ceil(filteredModels.value.length / pageSize))), pageModels = computed(() => filteredModels.value.slice((marketPage.value - 1) * pageSize, marketPage.value * pageSize))
const noSelectableProjects = computed(() => Boolean(form.organization_id && projects.value.length > 0 && projects.value.every(project => project.status !== 'active' || !project.has_mentor)))
const canSubmit = computed(() => Boolean(form.organization_id && form.project_id && form.name.trim() && form.requested_monthly_credits && form.models.length > 0 && form.models.length <= 100))
watch(() => custom.model_id, value => { if (!nameTouched.value) custom.display_name = value })
watch(modelQuery, () => marketPage.value = 1)
watch(() => form.project_id, projectId => {
  if (!projectId || creditsTouched.value) return
  const chosen = projects.value.find(project => project.id === projectId)
  if (!chosen) return
  const projectQuota = Number(chosen.monthly_credit_quota)
  if (Number.isFinite(projectQuota) && projectQuota < 2000) form.requested_monthly_credits = chosen.monthly_credit_quota
  else form.requested_monthly_credits = '2000.000'
})

let loadFlight: Promise<void> | null = null
async function load() {
  if (loadFlight) return loadFlight
  loadFlight = loadState.run(async () => {
    try {
      const [orgList, modelList, keyList, quotaList] = await Promise.all([
        studentAPI.organizations(),
        studentAPI.models(),
        studentAPI.keys(),
        studentAPI.quotaRequests(),
      ])
      orgs.value = orgList
      models.value = modelList
      keys.value = keyList
      quotaRequests.value = quotaList
      error.value = ''
    } catch (caught) {
      error.value = msg(caught)
    }
  }).finally(() => { loadFlight = null })
  return loadFlight
}
async function chooseOrg() {
  if (form.models.length && !confirm('切换组织将清空项目和已选模型，是否继续？')) return
  form.project_id = ''
  form.models = []
  creditsTouched.value = false
  form.requested_monthly_credits = '2000.000'
  try {
    projects.value = form.organization_id ? await studentAPI.projects(form.organization_id) : []
    error.value = ''
  } catch (caught) {
    error.value = msg(caught)
  }
}
function selected(modelID: string) { return selectedKeys.value.has(modelID.toLowerCase()) }
function toggleModel(model: Model) { const index = form.models.findIndex(value => value.model_id.toLowerCase() === model.model_id.toLowerCase()); if (index >= 0) form.models.splice(index, 1); else if (form.models.length < 100) form.models.push({ model_id: model.model_id }) }
function resetCustom() { Object.assign(custom, { model_id: '', display_name: '' }); nameTouched.value = false; modelError.value = '' }
function acceptModel() { const modelID = custom.model_id.trim(); if (!modelID) { modelError.value = '模型 ID 必填'; return } const existing = models.value.find(model => model.model_id.toLowerCase() === modelID.toLowerCase()); if (existing) { toggleModel(existing) } else if (!selected(modelID) && form.models.length < 100) { form.models.push({ model_id: modelID, ...(custom.display_name.trim() ? { display_name: custom.display_name.trim() } : {}) }) } modelDialog.value = false; resetCustom() }
async function submit() { if (!canSubmit.value) return; error.value = ''; try { await studentAPI.submit({ ...form }); Object.assign(form, { organization_id: '', project_id: '', models: [], name: '', requested_monthly_credits: '2000.000' }); creditsTouched.value = false; projects.value = []; keys.value = await studentAPI.keys(); toast.success('密钥申请已提交') } catch (caught) { error.value = msg(caught) } }
async function show(id: string) { try { detail.value = await studentAPI.key(id) } catch (caught) { error.value = msg(caught) } }
async function claim() {
  const target = claimConfirm.value
  if (!target || claimingKeyID.value) return
  claimError.value = ''
  claimingKeyID.value = target.id
  try {
    const result = await studentAPI.claim(target.id)
    secret.value = result.api_key
    copied.value = false
    claimedKeyName.value = target.name
    claimConfirm.value = null
    detail.value = null
    try { keys.value = await studentAPI.keys() } catch (caught) { error.value = msg(caught) }
  } catch (caught) {
    claimError.value = msg(caught)
  } finally {
    claimingKeyID.value = null
  }
}
async function copy() { try { await navigator.clipboard.writeText(secret.value); copied.value = true; toast.success('已复制密钥') } catch { toast.error('复制失败，请手动复制') } }
function closeSecret() { if (secret.value && !copied.value && !confirm('密钥尚未复制，关闭后无法再次查看。确定关闭？')) return; secret.value = ''; copied.value = false; claimedKeyName.value = '' }
function openQuotaDialog(key: ApiKey) {
  quotaError.value = ''
  quotaForm.requested_monthly_credits = key.monthly_credits ?? key.requested_monthly_credits ?? ''
  quotaForm.reason = ''
  quotaTarget.value = key
}
async function submitQuotaRequest() {
  if (!quotaTarget.value) return
  if (!quotaForm.requested_monthly_credits.trim() || !quotaForm.reason.trim()) {
    quotaError.value = '请填写申请月额度和增额原因'
    return
  }
  try {
    await studentAPI.requestQuota(quotaTarget.value.id, {
      requested_monthly_credits: quotaForm.requested_monthly_credits.trim(),
      reason: quotaForm.reason.trim(),
    })
    quotaTarget.value = null
    quotaError.value = ''
    quotaRequests.value = await studentAPI.quotaRequests()
    window.dispatchEvent(new CustomEvent('nebula:refresh'))
    toast.success('增额申请已提交')
  } catch (caught) {
    quotaError.value = msg(caught)
  }
}
async function refresh(event: Event) {
  const payload = (event as CustomEvent).detail
  if (payload?.event === 'api_key.status_changed') {
    const changedID = changedApiKeyID(keys.value, payload.data)
    const nextStatus = typeof payload.data?.status === 'string' ? payload.data.status : ''
    try {
      [keys.value, quotaRequests.value] = await Promise.all([studentAPI.keys(), studentAPI.quotaRequests()])
    } catch (caught) { error.value = msg(caught) }
    if (changedID && nextStatus !== 'active' && !secret.value && !claimingKeyID.value) {
      await show(changedID)
    }
    return
  }
  if (payload?.event === 'models.common_changed') {
    try { models.value = await studentAPI.models() } catch (caught) { error.value = msg(caught) }
    return
  }
  await load()
}
function msg(caught: unknown) { return caught instanceof APIError ? caught.message : '请求失败，请稍后重试' }
onMounted(() => { void load(); window.addEventListener('nebula:refresh', refresh) })
onBeforeUnmount(() => window.removeEventListener('nebula:refresh', refresh))
</script>
<template>
  <section class="page">
    <div class="page-heading"><div><p class="eyebrow">STUDENT</p><h1>申请密钥</h1><p class="muted">提交模型白名单与月度 credit 额度申请。</p></div><button class="button secondary" @click="load">刷新</button></div>
    <p v-if="error" class="error banner">{{ error }}</p>
    <LoadingRegion :initial-loading="loadState.initialLoading.value" :refreshing="loadState.refreshing.value" variant="split" label="正在加载申请">
      <div class="grid two">
        <section class="panel">
          <h2>新申请</h2>
          <form @submit.prevent="submit">
            <label>1. 组织<select v-model="form.organization_id" @change="chooseOrg"><option value="">请选择</option><option v-for="org in orgs" :key="org.id" :value="org.id">{{ org.name }}</option></select></label>
            <label>2. 项目
              <select v-model="form.project_id" :disabled="!form.organization_id">
                <option value="">请选择</option>
                <option v-for="project in projects" :key="project.id" :value="project.id" :disabled="project.status !== 'active' || !project.has_mentor">{{ project.name }} · 项目额度 {{ project.monthly_credit_quota }}{{ project.status !== 'active' ? '（已停用）' : !project.has_mentor ? '（暂无导师，暂不可选）' : '' }}</option>
              </select>
              <small v-if="noSelectableProjects" class="muted">该组织下暂无已分配导师的活跃项目，请联系导师申请负责该项目后再试。</small>
            </label>
            <fieldset :disabled="!form.project_id">
              <legend>3. 模型白名单（{{ form.models.length }}/100）</legend>
              <input v-model="modelQuery" placeholder="搜索模型" @click="marketOpen = true">
              <div class="model-quick-list"><div v-for="model in commonModels" :key="model.model_id" class="list-row"><div><strong>{{ model.display_name }}</strong><p class="muted">{{ model.model_id }} · {{ model.credit_multiplier ?? '未配置' }}x</p></div><button type="button" class="button ghost" @click="toggleModel(model)">{{ selected(model.model_id) ? '取消' : '选择' }}</button></div></div>
              <div class="chip-list"><span v-for="model in form.models" :key="model.model_id" class="chip">{{ model.display_name || model.model_id }}</span></div>
              <button type="button" class="button secondary" @click="modelDialog = true; resetCustom()">申请新模型</button>
            </fieldset>
            <label>4. Key 名称<input v-model="form.name" maxlength="128" required></label>
            <label>5. 申请月额度（credits）<input v-model="form.requested_monthly_credits" inputmode="decimal" required @input="creditsTouched = true"><small class="muted">导师初审和老师终审时可调整；按北京时间自然月刷新。</small></label>
            <button class="button primary wide" :disabled="!canSubmit">提交申请</button>
          </form>
        </section>
        <section class="panel">
          <h2>我的申请</h2>
          <article v-for="key in keys" :key="key.id" class="key-card">
            <div class="row"><div><strong>{{ key.name }}</strong><p class="muted">{{ key.project.name }} · 申请 {{ key.requested_monthly_credits }} credits</p></div><StatusBadge :status="key.status" /></div>
            <StatusProgress :current="key.progress.current" :completed="key.progress.completed_steps" />
            <div class="actions"><button class="button ghost" @click="show(key.id)">审核状态</button><button v-if="key.status === 'active'" class="button secondary" @click="openQuotaDialog(key)">申请增额</button><button v-if="key.status === 'approved'" class="button primary" @click="claimError = ''; claimConfirm = key">一次性领取</button></div>
          </article>
          <h2>增额申请记录</h2>
          <div v-if="!quotaRequests.length" class="empty">暂无增额申请</div>
          <article v-for="req in quotaRequests" :key="req.id" class="key-card">
            <div class="row">
              <div>
                <strong>{{ req.api_key_name }}</strong>
                <p class="muted">{{ req.project_name }} · 当前 {{ req.current_monthly_credits ?? '—' }} → 申请 {{ req.requested_monthly_credits }} credits</p>
              </div>
              <StatusBadge :status="req.status" />
            </div>
            <p class="muted">原因：{{ req.reason }}</p>
            <p v-if="req.mentor_monthly_credits || req.final_monthly_credits" class="muted">导师审核 {{ req.mentor_monthly_credits ?? '—' }} · 最终额度 {{ req.final_monthly_credits ?? '—' }} credits</p>
            <p v-if="req.mentor_comment || req.teacher_comment" class="muted">{{ req.teacher_comment || req.mentor_comment }}</p>
          </article>
        </section>
      </div>
    </LoadingRegion>
    <AppDialog :open="marketOpen" title="选择模型广场模型" wide @update:open="marketOpen = $event">
      <input v-model="modelQuery" autofocus placeholder="名称、模型 ID 或能力">
      <div v-for="model in pageModels" :key="model.model_id" class="list-row"><div><strong>{{ model.display_name }}</strong><p class="muted">{{ model.model_id }} · {{ model.credit_multiplier ?? '未配置' }}x</p></div><button type="button" class="button ghost" @click="toggleModel(model)">{{ selected(model.model_id) ? '取消' : '选择' }}</button></div>
      <div class="pagination"><button class="button ghost" :disabled="marketPage <= 1" @click="marketPage--">←</button><span>{{ marketPage }} / {{ totalPages }}</span><button class="button ghost" :disabled="marketPage >= totalPages" @click="marketPage++">→</button></div>
    </AppDialog>
    <AppDialog :open="modelDialog" title="申请新模型" @update:open="modelDialog = $event">
      <p v-if="modelError" class="error banner">{{ modelError }}</p>
      <form @submit.prevent="acceptModel"><div class="grid two"><label>模型 ID<input v-model="custom.model_id" required></label><label>模型名称（选填）<input v-model="custom.display_name" @input="nameTouched = true"></label></div><div class="actions"><button class="button primary">加入白名单</button></div></form>
    </AppDialog>
    <AppDialog :open="Boolean(claimConfirm)" title="确认一次性领取" @update:open="claimConfirm = $event ? claimConfirm : null">
      <p v-if="claimError" class="error banner">{{ claimError }}</p>
      <p>完整 API Key 仅显示一次。</p>
      <button type="button" class="button primary" :disabled="Boolean(claimingKeyID)" @click="claim">{{ claimingKeyID ? '领取中…' : '确认领取' }}</button>
    </AppDialog>
    <AppDialog :open="Boolean(quotaTarget)" :title="`申请月度增额 · ${quotaTarget?.name || ''}`" @update:open="quotaTarget = $event ? quotaTarget : null">
      <p v-if="quotaError" class="error banner">{{ quotaError }}</p>
      <p v-if="quotaTarget" class="muted">当前月额度：{{ quotaTarget.monthly_credits ?? '—' }} credits · 项目总额度：{{ quotaTarget.project.monthly_credit_quota }} credits</p>
      <form @submit.prevent="submitQuotaRequest">
        <label>期望新月额度（credits）<input v-model="quotaForm.requested_monthly_credits" inputmode="decimal" required /></label>
        <label>增额原因<textarea v-model="quotaForm.reason" rows="3" maxlength="1000" required placeholder="说明预计模型调用需求与增额原因" /></label>
        <div class="actions"><button class="button primary">提交增额申请</button></div>
      </form>
    </AppDialog>
    <AppDialog :open="Boolean(detail)" title="申请详情" @update:open="detail = $event ? detail : null">
      <template v-if="detail"><StatusProgress :current="detail.progress.current" :completed="detail.progress.completed_steps" /><p>学生申请 {{ detail.requested_monthly_credits }} · 导师审核 {{ detail.mentor_monthly_credits ?? '—' }} · 最终额度 {{ detail.monthly_credits ?? '—' }} credits</p><p>{{ detail.models.map(model => `${model.model_id} (${model.credit_multiplier ?? '未配置'}x)`).join('、') }}</p></template>
    </AppDialog>
    <AppDialog :open="Boolean(secret)" title="立即保存 API Key" @update:open="$event ? null : closeSecret()">
      <p v-if="claimedKeyName" class="muted">{{ claimedKeyName }} · 完整密钥仅本次显示，关闭前请务必复制保存。</p>
      <p class="secret">{{ secret }}</p>
      <div class="actions"><button type="button" class="button secondary" @click="copy">{{ copied ? '已复制' : '复制密钥' }}</button><button type="button" class="button primary" @click="closeSecret">我已保存，关闭</button></div>
    </AppDialog>
  </section>
</template>
