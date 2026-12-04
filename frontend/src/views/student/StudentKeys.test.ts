import { mount, flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import StudentKeys from './StudentKeys.vue'

vi.mock('../../api/student',()=>({studentAPI:{organizations:vi.fn().mockResolvedValue([{id:'org',name:'Org',status:'active'}]),models:vi.fn().mockResolvedValue([{model_id:'common-model',display_name:'Common Model',description:null,category:'text',capabilities:[],input_modalities:['text'],output_modalities:['text'],context_window:null,max_input_tokens:null,max_output_tokens:null,is_common:true,status:'active',route_ready:true,credit_multiplier:'1.000'}]),keys:vi.fn().mockResolvedValue([]),quotaRequests:vi.fn().mockResolvedValue([]),projects:vi.fn().mockResolvedValue([{id:'project',organization_id:'org',name:'Project',status:'active',has_mentor:true,monthly_credit_quota:'100.000'}]),submit:vi.fn(),key:vi.fn(),claim:vi.fn(),requestQuota:vi.fn()}}))

describe('StudentKeys',()=>{it('shows common models and the simplified new-model form',async()=>{const wrapper=mount(StudentKeys,{global:{stubs:{LoadingRegion:{template:'<div><slot/></div>'},AppDialog:{props:['open','title'],template:'<div v-if="open"><slot/></div>'},StatusProgress:true,StatusBadge:true}}});await flushPromises();expect(wrapper.text()).toContain('Common Model');await wrapper.findAll('button').find(button=>button.text()==='申请新模型')!.trigger('click');expect(wrapper.text()).toContain('模型名称（选填）');expect(wrapper.text()).not.toContain('输入模态')})})

describe('model marketplace dialog',()=>{it('stays closed when focus returns to the search input',async()=>{const wrapper=mount(StudentKeys,{global:{stubs:{LoadingRegion:{template:'<div><slot/></div>'},AppDialog:{props:['open','title'],emits:['update:open'],template:'<div v-if="open" :data-title="title"><button class="stub-close" @click="$emit(\'update:open\',false)">关闭</button><slot/></div>'},StatusProgress:true,StatusBadge:true}}});await flushPromises();const selects=wrapper.findAll('select');await selects[0].setValue('org');await flushPromises();await selects[1].setValue('project');const search=wrapper.get('input[placeholder="搜索模型"]');await search.trigger('click');expect(wrapper.find('[data-title="选择模型广场模型"]').exists()).toBe(true);await wrapper.get('.stub-close').trigger('click');await search.trigger('focus');expect(wrapper.find('[data-title="选择模型广场模型"]').exists()).toBe(false)})})

describe('project mentor hint and credit clamping', () => {
  it('clamps default requested_monthly_credits to project quota and marks mentorless projects', async () => {
    const { studentAPI } = await import('../../api/student')
    vi.mocked(studentAPI.projects).mockResolvedValueOnce([
      { id: 'p-no-mentor', organization_id: 'org', name: 'No Mentor Project', status: 'active', has_mentor: false, monthly_credit_quota: '500.000' },
      { id: 'project', organization_id: 'org', name: 'Project', status: 'active', has_mentor: true, monthly_credit_quota: '100.000' },
    ])
    const wrapper = mount(StudentKeys, { global: { stubs: { LoadingRegion: { template: '<div><slot/></div>' }, AppDialog: { props: ['open', 'title'], template: '<div v-if="open"><slot/></div>' }, StatusProgress: true, StatusBadge: true } } })
    await flushPromises()
    const selects = wrapper.findAll('select')
    await selects[0].setValue('org')
    await flushPromises()
    expect(wrapper.text()).toContain('暂无导师，暂不可选')
    await selects[1].setValue('project')
    const creditInput = wrapper.find('input[inputmode="decimal"]').element as HTMLInputElement
    expect(creditInput.value).toBe('100.000')
  })

  it('shows quota increase button for active keys and submits quota requests', async () => {
    const { studentAPI } = await import('../../api/student')
    vi.mocked(studentAPI.keys).mockResolvedValueOnce([
      {
        id: 'key-1',
        name: 'Active Key',
        status: 'active',
        progress: { current: 'active', completed_steps: ['submitted', 'mentor_review', 'teacher_review', 'claimed'] },
        organization: { id: 'org', name: 'Org', status: 'active' },
        project: { id: 'project', organization_id: 'org', name: 'Project', status: 'active', has_mentor: true, monthly_credit_quota: '500.000' },
        models: [],
        requested_monthly_credits: '100.000',
        monthly_credits: '100.000',
        created_at: '2026-12-01T00:00:00Z',
        updated_at: '2026-12-01T00:00:00Z',
      },
    ])
    vi.mocked(studentAPI.requestQuota).mockResolvedValueOnce({} as never)
    const wrapper = mount(StudentKeys, {
      global: {
        stubs: {
          LoadingRegion: { template: '<div><slot/></div>' },
          AppDialog: { props: ['open', 'title'], template: '<div v-if="open" :data-title="title"><slot/></div>' },
          StatusProgress: true,
          StatusBadge: true,
        },
      },
    })
    await flushPromises()
    const quotaBtn = wrapper.findAll('button').find(button => button.text() === '申请增额')
    expect(quotaBtn).toBeDefined()
    await quotaBtn!.trigger('click')
    const dialog = wrapper.get('[data-title="申请月度增额 · Active Key"]')
    await dialog.get('input[inputmode="decimal"]').setValue('250.000')
    await dialog.get('textarea').setValue('需要更多测试额度')
    await dialog.get('form').trigger('submit.prevent')
    await flushPromises()
    expect(studentAPI.requestQuota).toHaveBeenCalledWith('key-1', {
      requested_monthly_credits: '250.000',
      reason: '需要更多测试额度',
    })
  })
})
