<template>
  <Field label="Decryption">
    <input
      class="input mono"
      v-model="data.decryption"
      placeholder="mlkem768x25519plus.native.10s.BASE64KEY..."
    />
  </Field>
  <Field label="Fallback">
    <div style="display: flex; gap: 8px;">
      <input
        class="input mono"
        style="flex: 1;"
        :value="data.fallback?.server ?? ''"
        placeholder="127.0.0.1"
        @input="onServerInput"
      />
      <input
        class="input mono"
        style="width: 110px;"
        type="number"
        :value="data.fallback?.server_port ?? ''"
        placeholder="port"
        @input="onPortInput"
      />
    </div>
  </Field>
</template>

<script lang="ts" setup>
import Field from '@/components/ui/Field.vue'

const props = defineProps<{ data: any }>()

function ensureFallback() {
  if (!props.data.fallback) props.data.fallback = { server: '', server_port: 0 }
  return props.data.fallback
}

function clearIfEmpty() {
  const f = props.data.fallback
  if (f && !f.server && !f.server_port) props.data.fallback = undefined
}

function onServerInput(e: Event) {
  const v = (e.target as HTMLInputElement).value
  if (!v) {
    if (props.data.fallback) {
      props.data.fallback.server = ''
      clearIfEmpty()
    }
    return
  }
  ensureFallback().server = v
}

function onPortInput(e: Event) {
  const raw = (e.target as HTMLInputElement).value
  const v = raw ? Number(raw) : 0
  if (!v) {
    if (props.data.fallback) {
      props.data.fallback.server_port = 0
      clearIfEmpty()
    }
    return
  }
  ensureFallback().server_port = v
}
</script>
