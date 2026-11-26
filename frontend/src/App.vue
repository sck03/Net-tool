<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, ref, watch } from "vue";
import { api, errorText } from "./shared/api";
import {
  blankCredentials,
  type Device,
  type Snapshot,
  type Intent,
  type TerminalInfo,
} from "./shared/types";
import Icon from "./shared/Icon.vue";
import DeviceDialog from "./features/inventory/DeviceDialog.vue";
import ConnectDialog from "./features/inventory/ConnectDialog.vue";
import Resources from "./features/config/Resources.vue";
import PlanDrawer from "./features/plans/PlanDrawer.vue";
import BootstrapPanel from "./features/bootstrap/BootstrapPanel.vue";
import HistoryPanel from "./features/history/HistoryPanel.vue";
import TerminalPanel from "./features/terminal/TerminalPanel.vue";
import SettingsPanel from "./features/settings/SettingsPanel.vue";
import ConfigAudit from "./features/audit/ConfigAudit.vue";
import { useWorkspace } from "./features/workspace/useWorkspace";
import { useDeviceQueries } from "./features/terminal/useDeviceQueries";
import {
  useEnvironment,
  deviceEnvironment,
  type Environment,
} from "./features/workspace/useEnvironment";
import EnvironmentHome from "./features/workspace/EnvironmentHome.vue";
import { ensureDemoDevices } from "./features/inventory/demo";

const ManualTerminal = defineAsyncComponent(
  () => import("./features/terminal/ManualTerminal.vue"),
);

const error = ref("");
const {
  devices,
  sessions,
  selected,
  snapshot,
  snapshots,
  jobs,
  jobsNext,
  snapshotsNext,
  moreLoading,
  loadOlder,
  plan,
  device,
  session,
  connected,
  running,
  snapshotCurrent,
  selectionGuard,
  refresh,
  history,
  acceptSnapshot,
  loadSnapshot,
  acceptJob,
  invalidate,
  selectDevice,
} = useWorkspace((e) => {
  error.value = errorText(e);
});
const {
  commands: queryCommands,
  output: queryOutput,
  loading: queryLoading,
  busy: queryBusy,
  run: runQuery,
} = useDeviceQueries(
  selected,
  { started: invalidate, settled: refresh },
  computed(() => device.value?.identity?.os || ""),
);
const platforms = ref<Awaited<ReturnType<typeof api.platforms>>>([]);
const platformLabel = (id: string) =>
  id === "auto"
    ? "连接后自动识别"
    : platforms.value.find((p) => p.id === id)?.label || id;
const devicePlatform = (d?: Device) =>
  d?.platform === "auto" ? d.identity?.os || "auto" : d?.platform || "";
const { environment, search, members, filtered, counts, remember, enter } =
  useEnvironment(devices);
