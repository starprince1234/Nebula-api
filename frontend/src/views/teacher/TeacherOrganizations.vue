<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { teacherAPI } from '../../api/teacher'
import type { MentorCandidate, Organization, OrgMember } from '../../api/types'
import { APIError, apiErrorMessage } from '../../api/client'
import StatusBadge from '../../components/StatusBadge.vue'
import AppDialog from '../../components/AppDialog.vue'
import LoadingRegion from '../../components/LoadingRegion.vue'
import LoadingButton from '../../components/LoadingButton.vue'
import { useLoadState } from '../../composables/useLoadState'
import { usePendingActions } from '../../composables/usePendingActions'
import { useToast } from '../../composables/useToast'
import { roleLabel } from '../../utils/format'

const rows = ref<Organization[]>([]), drawer = ref(false), editing = ref<Organization | null>(null)
const assignOrg = ref<Organization | null>(null), candidates = ref<MentorCandidate[]>([]), query = ref(''), cursor = ref<string | null>(null)
const membersOrg = ref<Organization | null>(null), members = ref<OrgMember[]>([]), memberStatusFilter = ref(''), memberError = ref('')
const inviteOpen = ref(false), inviteEmail = ref(''), inviteError = ref(''), error = ref('')
const toast = useToast(), loadState = useLoadState(), candidateLoadState = useLoadState(), memberLoadState = useLoadState()
const actions = usePendingActions()
const form = reactive({ name: '', description: '', status: 'active' as 'active' | 'inactive' })

