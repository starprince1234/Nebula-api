<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { authAPI } from '../../api/auth'
import { APIError } from '../../api/client'
import AuthShell from '../../components/AuthShell.vue'
import LoadingButton from '../../components/LoadingButton.vue'
import { useToast } from '../../composables/useToast'

const route = useRoute()
const router = useRouter()
const toast = useToast()

const urlToken = computed(() => {
  const hashToken = new URLSearchParams((route.hash || '').replace(/^#/, '')).get('token')?.trim()
  if (hashToken) return hashToken
  const queryToken = route.query.token
  return typeof queryToken === 'string' ? queryToken.trim() : ''
})

const form = reactive({ token: urlToken.value, name: '', password: '', confirm: '' })
const error = ref('')
const activating = ref(false)

watch(urlToken, (value) => {
  if (value) form.token = value
})

async function submit() {
  if (activating.value) return
  error.value = ''
  if (form.password.length < 12 || form.password.length > 128) {
    error.value = '密码长度必须为 12–128 个字符'
    return
  }
  if (form.password !== form.confirm) {
    error.value = '两次输入的密码不一致'
    return
  }
  activating.value = true
  try {
    await authAPI.activateTeacher({ token: form.token, name: form.name, password: form.password })
    toast.success('老师账号已激活，请登录')
    await router.replace('/login')
  } catch (e) {
    error.value = e instanceof APIError ? e.message : '激活失败'
  } finally {
    activating.value = false
  }
}
</script>

<template>
  <AuthShell>
    <section class="auth-card panel">
      <RouterLink to="/login">← 返回登录</RouterLink>
      <h1>激活老师账号</h1>
      <p v-if="urlToken" class="muted">已从邀请链接自动识别激活令牌，请设置姓名与登录密码完成激活。</p>
      <form @submit.prevent="submit">
        <fieldset :disabled="activating">
          <label v-if="!urlToken">邀请 Token<input v-model="form.token" required></label>
          <label>姓名<input v-model="form.name" required></label>
          <label>设置密码<input v-model="form.password" type="password" minlength="12" maxlength="128" required></label>
          <label>确认密码<input v-model="form.confirm" type="password" minlength="12" maxlength="128" required></label>
        </fieldset>
        <p v-if="error" class="error">{{ error }}</p>
        <LoadingButton class="button primary wide" type="submit" :pending="activating" pending-label="激活中…">完成激活</LoadingButton>
      </form>
    </section>
  </AuthShell>
</template>