const tab = ref("overview");
const page = ref("home");
const busy = ref(false);
const message = ref("");
const showDevice = ref(false);
const editing = ref<Device>();
const defaultKind = ref<"ssh" | "sim">("ssh");
function addDevice(real = environment.value !== "sim") {
  editing.value = undefined;
  defaultKind.value = real ? "ssh" : "sim";
  showDevice.value = true;
}
async function enterEnvironment(target: Environment) {
  const id = enter(target);
  showConnect.value = false;
  showDevice.value = false;
  await select(target === "all" ? "" : id);
  if (target === "all") page.value = "home";
}
const showConnect = ref(false);
const manualConnect = ref(false);
const manualActive = computed(() => !!session.value?.manualId);
const manualSessions = computed(() =>
  sessions.value
    .filter((s) => s.manualId)
    .map((s) => ({
      info: { id: s.manualId!, deviceId: s.deviceId, endpointId: s.endpointId },
      platform: devicePlatform(devices.value.find((d) => d.id === s.deviceId)),
    })),
);
function startConnection(manual = false) {
  manualConnect.value = manual;
  showConnect.value = true;
}
async function terminalConnected(info: TerminalInfo) {
  showConnect.value = false;
  invalidate(info.deviceId);
  await refresh();
  if (selected.value === info.deviceId) {
    tab.value = "manual";
    message.value =
      "已打开手工终端；命令直接发送到设备，关闭后请重新连接并采集。";
  }
}
async function terminalClosed() {
  await refresh();
  message.value = "手工终端已关闭；请重新连接并采集配置。";
}
const sysname = ref("");
const configSource = ref("running");
const fault = ref("");
const info = ref({
  version: "读取中…",
  mode: "desktop",
  dataDirectory: "",
});
const operationBusy = computed(
  () => busy.value || running.value || queryBusy.value || manualActive.value,
);
const editingDisabled = computed(
  () => operationBusy.value || !snapshotCurrent.value,
);
const simulation = computed(() => device.value?.endpoints[0]?.kind === "sim");
const activeEndpoint = computed(
  () =>
    device.value?.endpoints.find((e) => e.id === session.value?.endpointId) ||
    device.value?.endpoints[0],
);
const readOnly = computed(
  () =>
    platforms.value.find((p) => p.id === devicePlatform(device.value))
      ?.readOnly ?? true,
);
const activeCount = computed(
  () => sessions.value.filter((s) => s.connected || s.manualId).length,
);
const tabs = [
  { id: "overview", label: "概览", icon: "network" },
  { id: "ports", label: "接口", icon: "box" },
  { id: "vlans", label: "VLAN", icon: "box" },
  { id: "routes", label: "路由", icon: "route" },
  { id: "config", label: "配置原文", icon: "file" },
  { id: "bootstrap", label: "重新开局", icon: "reset" },
  { id: "history", label: "历史", icon: "history" },
  { id: "terminal", label: "设备查询", icon: "terminal" },
  { id: "manual", label: "手工终端", icon: "terminal" },
];
const raw = computed(() =>
  !snapshot.value
    ? ""
    : configSource.value === "running"
      ? snapshot.value.raw
      : configSource.value === "main"
        ? snapshot.value.main.raw
        : snapshot.value.backup.raw,
);
const date = (v?: string) =>
  v ? new Date(v).toLocaleString("zh-CN", { hour12: false }) : "尚未采集";
