<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { api, errorText } from "../../shared/api";
import {
  blankCredentials,
  type Device,
  type SnapshotView,
  type TerminalInfo,
} from "../../shared/types";
import Icon from "../../shared/Icon.vue";
import SSHCompatibility from "../../shared/SSHCompatibility.vue";
import ModalFrame from "../../shared/ModalFrame.vue";
import { reconcileDeviceChange } from "./reconcileDevice";
const props = defineProps<{
  device: Device;
  manual?: boolean;
  connected?: boolean;
  terminalCount?: number;
  terminalLimit?: number;
}>();
const emit = defineEmits<{
  changed: [Device];
  reconciled: [id: string, device: Device | null];
  settled: [id: string];
  close: [];
  connected: [SnapshotView];
  terminal: [TerminalInfo];
}>();
const form = ref<Device>(JSON.parse(JSON.stringify(props.device)));
const endpoint = ref(form.value.endpoints[0]!.id);
const selected = computed(() =>
  form.value.endpoints.find((e) => e.id === endpoint.value)!,
);
const credentials = ref(blankCredentials());
const auth = ref("password");
const trust = ref(false);
const saveCredential = ref(false);
const candidate = ref("");
const error = ref("");
const notice = ref("");
const busy = ref(false);
const reuseCredential = computed(
  () => !!selected.value.credentialRef && !credentials.value.username.trim(),
);
watch(auth, () => {
  if (auth.value === "password") {
    credentials.value.privateKey = "";
    credentials.value.passphrase = "";
  } else credentials.value.password = "";
});
watch(endpoint, () => {
  credentials.value = blankCredentials();
  saveCredential.value = false;
  notice.value = "";
});
async function forgetCredentials() {
  if (busy.value || props.connected) return;
  busy.value = true;
  error.value = "";
  notice.value = "";
  try {
    const id = form.value.id;
    const endpointID = endpoint.value;
    form.value = await reconcileDeviceChange(
      id,
      () => api.forgetCredentials(id, endpointID),
      (actual) =>
        actual.endpoints.some(
          (ep) => ep.id === endpointID && !ep.credentialRef,
        ),
      (id, actual) => {
        emit("reconciled", id, actual);
        if (!actual) {
          emit("close");
          return;
        }
        form.value = actual;
        if (!actual.endpoints.some((ep) => ep.id === endpoint.value))
          endpoint.value = actual.endpoints[0]!.id;
      },
    );
    credentials.value = blankCredentials();
    saveCredential.value = false;
    clearProbe();
    notice.value = "已解除此端点的凭据保存，下次连接需重新输入。";
    emit("changed", form.value);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
function clearProbe() {
  candidate.value = "";
  trust.value = false;
}
watch([endpoint, () => selected.value.legacySSH], clearProbe);
async function probe() {
  busy.value = true;
  error.value = "";
  clearProbe();
  try {
    candidate.value = await api.probe(
      selected.value.host,
      selected.value.port,
      !!selected.value.legacySSH,
    );
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function connect() {
  if (busy.value) return;
  if (
    props.manual &&
    props.terminalLimit &&
    (props.terminalCount || 0) >= props.terminalLimit
  ) {
    error.value = `最多同时保留 ${props.terminalLimit} 个手工终端，请先关闭一个终端。`;
    return;
  }
  busy.value = true;
  error.value = "";
  try {
    const ep = { ...selected.value };
    const credential = reuseCredential.value
      ? blankCredentials()
      : {
          ...blankCredentials(),
          username: credentials.value.username,
          ...(auth.value === "password"
            ? { password: credentials.value.password }
            : {
                privateKey: credentials.value.privateKey,
                passphrase: credentials.value.passphrase,
              }),
        };
    if (ep.kind === "ssh") {
      if (candidate.value) {
        if (!trust.value) throw new Error("请先与可信来源核对并确认指纹");
        ep.fingerprint = candidate.value;
      }
      if (!ep.fingerprint) throw new Error("请先读取并核对主机指纹");
      if (!props.manual) {
        form.value = await api.saveConnection(
          form.value.id,
          ep.id,
          ep.fingerprint,
          !!ep.legacySSH,
          saveCredential.value && !reuseCredential.value ? credential : null,
        );
        emit("changed", form.value);
      }
    }
    if (props.manual) {
      const result = await api.openTerminal(
        form.value.id,
        ep.id,
        credential,
        ep.kind === "ssh"
          ? {
              fingerprint: ep.fingerprint,
              legacySSH: !!ep.legacySSH,
              saveCredentials: saveCredential.value && !reuseCredential.value,
            }
          : null,
      );
      emit("terminal", result);
    } else {
      const result = await api.connect(form.value.id, ep.id, credential);
      emit("connected", result);
    }
    credentials.value = blankCredentials();
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
    emit("settled", form.value.id);
  }
}
</script>
<template>
  <ModalFrame :locked="busy" labelledby="connect-title" @close="emit('close')">
    <section class="dialog narrow">
      <header>
        <div>
          <span class="eyebrow">CONNECT</span>
          <h2 id="connect-title">
            {{ manual ? "手工终端" : "连接" }} {{ form.name }}
          </h2>
        </div>
        <button
          class="icon-button"
          aria-label="关闭"
          :disabled="busy"
          @click="emit('close')"
        >
          <Icon name="close" />
        </button>
      </header>
      <form @submit.prevent="connect">
        <fieldset :disabled="busy" class="form-fields">
          <p v-if="manual" class="notice warning">
            手工终端可直接修改设备，输入立即发送。打开时接管设备连接，旧计划失效；退出后请重新连接并采集。手工操作不会自动验证或保存。
          </p>
          <p v-if="manual && terminalLimit" class="notice" role="status">
            手工终端 {{ terminalCount || 0 }} /
            {{ terminalLimit }}；达到上限后请先关闭一个终端。
          </p>
          <label
            >接入端点<select v-model="endpoint" :disabled="busy">
              <option v-for="ep in form.endpoints" :key="ep.id" :value="ep.id">
                {{
                  ep.kind === "sim"
                    ? "模拟设备"
                    : ep.kind === "ssh"
                      ? `SSH · ${ep.host}:${ep.port}`
                      : `Console · ${ep.serialPort}`
                }}
              </option>
            </select></label
          >
          <div v-if="selected.kind === 'ssh'" class="stack">
            <SSHCompatibility v-model="selected.legacySSH" :disabled="busy" />
            <div class="notice">
              <div class="row">
                <strong>SSH 主机指纹</strong
                ><button
                  type="button"
                  class="text-button"
                  @click="probe"
                  :disabled="busy"
                >
                  读取指纹
                </button>
              </div>
              <code class="wrap">{{
                candidate || selected.fingerprint || "尚未建立信任"
              }}</code
              ><label v-if="candidate" class="checkbox"
                ><input
                  v-model="trust"
                  type="checkbox"
                />我已通过设备端或可信渠道核对该指纹</label
              >
            </div>
            <label
              >用户名<input
                v-model="credentials.username"
                :required="!selected.credentialRef"
                autocomplete="username" /></label
            ><label
              >认证方式<select v-model="auth" :disabled="reuseCredential">
                <option value="password">密码</option>
                <option value="key">私钥</option>
              </select></label
            ><label v-if="auth === 'password'"
              >密码<input
                v-model="credentials.password"
                type="password"
                autocomplete="current-password" /></label
            ><template v-else
              ><label
                >私钥内容<textarea
                  v-model="credentials.privateKey"
                  rows="5"
                  placeholder="粘贴 PEM / OpenSSH 私钥，不会写入明文文件"
                ></textarea></label
              ><label
                >私钥口令<input
                  v-model="credentials.passphrase"
                  type="password" /></label></template
            ><label class="checkbox"
              ><input
                v-model="saveCredential"
                type="checkbox"
                :disabled="reuseCredential"
              />使用当前 Windows 用户加密保存凭据</label
            >
            <p v-if="selected.credentialRef" class="muted">
              留空用户名使用已保存凭据；填写用户名后可更新认证信息。
            </p>
            <button
              v-if="selected.credentialRef"
              type="button"
              class="text-button danger-text"
              :disabled="busy || connected"
              @click="forgetCredentials"
            >
              忘记此端点凭据
            </button>
            <p v-if="selected.credentialRef && connected" class="muted">
              请先断开连接，再忘记凭据。
            </p>
          </div>
          <p v-else class="notice">
            {{
              selected.kind === "sim"
                ? "模拟器在本机运行，可完整演练配置、失败恢复和重新开局。"
                : manual
                  ? "关闭其他占用此串口的程序；可在终端内完成登录和首次交互。"
                  : "请确保 Console 已登录到设备用户视图，关闭其他占用此串口的程序。"
            }}
          </p>
          <p v-if="error" class="error-box" role="alert">{{ error }}</p>
          <p v-if="notice" class="notice" role="status">{{ notice }}</p>
          <footer>
            <button type="button" :disabled="busy" @click="emit('close')">
              取消</button
            ><button
              class="primary"
              :disabled="
                busy ||
                (manual &&
                  !!terminalLimit &&
                  (terminalCount || 0) >= terminalLimit)
              "
            >
              {{ busy ? "正在连接…" : manual ? "打开手工终端" : "连接并读取" }}
            </button>
          </footer>
        </fieldset>
      </form>
    </section>
  </ModalFrame>
</template>
