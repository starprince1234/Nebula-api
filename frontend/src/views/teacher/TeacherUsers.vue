<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { teacherAPI } from '../../api/teacher'
import type { User } from '../../api/types'
import { APIError, apiErrorMessage } from '../../api/client'
import { useAuthStore } from '../../store/auth'
import StatusBadge from '../../components/StatusBadge.vue'
import AppDialog from '../../components/AppDialog.vue'
import LoadingRegion from '../../components/LoadingRegion.vue'
import LoadingButton from '../../components/LoadingButton.vue'
import { useLoadState } from '../../composables/useLoadState'
import { usePendingActions } from '../../composables/usePendingActions'
import { useToast } from '../../composables/useToast'
import { fullTime, roleLabel } from '../../utils/format'

const auth = useAuthStore()
const toast = useToast()
const loadState = useLoadState()
const actions = usePendingActions()

const rows = ref<User[]>([])
const error = ref('')
const filters = reactive({ role: '', status: '', q: '' })
const confirmTarget = ref<{ user: User; nextStatus: 'active' | 'disabled' } | null>(null)
const dialogError = ref('')
const inviteOpen = ref(false)
const inviteEmail = ref('')
const inviteError = ref('')

async function load() {
  await loadState.run(async () => {
    try {
      rows.value = await teacherAPI.users({
        role: filters.role || undefined,
        status: filters.status || undefined,
        q: filters.q.trim() || undefined,
      })
      error.value = ''
    } catch (caught) {
      error.value = caught instanceof APIError ? caught.message : '加载用户列表失败'
    }
  })
}

function resetFilters() {
  filters.role = ''
  filters.status = ''
  filters.q = ''
  void load()
}

function openConfirm(user: User, nextStatus: 'active' | 'disabled') {
  dialogError.value = ''
  confirmTarget.value = { user, nextStatus }
}

async function applyStatus() {
  const target = confirmTarget.value
  if (!target) return
  await actions.run(`user-status:${target.user.id}`, async () => {
    try {
      const updated = await teacherAPI.updateUserStatus(target.user.id, target.nextStatus)
      rows.value = rows.value.map(item => (item.id === updated.id ? updated : item))
      confirmTarget.value = null
      dialogError.value = ''
      toast.success(target.nextStatus === 'disabled' ? '账号已停用并吊销会话' : '账号已重新启用')
    } catch (caught) {
      dialogError.value = apiErrorMessage(caught, '更新账号状态失败')
    }
  })
}

async function resendInvite(user: User) {
  await actions.run(`resend-invite:${user.id}`, async () => {
    try {
      await teacherAPI.invite(user.email)
      error.value = ''
      toast.success('老师邀请已重新发送')
    } catch (caught) {
      error.value = apiErrorMessage(caught, '重发邀请失败')
    }
  })
}

async function sendInvite() {
  if (!inviteEmail.value.trim()) {
    inviteError.value = '请填写老师邮箱'
    return
  }
  await actions.run('invite-teacher', async () => {
    try {
      await teacherAPI.invite(inviteEmail.value.trim())
      toast.success('老师邀请已发送')
      inviteOpen.value = false
      inviteEmail.value = ''
      inviteError.value = ''
      await load()
    } catch (caught) {
      inviteError.value = apiErrorMessage(caught, '发送邀请失败')
    }
  })
}

onMounted(load)
</script>

