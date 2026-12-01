<script setup lang="ts">
import { computed, ref, shallowRef, watch } from "vue";
import { api, errorText } from "../../shared/api";
import type { AuditDevice, AuditReport } from "../../shared/types";
import ResourcePager from "../../shared/ResourcePager.vue";
import { useResourcePage } from "../../shared/useResourcePage";
import DHCPRanges from "./DHCPRanges.vue";

const devices = ref<AuditDevice[]>([
  { name: "设备 1", platform: "comware5", model: "", config: "" },
]);
const reserved = ref("");
const report = shallowRef<AuditReport>();
const { page: addressPage, visible: addresses } = useResourcePage(
  computed(() => report.value?.addresses || []),
);
const { page: findingPage, visible: findings } = useResourcePage(
  computed(() => report.value?.findings || []),
);
const error = ref("");
const busy = ref(false);
let revision = 0;
watch(
  [devices, reserved],
  () => {
    revision++;
    report.value = undefined;
    error.value = "";
  },
  { deep: true, flush: "sync" },
);
const warnings = computed(
  () =>
    report.value?.findings.filter((f) => f.severity === "warning").length || 0,
);
function add() {
  let n = devices.value.length + 1;
  while (devices.value.some((d) => d.name === `设备 ${n}`)) n++;
  devices.value.push({
    name: `设备 ${n}`,
    platform: "comware5",
    model: "",
    config: "",
  });
}
async function load(event: Event, device: AuditDevice) {
  const element = event.target as HTMLInputElement;
  const file = element.files?.[0];
  element.value = "";
  if (!file) return;
  report.value = undefined;
  error.value = "";
  if (file.size > 512 * 1024) {
    error.value = "每份配置最多 512 KiB";
    return;
  }
  const before = revision;
  busy.value = true;
  try {
    const text = await file.text();
    if (text.includes("\ufffd"))
      throw new Error("无法以 UTF-8 读取，请先将配置另存为 UTF-8 文本。");
    if (revision === before && devices.value.includes(device))
      device.config = text;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function review() {
  const before = revision;
  busy.value = true;
  error.value = "";
  report.value = undefined;
  try {
    const result = await api.reviewConfigs({
      devices: devices.value.map((d) => ({ ...d })),
      reserved: reserved.value.split(/[\s,，]+/).filter(Boolean),
    });
    if (before === revision) report.value = result;
  } catch (e) {
    if (before === revision) error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
function download() {
  if (!report.value) return;
  const url = URL.createObjectURL(
    new Blob([JSON.stringify(report.value, null, 2)], {
      type: "application/json;charset=utf-8",
    }),
  );
  const link = document.createElement("a");
  link.href = url;
  link.download = "configuration-review.json";
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
</script>

<template>
  <div class="config-audit">
    <div class="page-heading">
      <div>
        <span class="eyebrow">CONFIGURATION REVIEW</span>
        <h1>配置检查</h1>
        <p>离线检查多设备地址、DHCP、静态路由、NAT 回程与系统版本差异。</p>
      </div>
    </div>
    <section class="card editor-card">
      <p>
        当前规则支持 H3C Comware
        5/7。按实际系统选择分支；型号可选，用于限定型号专属规则。配置只在本机内存中处理，不写入历史。离开页面会清空输入。
      </p>
      <fieldset
        v-for="(device, index) in devices"
        :key="index"
        :disabled="busy"
        class="audit-device"
      >
        <legend>配置 {{ index + 1 }}</legend>
        <div class="audit-fields">
          <label
            >设备名称<input
              v-model="device.name"
              :aria-label="`设备名称 ${index + 1}`"
              maxlength="50"
          /></label>
          <label
            >系统分支<select
              v-model="device.platform"
              :aria-label="`系统分支 ${index + 1}`"
            >
              <option value="comware5">H3C Comware 5</option>
              <option value="comware7">H3C Comware 7</option>
            </select></label
          >
          <label
            >实际型号（可选）<input
              v-model="device.model"
              :aria-label="`实际型号 ${index + 1}`"
              placeholder="按铭牌或版本输出填写"
              maxlength="100"
          /></label>
        </div>
        <label
          >配置文本<textarea
            v-model="device.config"
            :aria-label="`配置文本 ${index + 1}`"
            rows="7"
            spellcheck="false"
            placeholder="粘贴 display current-configuration 输出或现有配置草案"
          />
        </label>
        <div class="row">
          <label class="file-picker"
            >导入 UTF-8 文本<input
              type="file"
              accept=".txt,.cfg,.conf,.md"
              :aria-label="`导入配置 ${index + 1}`"
              @change="load($event, device)" /></label
          ><button v-if="devices.length > 1" @click="devices.splice(index, 1)">
            移除此配置
          </button>
        </div>
      </fieldset>
      <button :disabled="busy || devices.length >= 16" @click="add">
        添加设备配置
      </button>
      <label class="reserved"
        >拟新增静态 IPv4 地址（可选，空格或逗号分隔）<input
          v-model="reserved"
          :disabled="busy"
          aria-label="拟新增静态 IPv4 地址"
          placeholder="检查服务器、打印机或管理地址是否落入 DHCP 范围"
      /></label>
      <div class="row">
        <button
          class="primary"
          :disabled="
            busy || devices.some((d) => !d.config.trim() || !d.name.trim())
          "
          @click="review"
        >
          {{ busy ? "处理中…" : "检查配置" }}</button
        ><button
          :disabled="busy"
          @click="
            devices = [
              { name: '设备 1', platform: 'comware5', model: '', config: '' },
            ];
            reserved = '';
          "
        >
          清空输入
        </button>
      </div>
      <p v-if="error" role="alert" class="audit-error">{{ error }}</p>
    </section>
    <section v-if="report" class="card editor-card" aria-label="检查结果">
      <div class="card-heading">
        <h2>检查结果 · {{ warnings }} 项待核实</h2>
        <button @click="download">导出报告</button>
      </div>
      <p>
        结果是风险线索，不是部署许可或全量配置验证。报告包含地址和设备名称，请按内部网络资料保管。
      </p>
      <div v-if="report.addresses.length" class="audit-table">
        <table>
          <thead>
            <tr>
              <th>设备</th>
              <th>接口</th>
              <th>地址 / 前缀</th>
              <th>实际网段</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(item, index) in addresses" :key="index">
              <td>{{ item.device }}</td>
              <td>{{ item.interface }}</td>
              <td>{{ item.address }}</td>
              <td>{{ item.network }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <ResourcePager
        v-model="addressPage"
        :total="report.addresses.length"
        :page-size="50"
      />
      <DHCPRanges :items="report.dhcp" />
      <article
        v-for="(finding, index) in findings"
        :key="index"
        class="audit-finding"
        :class="finding.severity"
      >
        <strong
          >{{ finding.device }} ·
          {{ finding.severity === "warning" ? "待核实" : "说明" }}</strong
        >
        <p>{{ finding.message }}</p>
      </article>
      <ResourcePager
        v-model="findingPage"
        :total="report.findings.length"
        :page-size="50"
      />
      <details>
        <summary>检查范围与限制</summary>
        <ul>
          <li v-for="text in report.limitations" :key="text">{{ text }}</li>
        </ul>
      </details>
    </section>
  </div>
</template>

<style scoped>
.config-audit {
  max-width: 1200px;
}
.config-audit > .card {
  margin-bottom: 20px;
}
.audit-device {
  border: 1px solid var(--border, #dfe4eb);
  border-radius: 10px;
  padding: 18px;
  margin: 18px 0;
  min-width: 0;
}
.audit-device legend {
  padding: 0 8px;
  font-weight: 600;
}
.audit-fields {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  margin-bottom: 14px;
}
.audit-device textarea {
  width: 100%;
  font-family: Consolas, monospace;
  resize: vertical;
}
.file-picker {
  display: flex;
  gap: 10px;
  align-items: center;
}
.reserved {
  display: block;
  margin: 20px 0;
}
.audit-table {
  overflow-x: auto;
  margin: 18px 0;
}
.audit-table table {
  width: 100%;
  text-align: left;
  border-collapse: collapse;
}
.audit-table td,
.audit-table th {
  padding: 10px;
  border-bottom: 1px solid #e5e9f0;
}
.audit-finding {
  border-left: 3px solid #5c7da5;
  padding: 12px 16px;
  margin: 14px 0;
  background: #f5f8fc;
  overflow-wrap: anywhere;
}
.audit-finding.warning {
  border-color: #b77b1e;
  background: #fff9ef;
}
.audit-finding p {
  margin: 8px 0 0;
}
.audit-error {
  color: #ad2e35;
}
@media (max-width: 1000px) {
  .audit-fields {
    grid-template-columns: 1fr;
  }
}
</style>
