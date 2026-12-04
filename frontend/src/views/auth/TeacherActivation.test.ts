import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import TeacherActivation from './TeacherActivation.vue'
import { authAPI } from '../../api/auth'

const mockRoute = { hash: '', query: {} as Record<string, string> }
const mockReplace = vi.fn()

vi.mock('vue-router', () => ({
  useRoute: () => mockRoute,
  useRouter: () => ({ replace: mockReplace }),
}))

vi.mock('../../api/auth', () => ({
  authAPI: { activateTeacher: vi.fn().mockResolvedValue({}) },
}))

const mountView = () =>
  mount(TeacherActivation, {
    global: {
      stubs: {
        AuthShell: { template: '<div><slot/></div>' },
        RouterLink: { props: ['to'], template: '<a><slot/></a>' },
        LoadingButton: { props: ['pending'], template: '<button type="submit"><slot/></button>' },
      },
    },
  })

describe('TeacherActivation', () => {
  beforeEach(() => {
    mockRoute.hash = ''
    mockRoute.query = {}
    vi.mocked(authAPI.activateTeacher).mockClear()
    mockReplace.mockClear()
  })

  it('extracts token from URL hash fragment, hides manual token input, and submits', async () => {
    mockRoute.hash = '#token=neb_inv_hash123'
    const wrapper = mountView()
    expect(wrapper.text()).toContain('已从邀请链接自动识别激活令牌')
    expect(wrapper.text()).not.toContain('邀请 Token')

    const inputs = wrapper.findAll('input')
    expect(inputs).toHaveLength(3)
    await inputs[0].setValue('李老师')
    await inputs[1].setValue('StrongPass123!')
    await inputs[2].setValue('StrongPass123!')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(authAPI.activateTeacher).toHaveBeenCalledWith({
      token: 'neb_inv_hash123',
      name: '李老师',
      password: 'StrongPass123!',
    })
    expect(mockReplace).toHaveBeenCalledWith('/login')
  })

  it('falls back to query token when hash is absent and shows manual input when no token exists', async () => {
    mockRoute.query = { token: 'neb_inv_query456' }
    const queryWrapper = mountView()
    expect(queryWrapper.text()).toContain('已从邀请链接自动识别激活令牌')
    expect(queryWrapper.text()).not.toContain('邀请 Token')

    mockRoute.query = {}
    const manualWrapper = mountView()
    expect(manualWrapper.text()).toContain('邀请 Token')
    expect(manualWrapper.findAll('input')).toHaveLength(4)
  })
})
