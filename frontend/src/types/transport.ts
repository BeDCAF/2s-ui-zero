export const TrspTypes = {
  HTTP: 'http',
  WebSocket: 'ws',
  QUIC: 'quic',
  gRPC: 'grpc',
  HTTPUpgrade: "httpupgrade",
  XHTTP: "xhttp"
}

export type TrspType = typeof TrspTypes[keyof typeof TrspTypes]

export type Transport = HTTP|WebSocket|QUIC|gRPC|HTTPUpgrade|XHTTP

interface TransportBasics {
  type: TrspType
}

export interface HTTP extends TransportBasics {
  host?: string[]
  path?: string
  method?: string
  headers?: {}
  idle_timeout?: string
  ping_timeout?: string
}

export interface WebSocket extends TransportBasics {
  path: string
  headers?: {
    Host: string
  }
  max_early_data?: number
  early_data_header_name?: string
}

export interface QUIC extends TransportBasics {}

export interface gRPC extends TransportBasics {
  service_name?: string
  idle_timeout?: string
  ping_timeout?: string
  permit_without_stream?: boolean
}

export interface HTTPUpgrade extends TransportBasics {
  host?: string
  path?: string
  headers?: {}
}

// XHTTP is the transport the sing-box-zero fork adds (option.V2RayXHTTPOptions).
// Ranges are {from, to} in the server config; out_json writes them back as the
// "from-to" strings a sing-box client reads.
export interface XHTTPRange {
  from: number
  to: number
}

export interface XHTTPXmux {
  max_concurrency?: XHTTPRange
  max_connections?: XHTTPRange
  c_max_reuse_times?: XHTTPRange
  h_max_request_times?: XHTTPRange
  h_max_reusable_secs?: XHTTPRange
  h_keep_alive_period?: number
}

export interface XHTTP extends TransportBasics {
  mode?: "auto" | "packet-up" | "stream-up" | "stream-one"
  host?: string
  path?: string
  headers?: { [key: string]: string }
  x_padding_bytes?: XHTTPRange
  no_grpc_header?: boolean
  no_sse_header?: boolean
  sc_max_each_post_bytes?: XHTTPRange
  sc_min_posts_interval_ms?: XHTTPRange
  sc_max_buffered_posts?: number
  sc_stream_up_server_secs?: XHTTPRange
  server_max_header_bytes?: number
  trusted_x_forwarded_for?: string[]
  xmux?: XHTTPXmux
  x_padding_obfs_mode?: boolean
  x_padding_key?: string
  x_padding_header?: string
  x_padding_placement?: string
  x_padding_method?: string
  uplink_http_method?: string
  session_placement?: string
  session_key?: string
  seq_placement?: string
  seq_key?: string
  uplink_data_placement?: string
  uplink_data_key?: string
  uplink_chunk_size?: XHTTPRange
  session_id_table?: string
  session_id_length?: XHTTPRange
  congestion_controller?: string
  cwnd?: number
}
