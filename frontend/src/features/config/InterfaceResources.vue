<script setup lang="ts">
import { computed, ref, watch } from "vue";
import Icon from "../../shared/Icon.vue";
import ResourcePager from "../../shared/ResourcePager.vue";
import { useResourcePage } from "../../shared/useResourcePage";
import {
  implemented,
  interfaceIPv4Constraints,
} from "../../shared/capabilities";
import type { ResourceProps } from "./resourceTypes";
import type { Intent, InterfaceChange } from "../../shared/types";
import {
  validateText,
  validateIPv4Interface,
  utf8Length,
} from "../../shared/validation";
const props = defineProps<ResourceProps>();
const emit = defineEmits<{ plan: [Intent] }>();
const selected = ref("");
const description = ref("");
const enabled = ref(true);
const mode = ref("access");
const access = ref(1);
const pvid = ref(1);
const add = ref("");
const remove = ref("");
const ipv4 = ref("");
const error = ref("");
const portNames = new Intl.Collator(undefined, { numeric: true });
const ports = computed(() =>
  Object.values(props.snapshot.state.interfaces).sort((a, b) =>
    portNames.compare(a.name, b.name),
  ),
);
const port = computed(() => ports.value.find((p) => p.name === selected.value));
const { page, pageSize, visible: visiblePorts } = useResourcePage(ports);
watch(
  () => [props.snapshot.id, selected.value],
  () => {
    const p = port.value;
    if (p) {
      description.value = p.description;
      enabled.value = p.enabled;
      mode.value = p.mode;
      access.value = p.accessVlan;
      pvid.value = p.pvid;
      ipv4.value = p.ipv4;
      add.value = "";
      remove.value = "";
    }
  },
  { immediate: true },
);
watch(mode, (value) => {
  const p = port.value;
  if (!p) return;
  access.value = value === p.mode ? p.accessVlan : 1;
  pvid.value = value === p.mode ? p.pvid : 1;
  add.value = "";
  remove.value = "";
});
function vlans(v: string) {
  if (!v.trim()) return [];
  const items = v
    .trim()
    .split(/[,\s]+/)
    .map(Number);
  if (items.some((n) => !Number.isInteger(n) || n < 1 || n > 4094))
    throw new Error("VLAN 使用逗号分隔，范围 1–4094");
  return items;
}
function planPort() {
  const p = port.value;
  if (!p) return;
  error.value = "";
  try {
    const change: InterfaceChange = { name: p.name };
    if (description.value !== p.description) {
      validateText(description.value, 80, "端口描述");
      // Match the backend's Unicode whitespace rule; leading spaces are data.
      change.description = description.value.replace(/\p{White_Space}+$/u, "");
    }
    if (enabled.value !== p.enabled) change.enabled = enabled.value;
    if (mode.value !== p.mode) change.mode = mode.value;
    if (
      mode.value === "access" &&
      (mode.value !== p.mode || access.value !== p.accessVlan)
    )
      change.accessVlan = access.value;
    if (mode.value === "trunk") {
      if (mode.value !== p.mode || pvid.value !== p.pvid)
        change.pvid = pvid.value;
      change.addVlans = vlans(add.value);
      change.removeVlans = vlans(remove.value);
    }
    if (ipv4.value !== p.ipv4) {
      if (ipv4.value)
        validateIPv4Interface(
          ipv4.value,
          p.name,
          interfaceIPv4Constraints(props.capabilities),
        );
      change.ipv4 = ipv4.value;
    }
    emit("plan", { interfaces: [change] });
  } catch (e) {
    error.value = String(e);
  }
}
</script>
<template>
  <div class="resource-layout">
    <section class="card">
      <div class="card-heading">
        <div>
          <h3>接口</h3>
          <p>选择接口，按字段修改受支持配置</p>
        </div>
        <span class="badge">{{ ports.length }} 个接口</span>
      </div>
      <div class="table-scroll">
        <table>
          <thead>
            <tr>
              <th>接口</th>
              <th>管理状态</th>
              <th>模式 / VLAN</th>
              <th>描述</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="p in visiblePorts"
              :key="p.name"
              :class="{ selected: selected === p.name }"
              @click="selected = p.name"
            >
              <td>
                <button class="text-button mono" @click="selected = p.name">
                  {{ p.name }}</button
                ><span v-if="p.protected" class="mini-tag">受保护</span>
              </td>
              <td>
                <span
                  :class="['status-dot', p.enabled ? 'green' : 'gray']"
                ></span
                >{{ p.enabled ? "启用" : "关闭" }}
              </td>
              <td>
                {{ p.mode }}
                <span class="muted">{{
                  p.mode === "access"
                    ? p.accessVlan
                    : p.mode === "trunk"
                      ? `PVID ${p.pvid}`
                      : p.ipv4 || "无地址"
                }}</span>
              </td>
              <td>{{ p.description || "—" }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <ResourcePager
        v-model="page"
        :total="ports.length"
        :page-size="pageSize"
      />
    </section>
    <section class="card editor-card">
      <template v-if="port"
        ><div class="card-heading">
          <h3>{{ port.name }}</h3>
          <Icon name="edit" />
        </div>
        <form @submit.prevent="planPort">
          <fieldset class="form-fields" :disabled="busy || port.protected">
            <label
              >端口描述<input
                v-model="description"
                :disabled="!implemented(capabilities, 'interface.description')"
                aria-label="端口描述"
                placeholder="端口用途"
              /><small
                :class="utf8Length(description) > 80 ? 'danger-text' : 'muted'"
                >{{ utf8Length(description) }} / 80
                字节（UTF-8）；末尾空白会移除，纯空白表示清除</small
              ></label
            ><label class="checkbox"
              ><input
                v-model="enabled"
                :disabled="!implemented(capabilities, 'interface.admin_state')"
                type="checkbox"
              />管理状态：启用</label
            ><template v-if="port.mode !== 'route'"
              ><label
                >端口模式<select
                  v-model="mode"
                  :disabled="
                    !!port.structuralEditReason ||
                    !implemented(capabilities, 'switchport.access') ||
                    !implemented(capabilities, 'switchport.trunk')
                  "
                >
                  <option value="access">Access</option>
                  <option value="trunk">Trunk</option>
                </select></label
              ><label v-if="mode === 'access'"
                >Access VLAN<input
                  v-model.number="access"
                  :disabled="
                    !!port.structuralEditReason ||
                    !implemented(capabilities, 'switchport.access')
                  "
                  type="number"
                  min="1"
                  max="4094" /></label
              ><template v-if="mode === 'trunk'"
                ><label
                  >PVID<input
                    v-model.number="pvid"
                    :disabled="
                      !!port.structuralEditReason ||
                      !implemented(capabilities, 'switchport.trunk')
                    "
                    type="number"
                    min="1"
                    max="4094" /></label
                ><label
                  >添加允许 VLAN<input
                    v-model="add"
                    :disabled="
                      !!port.structuralEditReason ||
                      !implemented(capabilities, 'switchport.trunk')
                    "
                    placeholder="例如 20, 30" /></label
                ><label
                  >移除允许 VLAN<input
                    v-model="remove"
                    :disabled="
                      !!port.structuralEditReason ||
                      !implemented(capabilities, 'switchport.trunk')
                    "
                    placeholder="只移除显式填写的 VLAN"
                /></label>
                <p class="muted">
                  当前允许：{{ port.allowed.join(", ") }}
                </p></template
              ></template
            ><label v-else
              >IPv4 地址 / 前缀<input
                v-model="ipv4"
                :disabled="
                  !!port.structuralEditReason ||
                  !implemented(capabilities, 'interface.ipv4')
                "
                placeholder="192.0.2.1/24；清空表示删除"
            /></label>
            <p v-if="port.structuralEditReason" class="notice warning">
              {{ port.structuralEditReason }}
            </p>
            <p v-if="error" class="error-box">{{ error }}</p>
            <button
              class="primary full-width"
              :disabled="busy || port.protected"
            >
              {{ batch ? "加入变更草稿" : "预览接口变更" }}
              <Icon name="arrow" :size="16" />
            </button>
          </fieldset></form
      ></template>
      <div v-else class="empty compact">
        <Icon name="box" :size="36" />
        <h3>选择一个接口</h3>
        <p>配置以采集结果为依据。<br />链路状态与管理启停分别解释。</p>
      </div>
    </section>
  </div>
</template>
