import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import StudentModels from './StudentModels.vue'

vi.mock('../../api/student', () => ({
  studentAPI: {
    models: vi.fn().mockResolvedValue([
      {
        model_id: 'gpt-ready',
        display_name: 'Ready Model',
        description: 'Ready desc',
        category: 'text',
        capabilities: ['reasoning'],
        input_modalities: ['text'],
        output_modalities: ['text'],
        context_window: 128000,
        max_input_tokens: 128000,
        max_output_tokens: 4000,
        is_common: true,
        status: 'active',
        route_ready: true,
        credit_multiplier: '1.000',
      },
      {
        model_id: 'gpt-unready',
        display_name: 'Pending Route Model',
        description: null,
        category: 'text',
        capabilities: [],
        input_modalities: ['text'],
        output_modalities: ['text'],
        context_window: null,
        max_input_tokens: null,
        max_output_tokens: null,
        is_common: false,
        status: 'pending_configuration',
        route_ready: false,
        credit_multiplier: null,
      },
    ]),
  },
}))

describe('StudentModels', () => {
  it('renders route_ready status badge on cards and inside detail modal dl', async () => {
    const wrapper = mount(StudentModels, {
      global: {
        stubs: {
          LoadingRegion: { template: '<div><slot/></div>' },
          AppDialog: { props: ['open', 'title'], template: '<div v-if="open"><slot/></div>' },
          StatusBadge: true,
          EmptyState: true,
        },
      },
    })
    await flushPromises()
    expect(wrapper.text()).toContain('路由就绪')
    expect(wrapper.text()).toContain('待配置路由')

    const detailButtons = wrapper.findAll('button').filter(btn => btn.text() === '查看详情')
    await detailButtons[0].trigger('click')
    expect(wrapper.find('dl').text()).toContain('路由状态')
    expect(wrapper.find('dl').text()).toContain('路由就绪')
  })
})