<template>
  <section class="page">
    <div class="page-heading">
      <div>
        <p class="eyebrow">TEACHER</p>
        <h1>用户管理</h1>
        <p class="muted">管理学生、导师与老师账号状态，并可发送老师邀请。</p>
      </div>
      <div class="actions">
        <button class="button secondary" @click="load">刷新</button>
        <button class="button primary" @click="inviteError = ''; inviteOpen = true">邀请老师</button>
      </div>
    </div>

    <p v-if="error" class="error banner">{{ error }}</p>

    <section class="panel">
      <div class="grid three">
        <label>
          角色
          <select v-model="filters.role" @change="load">
            <option value="">全部角色</option>
            <option value="student">学生</option>
            <option value="mentor">导师</option>
            <option value="teacher">老师</option>
          </select>
        </label>
        <label>
          状态
          <select v-model="filters.status" @change="load">
            <option value="">全部状态</option>
            <option value="active">已启用</option>
            <option value="disabled">已停用</option>
            <option value="pending_invite">待激活</option>
          </select>
        </label>
        <label>
          搜索姓名或邮箱
          <div class="row">
            <input v-model="filters.q" placeholder="姓名或邮箱" @keyup.enter="load" />
            <button class="button secondary" @click="load">查询</button>
            <button class="button ghost" @click="resetFilters">重置</button>
          </div>
        </label>
      </div>
    </section>

    <LoadingRegion :initial-loading="loadState.initialLoading.value" :refreshing="loadState.refreshing.value" variant="list" label="正在加载用户">
      <section class="panel">
        <div v-if="!rows.length" class="empty">暂无符合条件的用户</div>
        <div v-else class="table">
          <article v-for="user in rows" :key="user.id" class="list-row">
            <div>
              <strong>{{ user.name }}</strong>
              <p class="muted">{{ user.email }} · {{ roleLabel(user.role) }} · 注册于 {{ fullTime(user.created_at) }}</p>
            </div>
            <div class="actions">
              <StatusBadge :status="user.status" />
              <button
                v-if="user.status === 'active'"
                class="button danger"
                :disabled="user.id === auth.user?.id"
                :title="user.id === auth.user?.id ? '不能停用当前登录账号' : ''"
                @click="openConfirm(user, 'disabled')"
              >停用</button>
              <button
                v-else-if="user.status === 'disabled'"
                class="button secondary"
                @click="openConfirm(user, 'active')"
              >启用</button>
              <LoadingButton
                v-else
                class="button secondary"
                :pending="actions.pending(`resend-invite:${user.id}`)"
                pending-label="发送中…"
                @click="resendInvite(user)"
              >重发邀请</LoadingButton>
            </div>
          </article>
        </div>
      </section>
    </LoadingRegion>

    <AppDialog
      :open="Boolean(confirmTarget)"
      :title="confirmTarget?.nextStatus === 'disabled' ? '确认停用账号' : '确认启用账号'"
      @update:open="confirmTarget = $event ? confirmTarget : null"
    >
      <p v-if="dialogError" class="error banner">{{ dialogError }}</p>
      <p v-if="confirmTarget?.nextStatus === 'disabled'">
        确定要停用 <strong>{{ confirmTarget.user.name }}</strong>（{{ confirmTarget.user.email }}）吗？停用后将立即吊销其登录会话并阻断名下 API Key 的网关调用。
      </p>
      <p v-else-if="confirmTarget">
        确定要重新启用 <strong>{{ confirmTarget.user.name }}</strong>（{{ confirmTarget.user.email }}）吗？
      </p>
      <div class="actions">
        <button class="button ghost" @click="confirmTarget = null">取消</button>
        <LoadingButton
          :class="['button', confirmTarget?.nextStatus === 'disabled' ? 'danger' : 'primary']"
          :pending="Boolean(confirmTarget && actions.pending(`user-status:${confirmTarget.user.id}`))"
          pending-label="处理中…"
          @click="applyStatus"
        >确认</LoadingButton>
      </div>
    </AppDialog>

    <AppDialog :open="inviteOpen" title="邀请老师" @update:open="inviteOpen = $event">
      <p v-if="inviteError" class="error banner">{{ inviteError }}</p>
      <form @submit.prevent="sendInvite">
        <label>
          老师邮箱
          <input v-model="inviteEmail" type="email" placeholder="teacher@example.com" required />
        </label>
        <div class="actions">
          <LoadingButton
            class="button primary"
            type="submit"
            :pending="actions.pending('invite-teacher')"
            pending-label="发送中…"
          >发送邀请</LoadingButton>
        </div>
      </form>
    </AppDialog>
  </section>
</template>