async function load() {
  await loadState.run(async () => {
    try { rows.value = await teacherAPI.organizations() } catch (e) { error.value = msg(e) }
  })
}
function open(row?: Organization) {
  editing.value = row ?? null
  Object.assign(form, { name: row?.name ?? '', description: row?.description ?? '', status: row?.status ?? 'active' })
  drawer.value = true
}
async function save() {
  try {
    if (editing.value) await teacherAPI.updateOrganization(editing.value.id, form)
    else await teacherAPI.createOrganization(form)
    toast.success(editing.value ? '组织已更新' : '组织已创建')
    await load()
    if (!editing.value) drawer.value = false
  } catch (e) { error.value = msg(e) }
}
async function toggle(row: Organization) {
  if (row.status === 'active' && !confirm('停用组织将阻止新的学生申请，是否继续？')) return
  try { await teacherAPI.updateOrganization(row.id, { status: row.status === 'active' ? 'inactive' : 'active' }); await load() } catch (e) { error.value = msg(e) }
}
async function search(reset = true) {
  const organization = assignOrg.value
  if (!organization) return
  await candidateLoadState.run(async () => {
    try {
      const page = await teacherAPI.mentorCandidates(organization.id, query.value, reset ? '' : cursor.value ?? '', 20)
      candidates.value = reset ? page.data : [...candidates.value, ...page.data]
      cursor.value = page.meta.next_cursor ?? null
    } catch (e) { error.value = msg(e) }
  })
}
async function assign(candidate: MentorCandidate) {
  if (!assignOrg.value || candidate.is_member || !confirm(`确认将 ${candidate.name} 分配到 ${assignOrg.value.name}？`)) return
  try { await teacherAPI.assignMentor(assignOrg.value.id, candidate.id); toast.success('导师已加入组织'); await search() } catch (e) { error.value = msg(e) }
}
async function openMembers(row: Organization) {
  membersOrg.value = row
  memberStatusFilter.value = ''
  memberError.value = ''
  await loadMembers()
}
async function loadMembers() {
  if (!membersOrg.value) return
  await memberLoadState.run(async () => {
    try {
      members.value = await teacherAPI.organizationMembers(membersOrg.value!.id, memberStatusFilter.value || undefined)
      memberError.value = ''
    } catch (e) {
      memberError.value = apiErrorMessage(e, '加载组织成员失败')
    }
  })
}
async function toggleMemberStatus(member: OrgMember) {
  if (!membersOrg.value) return
  const next = member.status === 'active' ? 'inactive' : 'active'
  if (next === 'inactive' && !confirm(`确定停用成员 ${member.name} 的组织资格吗？停用后其所属本组织的关联调用将被阻断。`)) return
  try {
    const updated = await teacherAPI.updateOrganizationMemberStatus(membersOrg.value.id, member.user_id, next)
    members.value = members.value.map(item => item.user_id === updated.user_id ? updated : item)
    memberError.value = ''
    toast.success(next === 'inactive' ? '成员已停用' : '成员已启用')
  } catch (e) {
    memberError.value = apiErrorMessage(e, '更新成员状态失败')
  }
}
async function invite() {
  const email = inviteEmail.value.trim()
  if (!email) {
    inviteError.value = '请填写老师邮箱'
    return
  }
  await actions.run('invite-teacher', async () => {
    try {
      await teacherAPI.invite(email)
      toast.success('老师邀请已发送')
      inviteOpen.value = false
      inviteEmail.value = ''
      inviteError.value = ''
    } catch (e) {
      inviteError.value = apiErrorMessage(e, '发送邀请失败')
    }
  })
}
function msg(e: unknown) { return e instanceof APIError ? e.message : '请求失败' }
onMounted(load)
</script>
<template>
  <section class="page">
    <div class="page-heading">
      <div><p class="eyebrow">TEACHER</p><h1>组织管理</h1><p class="muted">维护组织、管理成员、分配导师并邀请老师。</p></div>
      <div class="actions"><button class="button secondary" @click="inviteError='';inviteOpen=true">邀请老师</button><button class="button primary" @click="open()">添加组织</button></div>
    </div>
    <p v-if="error" class="error banner">{{error}}</p>
    <LoadingRegion :initial-loading="loadState.initialLoading.value" :refreshing="loadState.refreshing.value" variant="list" label="正在加载组织">
      <section class="panel"><div class="table"><article v-for="row in rows" :key="row.id" class="list-row"><div><strong>{{row.name}}</strong><p class="muted">{{row.description||'暂无说明'}}</p></div><div class="actions"><StatusBadge :status="row.status"/><button class="button ghost" @click="open(row)">编辑</button><button class="button ghost" @click="openMembers(row)">成员管理</button><button class="button ghost" @click="assignOrg=row;query='';search()">分配导师</button><button class="button" :class="row.status==='active'?'danger':'secondary'" @click="toggle(row)">{{row.status==='active'?'停用':'启用'}}</button></div></article></div></section>
    </LoadingRegion>
    <AppDialog :open="drawer" :title="editing?'编辑组织':'创建组织'" @update:open="drawer=$event"><form @submit.prevent="save"><label>名称<input v-model="form.name" maxlength="128" required/></label><label>说明<textarea v-model="form.description" rows="4"/></label><label>状态<select v-model="form.status"><option value="active">启用</option><option value="inactive">停用</option></select></label><div class="actions"><button class="button primary">保存</button></div></form></AppDialog>
    <AppDialog :open="Boolean(assignOrg)" :title="`分配导师 · ${assignOrg?.name||''}`" @update:open="assignOrg=$event?assignOrg:null"><LoadingRegion :initial-loading="candidateLoadState.initialLoading.value" :refreshing="candidateLoadState.refreshing.value" variant="list" label="正在加载导师候选"><div class="row"><input v-model="query" placeholder="搜索姓名或邮箱" @keyup.enter="search()"/><button class="button secondary" @click="search()">搜索</button></div><article v-for="candidate in candidates" :key="candidate.id" class="list-row"><div><strong>{{candidate.name}}</strong><p class="muted">{{candidate.email}}</p></div><button class="button primary" :disabled="candidate.is_member" @click="assign(candidate)">{{candidate.is_member?'已加入':'分配'}}</button></article><button v-if="cursor" class="button ghost wide" @click="search(false)">加载更多</button></LoadingRegion></AppDialog>
    <AppDialog :open="Boolean(membersOrg)" :title="`组织成员管理 · ${membersOrg?.name||''}`" wide @update:open="membersOrg=$event?membersOrg:null">
      <p v-if="memberError" class="error banner">{{memberError}}</p>
      <div class="row">
        <label>成员状态<select v-model="memberStatusFilter" @change="loadMembers"><option value="">全部</option><option value="active">已启用</option><option value="inactive">已停用</option></select></label>
        <button class="button secondary" @click="loadMembers">刷新</button>
      </div>
      <LoadingRegion :initial-loading="memberLoadState.initialLoading.value" :refreshing="memberLoadState.refreshing.value" variant="list" label="正在加载组织成员">
        <div v-if="!members.length" class="empty">暂无组织成员</div>
        <article v-for="member in members" :key="member.user_id" class="list-row">
          <div><strong>{{member.name}}</strong><p class="muted">{{member.email}} · {{roleLabel(member.role)}}</p></div>
          <div class="actions"><StatusBadge :status="member.status"/><button class="button" :class="member.status==='active'?'danger':'secondary'" @click="toggleMemberStatus(member)">{{member.status==='active'?'停用':'启用'}}</button></div>
        </article>
      </LoadingRegion>
    </AppDialog>
    <AppDialog :open="inviteOpen" title="邀请老师" @update:open="inviteOpen=$event">
      <p v-if="inviteError" class="error banner">{{inviteError}}</p>
      <form @submit.prevent="invite">
        <label>老师邮箱<input v-model="inviteEmail" type="email" placeholder="teacher@example.com" required/></label>
        <div class="actions"><LoadingButton class="button primary" type="submit" :pending="actions.pending('invite-teacher')" pending-label="发送中…">发送邀请</LoadingButton></div>
      </form>
    </AppDialog>
  </section>
</template>
