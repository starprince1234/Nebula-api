import { mount, flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import TeacherUsers from './TeacherUsers.vue'

vi.mock('../../store/auth', () => ({
  useAuthStore: () => ({ user: { id: 'teacher-self', role: 'teacher' } }),
}))

vi.mock('../../api/teacher', () => ({
  teacherAPI: {
    users: vi.fn().mockResolvedValue([
      { id: 'teacher-self', name: '老师本人', email: 'self@example.com', role: 'teacher', status: 'active', created_at: '2026-12-01T00:00:00Z' },
      { id: 'student-1', name: '学生甲', email: 's1@example.com', role: 'student', status: 'active', created_at: '2026-12-01T00:00:00Z' },
      { id: 'invite-1', name: '受邀老师', email: 'invite@example.com', role: 'teacher', status: 'pending_invite', created_at: '2026-12-01T00:00:00Z' },
    ]),
    updateUserStatus: vi.fn().mockResolvedValue({
      id: 'student-1', name: '学生甲', email: 's1@example.com', role: 'student', status: 'disabled', created_at: '2026-12-01T00:00:00Z',
    }),
    invite: vi.fn().mockResolvedValue({ invited: true }),
  },
}))

describe('TeacherUsers', () => {
  it('disables self-deactivation and allows toggling other active users after confirmation', async () => {
    const { teacherAPI } = await import('../../api/teacher')
    const wrapper = mount(TeacherUsers, {
      global: {
        stubs: {
          LoadingRegion: { template: '<div><slot/></div>' },
          AppDialog: { props: ['open', 'title'], template: '<div v-if="open" :data-title="title"><slot/></div>' },
          StatusBadge: true,
        },
      },
    })
    await flushPromises()
    const disableButtons = wrapper.findAll('button').filter(button => button.text() === '停用')
    expect(disableButtons).toHaveLength(2)
    expect((disableButtons[0].element as HTMLButtonElement).disabled).toBe(true)
    expect((disableButtons[1].element as HTMLButtonElement).disabled).toBe(false)

    await disableButtons[1].trigger('click')
    const dialog = wrapper.get('[data-title="确认停用账号"]')
    await dialog.findAll('button').find(button => button.text().includes('确认'))!.trigger('click')
    await flushPromises()

    expect(teacherAPI.updateUserStatus).toHaveBeenCalledWith('student-1', 'disabled')
  })
})
