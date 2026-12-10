<script lang="ts">
import { defineComponent, h, reactive, ref, type VNode } from 'vue'
import Tab from './Tab.vue'

// Tabs that share a `group` stay in sync across the page (e.g. every
// "Query string / JSON body" switch flips together).
const groups = reactive<Record<string, string>>({})

export default defineComponent({
  name: 'Tabs',
  props: { group: { type: String, default: '' } },
  setup(props, { slots }) {
    const local = ref(0)
    return () => {
      const panels = (slots.default?.() ?? []).flatMap(function flat(v: VNode): VNode[] {
        return Array.isArray(v.children) && typeof v.type === 'symbol'
          ? (v.children as VNode[]).flatMap(flat)
          : [v]
      }).filter((v) => v.type === Tab)
      const labels = panels.map((p) => String(p.props?.label ?? ''))
      let active = local.value
      if (props.group && groups[props.group]) {
        const i = labels.indexOf(groups[props.group])
        if (i >= 0) active = i
      }
      return h('div', { class: 'snorql-tabs' }, [
        h(
          'div',
          { class: 'snorql-tabs-bar', role: 'tablist' },
          labels.map((label, i) =>
            h(
              'button',
              {
                type: 'button',
                role: 'tab',
                class: { on: i === active },
                'aria-selected': i === active,
                onClick: () => {
                  local.value = i
                  if (props.group) groups[props.group] = label
                }
              },
              label
            )
          )
        ),
        ...panels.map((p, i) =>
          h('div', { class: ['snorql-tabs-panel', { on: i === active }], role: 'tabpanel' }, [p])
        )
      ])
    }
  }
})
</script>
