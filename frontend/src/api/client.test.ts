import { afterEach, describe, expect, it, vi } from 'vitest'
import { APIError, apiErrorMessage, networkActivity, normalizeApiBaseUrl, request, token } from './client'
import { authAPI } from './auth'

describe('API client', () => {
  afterEach(() => { vi.unstubAllGlobals(); token.set(null); networkActivity.reads = 0; networkActivity.writes = 0 })

  it('normalizes trailing slashes on VITE_API_BASE_URL', () => {
    expect(normalizeApiBaseUrl('https://api.lwm78.top/')).toBe('https://api.lwm78.top')
    expect(normalizeApiBaseUrl(' https://api.lwm78.top/// ')).toBe('https://api.lwm78.top')
    expect(normalizeApiBaseUrl('')).toBe('')
  })

  it('parses structured errors', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(JSON.stringify({ error: { code: 'MODEL_NOT_READY', message: '模型尚未就绪', details: { model_ids: ['m1'] } } }), { status: 409, headers: { 'Content-Type': 'application/json' } })))
    await expect(request('/api/v1/teacher/api-key-reviews/id/approve', { method: 'POST' })).rejects.toMatchObject({ code: 'MODEL_NOT_READY', status: 409 })
  })

  it('turns approval and validation errors into actionable Chinese messages', () => {
    expect(apiErrorMessage(new APIError('mentor is no longer a member of the project organization', 409, 'MENTOR_NOT_IN_ORGANIZATION'))).toBe('该导师未加入项目所属组织，请先在“组织管理”中分配导师')
    expect(apiErrorMessage(new APIError('mentor already belongs to the project', 409, 'MENTOR_ALREADY_PROJECT_MEMBER'))).toBe('该导师已经加入此项目，无需重复审批')
    expect(apiErrorMessage(new APIError('rejection reason is required', 400, 'REJECTION_REASON_REQUIRED'))).toBe('驳回原因不能为空，请填写具体原因')
    expect(apiErrorMessage(new APIError('request validation failed', 400, 'VALIDATION_ERROR', [{ field: 'body', reason: 'unexpected end of JSON input' }]))).toBe('body：请求内容不完整')
    expect(apiErrorMessage(new APIError('one or more models are not ready', 409, 'MODEL_NOT_READY', { model_ids: ['gpt-4.1', 'embedding-3'] }))).toContain('gpt-4.1、embedding-3')
    expect(apiErrorMessage(new APIError('json: unknown field "confirm"', 400, 'VALIDATION_ERROR', [{ field: 'body', reason: 'json: unknown field "confirm"' }]))).toContain('confirm')
    expect(apiErrorMessage(new APIError('email is already registered', 409, 'EMAIL_ALREADY_REGISTERED'))).toBe('该邮箱已注册，请直接登录')
    expect(apiErrorMessage(new APIError('invalid email or password', 401, 'INVALID_CREDENTIALS'))).toBe('邮箱或密码不正确')
    expect(apiErrorMessage(new APIError('invalid email', 400, 'VALIDATION_ERROR'))).toBe('邮箱格式不正确，请检查后重试')
    expect(apiErrorMessage(new APIError('API key name is already in use', 409, 'RESOURCE_NAME_CONFLICT'))).toBe('Key 名称已存在，请更换名称')
    expect(apiErrorMessage(new APIError('model ID already exists', 409, 'RESOURCE_NAME_CONFLICT'))).toBe('该模型 ID 已存在，请直接配置已有模型')
    expect(apiErrorMessage(new APIError('requested monthly credits exceed project quota', 400, 'VALIDATION_ERROR'))).toBe('申请月额度不能超过所属项目的月度总额度')
    expect(apiErrorMessage(new APIError('multiplier change reason is required', 400, 'VALIDATION_ERROR'))).toBe('修改已有模型倍率时必须填写变更原因')
    expect(apiErrorMessage(new APIError('invalid name', 400, 'VALIDATION_ERROR'))).toBe('名称不能为空或超出长度限制')
    expect(apiErrorMessage(new APIError('invalid probe base url', 400, 'VALIDATION_ERROR'))).toBe('探测地址格式不正确，请填写有效的 http/https URL')
    expect(apiErrorMessage(new APIError('cannot disable your own account', 400, 'VALIDATION_ERROR'))).toBe('不能停用当前登录的老师账号')
    expect(apiErrorMessage(new APIError('pending invite users cannot be manually activated', 409, 'INVALID_STATE_TRANSITION'))).toBe('待激活账号需由受邀人通过邀请链接完成激活，不能手动启用')
    expect(apiErrorMessage(new APIError('an open quota request already exists for this API key', 409, 'INVALID_STATE_TRANSITION'))).toBe('该 API Key 已有待处理的增额申请，请等待审核完成后再试')
    expect(apiErrorMessage(new APIError('dependency failure', 503, 'DEPENDENCY_UNAVAILABLE', { operation: 'api_key_approval', state_changed: false }, 'request-123'))).toBe('终审未完成，额度和申请状态均未变更。请联系管理员并提供请求编号 request-123')
  })

  it('registers with only the fields accepted by the server DTO', async () => {
    let body = ''
    vi.stubGlobal('fetch', vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => { body = String(init?.body ?? ''); return new Response(JSON.stringify({ data: {} }), { status: 201, headers: { 'Content-Type': 'application/json' } }) }))
    await authAPI.register('student', { name: '学生', email: 'student@example.com', password: 'a-secure-password', verification_code: '123456' })
    expect(JSON.parse(body)).toEqual({ name: '学生', email: 'student@example.com', password: 'a-secure-password', verification_code: '123456' })
  })

  it('shares one refresh request across concurrent 401 responses', async () => {
    token.set('expired')
    let refreshes = 0
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.includes('/auth/refresh')) { refreshes++; await Promise.resolve(); return new Response(JSON.stringify({ data: { access_token: 'fresh', user: {} } }), { status: 200, headers: { 'Content-Type': 'application/json' } }) }
      const auth = token.get()
      return auth === 'fresh' ? new Response(JSON.stringify({ data: { ok: true } }), { status: 200, headers: { 'Content-Type': 'application/json' } }) : new Response('{}', { status: 401, headers: { 'Content-Type': 'application/json' } })
    })
    vi.stubGlobal('fetch', fetchMock)
    await Promise.all([request<{ok:boolean}>('/api/v1/me'), request<{ok:boolean}>('/api/v1/me')])
    expect(refreshes).toBe(1)
  })

  it('tracks reads and always clears activity after failures', async () => {
    let release!: () => void
    vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>(resolve => {
      release = () => resolve(new Response(JSON.stringify({ error: { code: 'FAILED', message: '失败' } }), { status: 500, headers: { 'Content-Type': 'application/json' } }))
    })))
    const pending = request('/api/v1/models')
    expect(networkActivity.reads).toBe(1)
    release()
    await expect(pending).rejects.toBeInstanceOf(APIError)
    expect(networkActivity.reads).toBe(0)
    expect(networkActivity.writes).toBe(0)
  })
})
