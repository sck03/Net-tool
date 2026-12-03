<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { errorText } from "../../shared/api";
import {
  blankCredentials,
  type SnapshotView,
  type Intent,
  type Credentials,
} from "../../shared/types";
import SSHCompatibility from "../../shared/SSHCompatibility.vue";
import Icon from "../../shared/Icon.vue";
import type { Capability } from "../../shared/types";
import {
  implemented,
  interfaceIPv4Constraints,
} from "../../shared/capabilities";
import {
  validateIPv4Interface,
  validateIPv4Host,
} from "../../shared/validation";
const props = defineProps<{
  snapshot: SnapshotView;
  busy: boolean;
  simulation: boolean;
  capabilities: Capability[];
  preview: (intent: Intent, credential: Credentials | null) => Promise<boolean>;
}>();
const emit = defineEmits<{ reset: [] }>();
const hostname = ref("");
const iface = ref("");
const address = ref("");
const gateway = ref("");
const username = ref("");
const password = ref("");
const fingerprint = ref(props.simulation ? "SIMULATOR" : "");
const verificationPort = ref(22);
const legacySSH = ref(false);
const ssh = ref(true);
const error = ref("");
const preparing = ref(false);
let active = true;
onBeforeUnmount(() => {
  active = false;
});
const routed = computed(() =>
  Object.values(props.snapshot.state.interfaces).filter(
    (p) => p.mode === "route",
  ),
);
async function prepare() {
  if (preparing.value || props.busy) return;
  error.value = "";
  preparing.value = true;
  const draft = {
    hostname: hostname.value,
    iface: iface.value,
    address: address.value,
    gateway: gateway.value,
    username: username.value,
    password: password.value,
    fingerprint: fingerprint.value,
    verificationPort: verificationPort.value,
    legacySSH: legacySSH.value,
    ssh: ssh.value,
    snapshot: props.snapshot.id,
  };
  try {
    if (draft.address) {
      if (!draft.iface) throw new Error("请先选择管理接口");
      validateIPv4Interface(
        draft.address,
        draft.iface,
        interfaceIPv4Constraints(props.capabilities),
      );
    }
    if (draft.gateway) validateIPv4Host(draft.gateway, "默认路由下一跳");
    const intent: Intent = {};
    let credential: Credentials | null = null;
    if (draft.hostname) intent.sysname = draft.hostname;
    if (draft.iface && draft.address)
      intent.interfaces = [
        { name: draft.iface, ipv4: draft.address, enabled: true },
      ];
    if (draft.gateway)
      intent.routes = [
        { prefix: "0.0.0.0/0", nextHop: draft.gateway, delete: false },
      ];
    if (draft.ssh) {
      if (
        !draft.username ||
        !draft.password ||
        !draft.address ||
        !draft.fingerprint
      )
        throw new Error("SSH 开局需填写账户、密码、管理地址及核对后的指纹");
      if (
        !Number.isInteger(draft.verificationPort) ||
        draft.verificationPort < 1 ||
        draft.verificationPort > 65535
      )
        throw new Error("SSH 验证端口须在 1–65535 之间");
      credential = {
        ...blankCredentials(),
        username: draft.username,
        password: draft.password,
      };
      intent.ssh = {
        username: draft.username,
        secretRef: "",
        verification: {
          host: draft.address.split("/")[0]!,
          port: draft.verificationPort,
          fingerprint: draft.fingerprint,
          legacySSH: draft.legacySSH,
        },
      };
    }
    const accepted = await props.preview(intent, credential);
    if (accepted && active && props.snapshot.id === draft.snapshot)
      password.value = "";
  } catch (e) {
    error.value = errorText(e);
  } finally {
    preparing.value = false;
  }
}
</script>
<template>
  <div class="bootstrap-grid">
    <section class="card editor-card">
      <div class="card-heading">
        <div>
          <span class="eyebrow">BOOTSTRAP</span>
          <h3>新开局配置</h3>
          <p>根据当前快照生成新的配置意图</p>
        </div>
        <Icon name="network" />
      </div>
      <form @submit.prevent="prepare">
        <fieldset
          :disabled="
            busy || preparing || !implemented(capabilities, 'bootstrap.ssh')
          "
          class="form-fields"
        >
          <div class="form-grid">
            <label
              >设备系统名<input
                v-model="hostname"
                placeholder="例如 CORE-SW01" /></label
            ><label
              >管理接口<select v-model="iface">
                <option value="">不修改接口</option>
                <option v-for="p in routed" :key="p.name" :value="p.name">
                  {{ p.name }}
                </option>
              </select></label
            ><label
              >管理 IPv4 / 前缀<input
                v-model="address"
                placeholder="192.0.2.10/24" /></label
            ><label
              >默认路由下一跳（可选）<input
                v-model="gateway"
                placeholder="192.0.2.254"
            /></label>
          </div>
          <label class="checkbox"
            ><input v-model="ssh" type="checkbox" />创建 SSH
            管理账户并验证新会话</label
          >
          <div v-if="ssh" class="form-grid">
            <label
              >新 SSH 用户名<input
                v-model="username"
                autocomplete="off" /></label
            ><label
              >新密码<input
                v-model="password"
                type="password"
                autocomplete="new-password"
                placeholder="12–64 字节，不含空白/引号" /></label
            ><label class="full"
              >核对后的 SSH 主机指纹<input
                v-model="fingerprint"
                placeholder="SHA256:…"
            /></label>
            <label
              >SSH 验证端口<input
                v-model.number="verificationPort"
                type="number"
                min="1"
                max="65535"
                required
            /></label>
            <SSHCompatibility
              v-if="!simulation"
              v-model="legacySSH"
              class="full"
            />
          </div>
          <p class="notice">
            验证端口只用于建立验证连接，不会修改设备 SSH
            服务端口；需确保该端口已经可用。
          </p>
          <p class="notice">
            始终保留 Console，直至新的 SSH
            会话验证通过。密码不会进入命令预览或历史事件。模拟器不访问管理地址。
          </p>
          <p v-if="error" class="error-box">{{ error }}</p>
          <button class="primary" :disabled="busy || preparing">
            预览新开局计划 <Icon name="arrow" :size="16" />
          </button>
        </fieldset>
      </form>
    </section>
    <section class="card reset-card">
      <span class="round-icon danger-text"
        ><Icon name="reset" :size="28"
      /></span>
      <h3>清空旧配置，重新开局</h3>
      <p>清除主用和备用启动配置，拒绝保存旧运行配置，再重启并核对默认状态。</p>
      <ol class="steps-text">
        <li>完整采集并加密备份</li>
        <li>审阅目标与清空范围</li>
        <li>清除主备指针并重启</li>
        <li>识别同一硬件，验证默认状态</li>
        <li>另行预览、执行新开局计划</li>
      </ol>
      <p class="notice warning">
        需要独立运行设备与现场 Console。不会擦除固件、License
        或所有密钥；完整固件未认证时禁止执行。
      </p>
      <button
        class="danger-outline full-width"
        :disabled="
          busy ||
          preparing ||
          !implemented(capabilities, 'reset.startup') ||
          !implemented(capabilities, 'system.reboot')
        "
        @click="emit('reset')"
      >
        生成清空与重启计划
      </button>
    </section>
  </div>
</template>