async function action<T>(fn: () => Promise<T>) {
  const current = selectionGuard();
  busy.value = true;
  error.value = "";
  try {
    return await fn();
  } catch (e) {
    if (current()) error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function select(id: string) {
  const target = devices.value.find((item) => item.id === id);
  if (target) environment.value = deviceEnvironment(target);
  remember(id);
  page.value = "workspace";
  tab.value = "overview";
  error.value = "";
  message.value = "";
  await selectDevice(id);
}
watch(
  () => snapshot.value?.id,
  () => {
    sysname.value = snapshot.value?.state.sysname || "";
  },
);
async function seed() {
  const current = selectionGuard();
  await action(async () => {
    const first = await ensureDemoDevices();
    await refresh();
    if (!current()) return;
    enter("sim");
    const selection = select(first.id);
    const stillSelected = selectionGuard();
    await selection;
    if (!stillSelected()) return;
    const existing = sessions.value.find((s) => s.deviceId === first.id);
    if (existing?.connected || existing?.manualId) return;
    const result = await api.connect(
      first.id,
      first.endpoints[0]!.id,
      blankCredentials(),
    );
    if (stillSelected()) acceptSnapshot(result);
    await refresh();
    if (!stillSelected()) return;
    await history();
    message.value = "已载入两台模拟设备；所有操作仅发生在本机。";
  });
}
async function connectedResult(s: Snapshot) {
  showConnect.value = false;
  if (s.deviceId !== selected.value) {
    await refresh();
    return;
  }
  acceptSnapshot(s);
  await refresh();
  await history();
  message.value = s.complete
    ? "已连接，配置已加密备份。"
    : "已连接；部分采集信息不完整。";
}
async function saved(d: Device) {
  showDevice.value = false;
  editing.value = undefined;
  await refresh();
  enter(deviceEnvironment(d));
  await select(d.id);
}
async function collect() {
  const id = selected.value;
  const current = selectionGuard();
  await action(async () => {
    invalidate(id);
    const result = await api.collect(id);
    if (!current()) return;
    acceptSnapshot(result);
    await refresh();
    await history();
    if (current()) message.value = "已重新采集并保存快照。";
  });
}
async function disconnect() {
  const id = selected.value;
  const current = selectionGuard();
  await action(async () => {
    await api.disconnect(id);
    invalidate(id);
    await refresh();
    if (current()) message.value = "连接已断开。";
  });
}
async function preview(intent: Intent, kind = "change") {
  if (!snapshot.value || editingDisabled.value) return;
  const current = selectionGuard();
  await action(async () => {
    const result = await api.plan(
      selected.value,
      snapshot.value!.id,
      intent,
      kind,
    );
    if (current()) plan.value = result;
  });
}
async function execute(save: boolean) {
  if (!plan.value) return;
  const current = selectionGuard();
  await action(async () => {
    const job = await api.execute(
      plan.value!.id,
      plan.value!.digest,
      crypto.randomUUID(),
      save,
    );
    if (!current()) return;
    acceptJob(job);
    plan.value = undefined;
    tab.value = "history";
    message.value = "已提交作业，可在历史中查看每一步。";
  });
}
async function cancel(id: string) {
  await action(async () => {
    await api.cancel(id);
    message.value = "已请求停止后续步骤；已发送的命令可能继续生效。";
  });
}
async function viewSnapshot(id: string) {
  const current = selectionGuard();
  await action(async () => {
    if (!(await loadSnapshot(id)) || !current()) return;
    tab.value = "config";
    message.value = "正在查看历史快照；编辑前请重新读取当前配置。";
  });
}
async function setFault() {
  await action(async () => {
    await api.fault(selected.value, fault.value);
    message.value = "故障注入已设置，仅下一次对应模拟操作触发。";
  });
}
async function remove() {
  if (!device.value) return;
  await action(async () => {
    await api.deleteDevice(device.value!.id);
    await select("");
    await refresh();
    message.value = "档案已删除；既有加密历史记录仍保留。";
  });
}
onMounted(async () => {
  await action(async () => {
    info.value = await api.info();
    platforms.value = await api.platforms();
    await refresh();
  });
});
</script>

<template>
  <div class="app-shell">
    <aside class="sidebar">
      <a class="brand" href="#" @click.prevent="enterEnvironment('all')"
        ><span class="brand-mark"><Icon name="network" :size="25" /></span
        ><span>NetWorkbench<small>网络配置工作台</small></span></a
      >
      <div class="sidebar-nav">
        <button
          :class="{ active: page === 'workspace' }"
          @click="page = selected ? 'workspace' : 'home'"
        >
          <Icon name="network" />设备工作台
          <span>{{ devices.length }}</span></button
        ><button
          :class="{ active: page === 'settings' }"
          @click="page = 'settings'"
        >
          <Icon name="shield" />数据与帮助
        </button>
        <button :class="{ active: page === 'audit' }" @click="page = 'audit'">
          <Icon name="search" />配置检查
        </button>
      </div>
      <div class="environment-nav" aria-label="环境切换">
        <button
          :aria-pressed="environment === 'real'"
          @click="enterEnvironment('real')"
        >
          <Icon name="plug" :size="16" />真实设备 <span>{{ counts.real }}</span>
        </button>
        <button
          :aria-pressed="environment === 'sim'"
          @click="enterEnvironment('sim')"
        >
          <Icon name="box" :size="16" />模拟实验室 <span>{{ counts.sim }}</span>
        </button>
      </div>
      <div class="sidebar-section">
        <span>我的设备</span
        ><button class="icon-button" aria-label="添加设备" @click="addDevice()">
          <Icon name="plus" :size="16" />
        </button>
      </div>
      <label class="search"
        ><Icon name="search" :size="16" /><input
          v-model="search"
          aria-label="搜索设备"
          placeholder="搜索设备或分组"
      /></label>
      <nav class="device-nav">
        <button
          v-for="d in filtered"
          :key="d.id"
          :class="{ selected: selected === d.id && page === 'workspace' }"
          @click="select(d.id)"
        >
          <span class="device-glyph"
            ><Icon
              :name="devicePlatform(d) === 'comware7' ? 'route' : 'box'"
              :size="19" /></span
          ><span
            ><strong>{{ d.name }}</strong
            ><small
              >{{ d.group || "未分组" }} ·
              {{
                d.endpoints[0]?.kind === "sim"
                  ? "模拟"
                  : devicePlatform(d) === "auto"
                    ? "自动识别"
                    : devicePlatform(d)
              }}</small
            ></span
          ><i
            :class="[
              'connection-dot',
              sessions.some(
                (s) => s.deviceId === d.id && (s.connected || s.manualId),
              )
                ? 'online'
                : '',
            ]"
          ></i>
        </button>
        <p v-if="!filtered.length" class="sidebar-empty">
          {{
            members.length
              ? "没有匹配的设备"
              : environment === "real"
                ? "尚无真实设备，点击 ＋ 添加。"
                : "添加设备，开始配置工作。"
          }}
        </p>
      </nav>
      <button class="demo-link" @click="enterEnvironment('all')">
        <Icon name="arrow" :size="16" />返回环境选择
      </button>
      <div class="sidebar-footer">
        <span class="local-indicator"></span>
        <div>
          <strong>本地运行 · 数据加密</strong><small>无需云端账户</small>
        </div>
        <span class="version">v0.2</span>
      </div>
    </aside>
    <main class="main">
      <header class="topbar">
        <div class="breadcrumb">
          <button class="text-button" @click="enterEnvironment('all')">
            工作空间
          </button>
          <Icon name="chevron" :size="14" /><strong>{{
            page === "audit"
              ? "配置检查"
              : page === "settings"
                ? "数据与帮助"
                : environment === "real"
                  ? "真实设备环境"
                  : environment === "sim"
                    ? "模拟实验室"
                    : "环境选择"
          }}</strong>
        </div>
        <div class="topbar-right">
          <span class="badge neutral"
            ><span class="status-dot green"></span
            >{{ activeCount }} 个连接</span
          ><span class="profile-avatar">NE</span>
        </div>
      </header>
      <div class="main-content">
        <div v-if="error" class="notification error" role="alert">
          <Icon name="warning" /><span>{{ error }}</span
          ><button
            class="icon-button"
            aria-label="关闭错误"
            @click="error = ''"
          >
            <Icon name="close" :size="16" />
          </button>
        </div>
        <div v-if="message" class="notification" role="status">
          <Icon name="check" :size="18" /><span>{{ message }}</span
          ><button
            class="icon-button"
            aria-label="关闭提示"
            @click="message = ''"
          >
            <Icon name="close" :size="16" />
          </button>
        </div>
        <ConfigAudit v-if="page === 'audit'" />
        <template v-else-if="page === 'settings'"
          ><div class="page-heading">
            <div>
              <span class="eyebrow">WORKSPACE SETTINGS</span>
              <h1>数据与帮助</h1>
              <p>本地数据可掌控，配置历史可追溯。</p>
            </div>
          </div>
          <SettingsPanel :info="info" @changed="refresh"
        /></template>
        <template v-else-if="device"
          ><div class="page-heading">
            <div>
              <span class="eyebrow">DEVICE WORKSPACE</span>
              <h1>
                {{ device.name
                }}<span
                  :class="['badge', connected ? 'connected' : 'neutral']"
                  >{{
                    manualActive ? "手工会话" : connected ? "已连接" : "未连接"
                  }}</span
                >
              </h1>
              <p>
                {{
                  device.identity?.model ||
                  platformLabel(devicePlatform(device))
                }}<span class="separator">/</span
                >{{
                  activeEndpoint?.kind === "sim"
                    ? "本地模拟设备"
                    : activeEndpoint?.kind === "ssh"
                      ? activeEndpoint?.host
                      : activeEndpoint?.serialPort
                }}
              </p>
            </div>
            <div class="row">
              <button
                class="icon-button bordered"
                aria-label="编辑设备"
                :disabled="connected || busy || manualActive"
                @click="
                  editing = device;
                  showDevice = true;
                "
              >
                <Icon name="settings" /></button
              ><button
                v-if="connected"
                @click="disconnect"
                :disabled="operationBusy"
              >
                断开</button
              ><button
                v-if="connected"
                class="primary"
                :disabled="operationBusy"
                @click="collect"
              >
                <Icon name="refresh" :size="17" />{{
                  busy ? "处理中…" : "读取配置"
                }}</button
              ><button
                v-else-if="!manualActive"
                class="primary"
                @click="startConnection()"
                :disabled="busy || manualActive"
              >
                <Icon name="plug" :size="18" />连接设备
              </button>
            </div>
          </div>
          <div
            :class="[
              'environment-banner',
              simulation ? 'simulation' : 'production',
            ]"
          >
            <Icon :name="simulation ? 'box' : 'shield'" :size="18" /><strong>{{
              simulation
                ? "模拟实验室"
                : manualActive
                  ? "手工维护"
                  : "自动化只读"
            }}</strong
            ><span>{{
              manualActive
                ? "手工命令直接在设备上执行，请核对当前视图、影响范围与保存结果。"
                : devicePlatform(device) === "auto"
                  ? "连接后自动识别系统分支并读取配置；也可在档案中手动指定系统。"
                  : readOnly
                    ? "只读试验适配：可查看配置原文和查询结果，资源编辑、保存与清空尚未实现。"
                    : simulation
                      ? "在隔离环境演练完整工作流，验证结果不代表实机认证。"
                      : "当前无精确固件认证；可读取和审阅，自动写入、保存与清空已关闭。"
            }}</span
            ><button
              class="text-button"
              @click="enterEnvironment(simulation ? 'real' : 'sim')"
            >
              {{ simulation ? "切换到真实设备" : "切换到模拟实验室" }}
            </button>
          </div>
          <div class="tabs" role="tablist">
            <button
              v-for="t in tabs"
              :key="t.id"
              role="tab"
              :aria-selected="tab === t.id"
              :class="{ active: tab === t.id }"
              @click="tab = t.id"
            >
              <Icon :name="t.icon" :size="16" />{{ t.label
              }}<span
                v-if="t.id === 'history' && running"
                class="pulse-dot"
              ></span>
            </button>
          </div>
          <HistoryPanel
            v-if="tab === 'history'"
            :jobs="jobs"
            :snapshots="snapshots"
            :jobs-next="!!jobsNext"
            :snapshots-next="!!snapshotsNext"
            :loading="moreLoading"
            @older="loadOlder"
            @snapshot="viewSnapshot"
            @cancel="cancel"
          />
          <section
            v-else-if="tab === 'manual' && !manualActive"
            class="card empty"
          >
            <h3>基础手工终端</h3>
            <p>
              通过 SSH 或 Console 直接登录设备、输入命令；打开后独占此设备连接。
            </p>
            <button
              class="primary"
              :disabled="busy || running || queryBusy"
              @click="startConnection(true)"
            >
              打开手工终端
            </button>
          </section>
          <template v-else-if="tab === 'manual'"></template>
          <TerminalPanel
            v-else-if="tab === 'terminal' && connected"
            :commands="queryCommands"
            :output="queryOutput"
            :busy="queryBusy"
            :loading="queryLoading"
            :disabled="busy || running"
            @run="runQuery"
          />
          <div v-else-if="!snapshot" class="card empty connection-empty">
            <span class="empty-emblem"><Icon name="plug" :size="42" /></span>
            <h2>
              {{ connected ? "请重新读取配置现状" : "连接设备，获取配置现状" }}
            </h2>
            <p>
              读取身份、运行配置和启动文件，<br />建立可审阅、可恢复的变更起点。
            </p>
            <button
              class="primary"
              :disabled="operationBusy"
              @click="connected ? collect() : startConnection()"
            >
              {{ connected ? "重新读取配置" : "连接并读取设备" }}
              <Icon name="arrow" :size="16" />
            </button>
          </div>
          <template v-else
            ><div v-if="!snapshotCurrent" class="notice warning" role="status">
              当前显示历史配置，不能用于新变更。请重新读取配置；连接异常时先断开再连接。
            </div>
            <div v-if="!snapshot.complete" class="notice warning">
              采集不完整：{{
                snapshot.problems.join("；")
              }}。在问题解决前不能生成写入计划。
            </div>
            <template v-if="tab === 'overview'"
              ><div class="metrics">
                <div>
                  <span>设备系统</span
                  ><strong>{{ platformLabel(snapshot.identity.os) }}</strong
                  ><small>{{ snapshot.identity.model || "型号未识别" }}</small>
                </div>
                <div>
                  <span>接口与 VLAN</span
                  ><strong v-if="readOnly">尚未解析</strong
                  ><strong v-else
                    >{{ Object.keys(snapshot.state.interfaces).length
                    }}<small>接口</small><i>/</i
                    >{{ Object.keys(snapshot.state.vlans).length
                    }}<small>VLAN</small></strong
                  ><small>{{
                    readOnly ? "请查阅配置原文和设备查询" : "来自实际采集内容"
                  }}</small>
                </div>
                <div>
                  <span>配置采集</span
                  ><strong
                    :class="snapshot.complete ? 'teal-text' : 'danger-text'"
                    >{{ snapshot.complete ? "完整" : "不完整" }}</strong
                  ><small>{{ date(snapshot.at) }}</small>
                </div>
                <div>
                  <span>启动配置</span
                  ><strong>{{
                    snapshot.main.status === "complete"
                      ? "主配置可读"
                      : snapshot.main.status === "absent"
                        ? "无主配置"
                        : "状态未知"
                  }}</strong
                  ><small>{{ snapshot.main.path || "尚未指定启动文件" }}</small>
                </div>
              </div>
              <div class="overview-grid">
                <section class="card">
                  <div class="card-heading">
                    <div>
                      <h3>设备概况</h3>
                      <p>身份依据和备份状态</p>
                    </div>
                    <span class="badge">{{
                      snapshot.identity.mode === "standalone"
                        ? "独立运行"
                        : snapshot.identity.mode
                    }}</span>
                  </div>
                  <div class="key-value">
                    <span>系统名称</span
                    ><strong>{{ snapshot.state.sysname }}</strong
                    ><span>序列号</span
                    ><code>{{ snapshot.identity.serial || "未识别" }}</code
                    ><span>完整软件版本</span
                    ><code class="wrap">{{
                      snapshot.identity.software || "未识别"
                    }}</code
                    ><span>主启动配置</span
                    ><strong>{{
                      snapshot.main.path || snapshot.main.status
                    }}</strong
                    ><span>备用启动配置</span
                    ><strong>{{
                      snapshot.backup.path || snapshot.backup.status
                    }}</strong
                    ><span>备份范围</span
                    ><strong>配置文本 · 不包含不可导出密钥/证书</strong>
                  </div>
                  <div class="card-bottom">
                    <Icon name="shield" :size="17" /><span
                      >原始配置已加密保存，界面显示脱敏副本。</span
                    ><button class="text-button" @click="tab = 'config'">
                      查看配置 <Icon name="arrow" :size="14" />
                    </button>
                  </div>
                </section>
                <section v-if="!readOnly" class="card editor-card">
                  <div class="card-heading">
                    <div>
                      <h3>快速变更</h3>
                      <p>先预览，再执行</p>
                    </div>
                    <Icon name="edit" />
                  </div>
                  <form @submit.prevent="preview({ sysname })">
                    <label
                      >系统名称<input
                        v-model="sysname"
                        placeholder="输入新的系统名称" /></label
                    ><button
                      class="primary full-width"
                      :disabled="editingDisabled"
                    >
                      生成变更计划 <Icon name="arrow" :size="16" />
                    </button>
                  </form>
                  <div class="quick-links">
                    <button @click="tab = 'ports'">
                      <Icon name="box" /><span>配置接口与端口</span
                      ><Icon name="chevron" :size="15" /></button
                    ><button @click="tab = 'bootstrap'">
                      <Icon name="reset" /><span>清空与重新开局</span
                      ><Icon name="chevron" :size="15" /></button
                    ><button :disabled="editingDisabled" @click="preview({})">
                      <Icon name="file" /><span>审阅并保存当前配置</span
                      ><Icon name="chevron" :size="15" />
                    </button>
                  </div>
                </section>
              </div>
              <section class="card capabilities">
                <div class="card-heading">
                  <div>
                    <h3>能力与验证状态</h3>
                    <p>按操作区分实现、模拟验证和实机认证</p>
                  </div>
                  <span class="badge neutral">实机认证 0</span>
                </div>
                <div class="capability-grid">
                  <div v-for="c in session?.capabilities" :key="c.id">
                    <Icon
                      :name="c.enabled ? 'check' : 'shield'"
                      :size="16"
                    /><code>{{ c.id }}</code
                    ><span>{{
                      c.status === "simulation_verified"
                        ? "模拟可用"
                        : c.enabled
                          ? "只读"
                          : "待认证"
                    }}</span>
                  </div>
                </div>
              </section>
              <section v-if="simulation && !readOnly" class="simulation-tools">
                <div>
                  <strong>故障演练</strong
                  ><span>检查中断后的状态和恢复记录</span>
                </div>
                <select v-model="fault" aria-label="模拟故障">
                  <option value="">无故障</option>
                  <option value="command">下一条写命令失败</option>
                  <option value="save">下一次保存失败</option>
                  <option value="verify">验证阶段出现外部修改</option>
                  <option value="reboot">重启观察超时</option></select
                ><button
                  :disabled="operationBusy || !connected"
                  @click="setFault"
                >
                  设置故障
                </button>
              </section></template
            >
            <section
              v-else-if="
                readOnly &&
                ['ports', 'vlans', 'routes', 'bootstrap'].includes(tab)
              "
              class="card empty"
            >
              <h3>此系统当前仅支持只读采集</h3>
              <p>
                资源尚未解析，不能把空列表视为设备没有配置。请查看配置原文或使用设备查询。
              </p>
            </section>
            <Resources
              v-else-if="['ports', 'vlans', 'routes'].includes(tab)"
              :key="selected + snapshot.id + tab"
              :snapshot="snapshot"
              :tab="tab"
              :busy="editingDisabled"
              @plan="preview"
            />
            <section v-else-if="tab === 'config'" class="card">
              <div class="card-heading">
                <div>
                  <h3>配置原文</h3>
                  <p>
                    {{ date(snapshot.at) }} · {{ snapshot.id.slice(0, 12) }} ·
                    脱敏显示
                  </p>
                </div>
                <select v-model="configSource" aria-label="配置来源">
                  <option value="running">运行配置</option>
                  <option value="main">主启动配置</option>
                  <option value="backup">备用启动配置</option>
                </select>
              </div>
              <pre class="config-output">{{
                raw || "不存在可读配置；请查看对应启动文件的采集状态。"
              }}</pre>
            </section>
            <BootstrapPanel
              v-else-if="tab === 'bootstrap'"
              :snapshot="snapshot"
              :simulation="simulation"
              :busy="editingDisabled"
              @plan="preview"
              @reset="preview({}, 'reset')"
            />
            <div v-else class="card empty"><p>请先连接设备。</p></div>
          </template>
          <div v-if="tab !== 'manual'" class="workspace-footnote">
            <span>本地配置工作台 · {{ info.version }}</span
            ><button
              v-if="!connected && !manualActive"
              class="text-button danger-text"
              @click="remove"
              :disabled="busy"
            >
              删除此档案</button
            ><span v-else>连接与自动作业互斥 · 写入结果独立验证</span>
          </div></template
        >
        <EnvironmentHome
          v-else
          :environment="environment"
          :counts="counts"
          :busy="busy"
          :review-only="info.mode !== 'desktop'"
          @enter="enterEnvironment"
          @add="addDevice(true)"
          @seed="seed"
        />
        <ManualTerminal
          v-for="m in manualSessions"
          :key="m.info.id"
          v-show="
            page === 'workspace' &&
            tab === 'manual' &&
            selected === m.info.deviceId
          "
          :visible="
            page === 'workspace' &&
            tab === 'manual' &&
            selected === m.info.deviceId
          "
          :session="m.info"
          :platform="m.platform"
          :platforms="platforms"
          @closed="terminalClosed"
        />
      </div>
    </main>
    <DeviceDialog
      v-if="showDevice"
      :device="editing"
      :default-kind="defaultKind"
      @close="showDevice = false"
      @saved="saved"
    /><ConnectDialog
      v-if="showConnect && device"
      :device="device"
      :manual="manualConnect"
      :connected="connected"
      @close="showConnect = false"
      @connected="connectedResult"
      @terminal="terminalConnected"
      @changed="refresh"
    /><PlanDrawer
      v-if="plan"
      :key="plan.id"
      :plan="plan"
      :busy="busy"
      @close="plan = undefined"
      @execute="execute"
    />
  </div>
</template>
