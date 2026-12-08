<template>
  <!-- Basic -->
  <div class="grid2">
    <Field :label="$t('transport.host')">
      <input class="input mono" v-model="transport.host" />
    </Field>
    <Field :label="$t('transport.path')">
      <input class="input mono" v-model="transport.path" />
    </Field>
  </div>
  <div class="grid2">
    <Field label="Mode">
      <Select v-model="mode">
        <option value="auto">auto</option>
        <option value="packet-up">packet-up</option>
        <option value="stream-up">stream-up</option>
        <option value="stream-one">stream-one</option>
      </Select>
    </Field>
    <Field label="Uplink HTTP Method">
      <Select v-model="uplinkHttpMethod">
        <option value="POST">POST</option>
        <option value="GET">GET</option>
      </Select>
    </Field>
  </div>

  <Headers :data="transport" />

  <hr class="form-divider" />
  <SectionLabel>SC / Limits</SectionLabel>
  <div class="grid2">
    <Field label="SC Max Each Post Bytes">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.sc_max_each_post_bytes.from" />
        <input class="input mono" type="number" v-model.number="transport.sc_max_each_post_bytes.to" />
      </div>
    </Field>
    <Field label="SC Min Posts Interval Ms">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.sc_min_posts_interval_ms.from" />
        <input class="input mono" type="number" v-model.number="transport.sc_min_posts_interval_ms.to" />
      </div>
    </Field>
    <Field label="SC Stream Up Server Secs">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.sc_stream_up_server_secs.from" />
        <input class="input mono" type="number" v-model.number="transport.sc_stream_up_server_secs.to" />
      </div>
    </Field>
    <Field label="SC Max Buffered Posts">
      <input class="input mono" type="number" v-model.number="transport.sc_max_buffered_posts" />
    </Field>
    <Field label="Server Max Header Bytes">
      <input class="input mono" type="number" v-model.number="transport.server_max_header_bytes" />
    </Field>
    <Field label="Trusted X-Forwarded-For">
      <input class="input mono" v-model="trustedXForwardedFor" placeholder="comma separated" />
    </Field>
  </div>
  <div style="margin-bottom: 14px; display: flex; gap: 16px;">
    <SwitchLabel v-model="transport.no_grpc_header" label="No GRPC Header" />
    <SwitchLabel v-model="transport.no_sse_header" label="No SSE Header" />
  </div>

  <hr class="form-divider" />
  <SectionLabel>X-Padding</SectionLabel>
  <div class="grid2">
    <Field label="X-Padding Bytes">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.x_padding_bytes.from" />
        <input class="input mono" type="number" v-model.number="transport.x_padding_bytes.to" />
      </div>
    </Field>
    <Field label="X-Padding Placement">
      <Select v-model="xPaddingPlacement">
        <option value="queryInHeader">queryInHeader</option>
        <option value="cookie">cookie</option>
        <option value="header">header</option>
        <option value="query">query</option>
      </Select>
    </Field>
    <Field label="X-Padding Method">
      <Select v-model="xPaddingMethod">
        <option value="repeat-x">repeat-x</option>
        <option value="tokenish">tokenish</option>
      </Select>
    </Field>
    <Field label="X-Padding Key">
      <input class="input mono" v-model="transport.x_padding_key" placeholder="x_padding" />
    </Field>
    <Field label="X-Padding Header">
      <input class="input mono" v-model="transport.x_padding_header" placeholder="X-Padding" />
    </Field>
  </div>
  <div style="margin-bottom: 14px;">
    <SwitchLabel v-model="transport.x_padding_obfs_mode" label="X-Padding Obfs Mode" />
  </div>

  <hr class="form-divider" />
  <SectionLabel>Uplink Data / Session</SectionLabel>
  <div class="grid2">
    <Field label="Uplink Data Placement">
      <Select v-model="uplinkDataPlacement">
        <option value="auto">auto</option>
        <option value="body">body</option>
        <option value="cookie">cookie</option>
        <option value="header">header</option>
      </Select>
    </Field>
    <Field label="Uplink Data Key">
      <input class="input mono" v-model="transport.uplink_data_key" />
    </Field>
    <Field label="Uplink Chunk Size">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.uplink_chunk_size.from" />
        <input class="input mono" type="number" v-model.number="transport.uplink_chunk_size.to" />
      </div>
    </Field>
  </div>
  <div class="grid2">
    <Field label="Session Placement">
      <Select v-model="sessionPlacement">
        <option value="path">path</option>
        <option value="cookie">cookie</option>
        <option value="header">header</option>
        <option value="query">query</option>
      </Select>
    </Field>
    <Field label="Session Key">
      <input class="input mono" v-model="transport.session_key" />
    </Field>
    <Field label="Seq Placement">
      <Select v-model="seqPlacement">
        <option value="path">path</option>
        <option value="cookie">cookie</option>
        <option value="header">header</option>
        <option value="query">query</option>
      </Select>
    </Field>
    <Field label="Seq Key">
      <input class="input mono" v-model="transport.seq_key" />
    </Field>
    <Field label="Session ID Table">
      <input class="input mono" v-model="transport.session_id_table" />
    </Field>
    <Field label="Session ID Length">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.session_id_length.from" />
        <input class="input mono" type="number" v-model.number="transport.session_id_length.to" />
      </div>
    </Field>
  </div>

  <hr class="form-divider" />
  <SectionLabel>TCP / Congestion</SectionLabel>
  <div class="grid2">
    <Field label="Congestion Controller">
      <Select v-model="congestionController">
        <option value="">Default</option>
        <option value="bbr">bbr</option>
        <option value="cubic">cubic</option>
        <option value="new_reno">new_reno</option>
        <option value="reno">reno</option>
      </Select>
    </Field>
    <Field label="CWND">
      <input class="input mono" type="number" v-model.number="transport.cwnd" />
    </Field>
  </div>

  <hr class="form-divider" />
  <SectionLabel>Xmux</SectionLabel>
  <div class="grid2">
    <Field label="Max Concurrency">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.xmux.max_concurrency.from" />
        <input class="input mono" type="number" v-model.number="transport.xmux.max_concurrency.to" />
      </div>
    </Field>
    <Field label="Max Connections">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.xmux.max_connections.from" />
        <input class="input mono" type="number" v-model.number="transport.xmux.max_connections.to" />
      </div>
    </Field>
    <Field label="C-Max Reuse Times">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.xmux.c_max_reuse_times.from" />
        <input class="input mono" type="number" v-model.number="transport.xmux.c_max_reuse_times.to" />
      </div>
    </Field>
    <Field label="H-Max Request Times">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.xmux.h_max_request_times.from" />
        <input class="input mono" type="number" v-model.number="transport.xmux.h_max_request_times.to" />
      </div>
    </Field>
    <Field label="H-Max Reusable Secs">
      <div style="display: flex; gap: 8px;">
        <input class="input mono" type="number" v-model.number="transport.xmux.h_max_reusable_secs.from" />
        <input class="input mono" type="number" v-model.number="transport.xmux.h_max_reusable_secs.to" />
      </div>
    </Field>
    <Field label="H-Keep Alive Period">
      <input class="input mono" type="number" v-model.number="transport.xmux.h_keep_alive_period" />
    </Field>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted } from 'vue'
