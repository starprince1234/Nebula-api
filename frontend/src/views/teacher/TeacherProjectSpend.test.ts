import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import TeacherProjectSpend from './TeacherProjectSpend.vue'

vi.mock('../../api/teacher', () => ({
  teacherAPI: {
    projectSpend: vi.fn().mockResolvedValue([
      {
        month: '2026-12',
        project_id: 'proj-1',
        project_name: '823项目',
        quota: '10000.000',
        allocated: '6043.000',
        charged: '125.500',
        pending: '3.250',
        available: '3957.000',
        members: [],
        models: [{ id: 'm1', name: 'MiMo', credits: '125.500', calls: 10 }],
        free_models: [],
      },
    ]),
    organizations: vi.fn().mockResolvedValue([{ id: 'org-1', name: '823', status: 'active' }]),
  },
}))

vi.mock('../../composables/useVisibilityPolling', () => ({
  useVisibilityPolling: (fn: () => void) => {
    void fn()
  },
}))

describe('TeacherProjectSpend', () => {
  it('displays allocated and pending credits in both table and detail modal summary', async () => {
    const wrapper = mount(TeacherProjectSpend, {
      global: {
        stubs: {
          CreditDonut: true,
          EmptyState: true,
          AppDialog: { props: ['open', 'title'], template: '<div v-if="open" data-testid="spend-dialog"><slot/></div>' },
        },
      },
    })
    await flushPromises()
    expect(wrapper.text()).toContain('已分配 6043.000')
    expect(wrapper.text()).toContain('待结算 3.250')
    expect(wrapper.text()).toContain('125.500 / 10000.000')
    expect(wrapper.text()).toContain('剩余 9874.500')

    await wrapper.findAll('button').find(btn => btn.text() === '查看大图')!.trigger('click')
    const dialog = wrapper.get('[data-testid="spend-dialog"]')
    expect(dialog.text()).toContain('已分配 6043.000')
    expect(dialog.text()).toContain('待结算 3.250')
    expect(dialog.text()).toContain('已消耗 125.500')
    expect(dialog.text()).toContain('总额度 10000.000')
  })
})
