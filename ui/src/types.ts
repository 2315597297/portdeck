export type ServiceMode = 'bookmark' | 'managed' | 'registered' | 'discovered';
export type ServiceStatus = 'running' | 'sleeping' | 'starting' | 'stopped' | 'error';
export type AutoGroupReason = 'custom' | 'same_app' | 'same_project' | 'same_process' | '';

export type GroupColor = 'orange' | 'emerald' | 'amber' | 'cyan' | 'rose' | 'zinc';

export interface DeckGroup {
  id: string;
  name: string;
  color?: GroupColor | string;
  collapsed?: boolean;
  order: number;
  created_at: string;
}

export interface ProcessNode {
  pid: number;
  ppid: number;
  name: string;
  memory_mb: number;
  private_mb?: number;
  command?: string;
}

export interface MemorySample {
  ts: number;
  mb: number;
}

export interface Service {
  id: string;
  slug: string;
  name: string;
  node_id: string;
  node_name: string;
  mode: ServiceMode;
  status: ServiceStatus;
  is_system: boolean;
  pinned: boolean;
  hidden: boolean;

  port: number;
  bind_addr?: string;
  protocol: string;
  is_http?: boolean;
  has_web_ui?: boolean;
  launch_kind?: 'web' | 'desktop_app' | 'api' | 'tcp';
  port_role?: string;
  default_path?: string;
  target_url?: string;
  direct_url?: string;
  page_title?: string;
  page_description?: string;
  favicon_url?: string;
  icon_url?: string;

  collection?: string;
  sort_order?: number;
  group?: string;
  auto_group?: string;
  auto_group_reason?: AutoGroupReason;
  project?: string;
  session?: string;
  agent?: string;
  jump_url?: string;
  cwd?: string;
  exe_path?: string;
  git_branch?: string;
  is_worktree?: boolean;
  framework?: string;
  app_kind?: string;
  tags?: string[];
  note?: string;

  cover_url?: string;
  cover_preset?: string;
  accent_color?: string;

  command?: string;

  pid?: number;
  process_name?: string;
  command_line?: string;
  memory_mb: number;
  process_count: number;
  shared_port_count?: number;
  process_tree?: ProcessNode[];
  memory_history?: MemorySample[];

  started_at?: string;
  last_active_at?: string;
  total_uptime_s: number;
  idle_seconds: number;
  last_error?: string;
  created_at: string;
  updated_at: string;
}

export interface NodeInfo {
  id: string;
  name: string;
  os: string;
  arch: string;
  role: 'hub' | 'agent';
  address?: string;
  online: boolean;
  is_local: boolean;
  total_memory_mb?: number;
  used_memory_mb?: number;
  service_count: number;
  total_svc_ram_mb: number;
  last_seen_at: string;
  version: string;
}

export interface UIThemeInfo {
  id: string;
  name: string;
  source: 'builtin' | 'external';
  path?: string;
  description?: string;
}

export interface ClusterStats {
  total_services: number;
  running_services: number;
  sleeping_services: number;
  managed_services: number;
  discovered_services: number;
  system_services: number;
  total_memory_mb: number;
  heavy_idle_count: number;
  online_nodes: number;
}

export interface Snapshot {
  version: string;
  hub_port: number;
  hub_host: string;
  active_ui: string;
  available_uis: UIThemeInfo[];
  nodes: NodeInfo[];
  services: Service[];
  groups?: DeckGroup[];
  card_order?: string[];
  stats: ClusterStats;
  timestamp: string;
}

export interface FirewallStatus {
  blocked: boolean;
  code?: string;
  reason?: string;
  fix_cmd?: string;
}

export interface JoinTokenResponse {
  token: string;
  expires_at: string;
  lan_ips: string[];
  join_url: string;
  ps_cmd: string;
  cmd_download_url?: string;
  sh_cmd: string;
  firewall?: FirewallStatus;
}