import Field from '@/components/ui/Field.vue'
import Select from '@/components/ui/Select.vue'
import SwitchLabel from '@/components/ui/SwitchLabel.vue'
import SectionLabel from '@/components/ui/SectionLabel.vue'
import Headers from '../Headers.vue'

const props = defineProps<{ transport: any }>()

const mode = computed({
  get: () => props.transport.mode ?? 'auto',
  set: (v: string) => { props.transport.mode = v },
})

const uplinkHttpMethod = computed({
  get: () => props.transport.uplink_http_method ?? 'POST',
  set: (v: string) => { props.transport.uplink_http_method = v },
})

const trustedXForwardedFor = computed({
  get: () => Array.isArray(props.transport.trusted_x_forwarded_for) ? props.transport.trusted_x_forwarded_for.join(',') : '',
  set: (v: string) => { props.transport.trusted_x_forwarded_for = v ? v.split(',').map((s: string) => s.trim()) : undefined },
})

const xPaddingPlacement = computed({
  get: () => props.transport.x_padding_placement ?? 'queryInHeader',
  set: (v: string) => { props.transport.x_padding_placement = v },
})

const xPaddingMethod = computed({
  get: () => props.transport.x_padding_method ?? 'repeat-x',
  set: (v: string) => { props.transport.x_padding_method = v },
})

const uplinkDataPlacement = computed({
  get: () => props.transport.uplink_data_placement ?? 'auto',
  set: (v: string) => { props.transport.uplink_data_placement = v },
})

const sessionPlacement = computed({
  get: () => props.transport.session_placement ?? 'path',
  set: (v: string) => { props.transport.session_placement = v },
})

const seqPlacement = computed({
  get: () => props.transport.seq_placement ?? 'path',
  set: (v: string) => { props.transport.seq_placement = v },
})

const congestionController = computed({
  get: () => props.transport.congestion_controller ?? '',
  set: (v: string) => { props.transport.congestion_controller = v },
})

onMounted(() => {
  props.transport.mode ??= 'auto'
  props.transport.path ??= '/'
  if (!props.transport.headers) props.transport.headers = {}

  const ensureRange = (obj: any, key: string, defFrom: number, defTo: number) => {
    if (!obj[key]) obj[key] = { from: defFrom, to: defTo }
  }

  // Значения по умолчанию из checkV2RayXHTTPBaseOptions и геттеров Go
  ensureRange(props.transport, 'sc_max_each_post_bytes', 1000000, 1000000)
  ensureRange(props.transport, 'sc_min_posts_interval_ms', 30, 30)
  ensureRange(props.transport, 'sc_stream_up_server_secs', 20, 80)
  ensureRange(props.transport, 'x_padding_bytes', 100, 1000)
  
  if (!props.transport.uplink_chunk_size) props.transport.uplink_chunk_size = { from: 0, to: 0 }
  if (!props.transport.session_id_length) props.transport.session_id_length = { from: 0, to: 0 }

  if (!props.transport.xmux) {
    props.transport.xmux = {
      max_concurrency: { from: 1, to: 1 },
      max_connections: { from: 0, to: 0 },
      c_max_reuse_times: { from: 0, to: 0 },
      h_max_request_times: { from: 600, to: 900 },
      h_max_reusable_secs: { from: 1800, to: 3000 },
      h_keep_alive_period: 0
    }
  }
})
</script>
