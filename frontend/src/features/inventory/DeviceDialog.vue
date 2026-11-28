<script setup lang="ts">
import { ref, onMounted } from "vue";
import { api, errorText } from "../../shared/api";
import { blankEndpoint, type Device, type Endpoint } from "../../shared/types";
import Icon from "../../shared/Icon.vue";
import SSHCompatibility from "../../shared/SSHCompatibility.vue";
import ModalFrame from "../../shared/ModalFrame.vue";
import { validateText } from "../../shared/validation";
import { matchesDeviceEdit, reconcileDeviceChange } from "./reconcileDevice";
const props = defineProps<{
  device?: Device;
  defaultKind?: Endpoint["kind"];
}>();
const simulated = props.device
  ? props.device.endpoints.every((ep) => ep.kind === "sim")
  : props.defaultKind === "sim";
const newEndpoint = () => blankEndpoint(simulated ? "sim" : "ssh");
const emit = defineEmits<{
  close: [];
  saved: [Device];
  reconciled: [id: string, device: Device | null];
}>();
const form = ref<Device>(
  props.device
    ? JSON.parse(JSON.stringify(props.device))
    : {
        id: "",
        name: "",
        group: simulated ? "模拟实验室" : "真实设备",
        platform: simulated ? "comware5" : "auto",
        endpoints: [newEndpoint()],
        protectedInterfaces: [],
        createdAt: "",
      },
);
const creationID = props.device ? "" : crypto.randomUUID().replaceAll("-", "");
const protectedNames = ref(form.value.protectedInterfaces.join(", "));
const error = ref("");
const busy = ref(false);
const detecting = ref(false);
const serialCandidates = ref<Awaited<ReturnType<typeof api.serialPorts>>>([]);
const platforms = ref<Awaited<ReturnType<typeof api.platforms>>>([]);
onMounted(async () => {
  try {
    platforms.value = await api.platforms();
  } catch (e) {
    error.value = errorText(e);
  }
});
async function save() {
  busy.value = true;
  error.value = "";
  try {
    validateText(form.value.name, 80, "设备名称");
    validateText(form.value.group, 80, "设备分组");
    form.value.protectedInterfaces = protectedNames.value
      .split(",")
      .map((v) => v.trim())
      .filter(Boolean);
    for (const endpoint of form.value.endpoints)
      endpoint.id ||= crypto.randomUUID().replaceAll("-", "");
    const intended = form.value;
    const saved = await reconcileDeviceChange(
      creationID || intended.id,
      () => api.saveDevice(intended, creationID),
      (actual) => !!creationID || matchesDeviceEdit(actual, intended),
      (id, actual) => emit("reconciled", id, actual),
    );
    emit("saved", saved);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function ports(index: number) {
  if (detecting.value) return;
  detecting.value = true;
  error.value = "";
  try {
    const ps = await api.serialPorts();
    serialCandidates.value = ps;
    if (!ps.length) error.value = "未检测到串口，请检查 USB 转串口驱动";
    else if (ps.length === 1 && form.value.endpoints[index]?.kind === "serial")
      form.value.endpoints[index]!.serialPort = ps[0]!.name;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    detecting.value = false;
  }
}
</script>
<template>
  <ModalFrame
    :locked="busy || detecting"
    labelledby="device-dialog-title"
    @close="emit('close')"
  >
    <section class="dialog">
      <header>
        <div>
          <span class="eyebrow">DEVICE INVENTORY</span>
          <h2 id="device-dialog-title">
            {{
              device
                ? "编辑设备档案"
                : simulated
                  ? "添加模拟设备"
                  : "添加真实设备"
            }}
          </h2>
        </div>
        <button
          class="icon-button"
          aria-label="关闭"
          :disabled="busy || detecting"
          @click="emit('close')"
        >
          <Icon name="close" />
        </button>
      </header>
      <form @submit.prevent="save">
        <fieldset :disabled="busy || detecting" class="form-fields">
          <div class="form-grid">
            <label
              >设备名称<input
                v-model="form.name"
                required
                placeholder="例如：办公区接入交换机" /></label
            ><label
              >分组<input
                v-model="form.group"
                placeholder="例如：总部 / 3F" /></label
            ><label
              >设备系统<select
                v-model="form.platform"
                :disabled="!!device && simulated"
              >
                <option v-if="!simulated" value="auto">自动识别（推荐）</option>
                <option v-for="p in platforms" :key="p.id" :value="p.id">
                  {{ p.label }}
                </option>
              </select></label
            ><label
              >受保护接口<input
                v-model="protectedNames"
                placeholder="上联/管理端口，使用逗号分隔"
            /></label>
          </div>
          <p v-if="!simulated" class="muted">
            连接后读取厂商、系统分支及完整版本号。也可手动指定系统；程序仍会校验实际版本，不匹配时停止采集。
          </p>
          <p v-else-if="device" class="muted">
            已有模拟场景的系统分支固定；切换分支请新建模拟设备。
          </p>
          <div class="section-heading">
            <h3>接入端点</h3>
            <button
              v-if="!simulated"
              type="button"
              class="text-button"
              @click="form.endpoints.push(newEndpoint())"
              :disabled="form.endpoints.length >= 8"
            >
              ＋ 添加端点
            </button>
          </div>
          <div v-for="(ep, i) in form.endpoints" :key="i" class="endpoint-card">
            <div class="row">
              <label class="grow"
                >连接方式<select v-model="ep.kind">
                  <option v-if="simulated" value="sim">
                    模拟设备（无需硬件）
                  </option>
                  <option v-if="!simulated" value="ssh">SSH</option>
                  <option v-if="!simulated" value="serial">Console 串口</option>
                </select></label
              ><button
                v-if="form.endpoints.length > 1"
                type="button"
                class="icon-button danger-text"
                aria-label="移除端点"
                @click="form.endpoints.splice(i, 1)"
              >
                <Icon name="trash" />
              </button>
            </div>
            <div v-if="ep.kind === 'ssh'" class="form-grid">
              <label
                >主机 / IP<input
                  v-model="ep.host"
                  required
                  placeholder="192.0.2.10" /></label
              ><label
                >端口<input
                  v-model.number="ep.port"
                  type="number"
                  min="1"
                  max="65535"
                  required
              /></label>
              <p class="muted full">
                首次连接时读取主机指纹，请与设备端可信信息核对后建立信任。
              </p>
              <SSHCompatibility
                v-model="ep.legacySSH"
                class="full"
                :disabled="busy"
              />
            </div>
            <div v-if="ep.kind === 'serial'" class="form-grid">
              <label
                >串口
                <div class="row">
                  <input v-model="ep.serialPort" required /><button
                    type="button"
                    @click="ports(i)"
                  >
                    检测
                  </button>
                </div></label
              ><label v-if="serialCandidates.length" class="full">
                检测到的串口<select v-model="ep.serialPort">
                  <option value="" disabled>请选择接入设备的串口</option>
                  <option
                    v-for="port in serialCandidates"
                    :key="port.name"
                    :value="port.name"
                  >
                    {{ port.name
                    }}{{ port.usb ? ` · USB ${port.vid}:${port.pid}` : ""
                    }}{{ port.serialNumber ? ` · ${port.serialNumber}` : "" }}
                  </option>
                </select> </label
              ><label
                >波特率<input
                  v-model.number="ep.baud"
                  type="number"
                  min="300"
                  max="921600"
                  step="1"
                  required /></label
              ><label
                >数据位<select v-model.number="ep.dataBits">
                  <option :value="8">8</option>
                  <option :value="7">7</option>
                  <option :value="6">6</option>
                  <option :value="5">5</option>
                </select></label
              ><label
                >校验<select v-model="ep.parity">
                  <option value="none">无</option>
                  <option value="even">偶校验</option>
                  <option value="odd">奇校验</option>
                </select></label
              ><label
                >停止位<select v-model.number="ep.stopBits">
                  <option :value="1">1</option>
                  <option :value="2">2</option>
                </select></label
              ><label>流控<input value="无（本版支持）" disabled /></label>
              <p class="muted full">
                请先释放其他终端占用，并将 Console
                登录到用户视图。本版遇到登录或首次修改密码提示会停止。
              </p>
            </div>
          </div>
          <p v-if="error" class="error-box" role="alert">{{ error }}</p>
          <footer>
            <button type="button" @click="emit('close')">取消</button
            ><button class="primary" :disabled="busy">
              {{ busy ? "保存中…" : "保存档案" }}
            </button>
          </footer>
        </fieldset>
      </form>
    </section>
  </ModalFrame>
</template>
