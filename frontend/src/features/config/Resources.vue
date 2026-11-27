<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { SnapshotView, Intent, InterfaceChange } from "../../shared/types";
import Icon from "../../shared/Icon.vue";
import ResourcePager from "../../shared/ResourcePager.vue";
import { validateText, utf8Length } from "../../shared/validation";
const props = defineProps<{
  snapshot: SnapshotView;
  tab: string;
  busy: boolean;
  batch?: boolean;
}>();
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
const vlanID = ref(20);
const vlanName = ref("");
const resetVLANName = ref(false);
const prefix = ref("0.0.0.0/0");
const nextHop = ref("");
const error = ref("");
const portNames = new Intl.Collator(undefined, { numeric: true });
const ports = computed(() =>
  Object.values(props.snapshot.state.interfaces).sort((a, b) =>
    portNames.compare(a.name, b.name),
  ),
);
const port = computed(() => ports.value.find((p) => p.name === selected.value));
const vlanEntries = computed(() => Object.entries(props.snapshot.state.vlans));
const page = ref(1);
const pageSize = 50;
const offset = computed(() => (page.value - 1) * pageSize);
const visiblePorts = computed(() =>
  ports.value.slice(offset.value, offset.value + pageSize),
);
const visibleVLANs = computed(() =>
  vlanEntries.value.slice(offset.value, offset.value + pageSize),
);
const visibleRoutes = computed(() =>
  props.snapshot.state.routes.slice(offset.value, offset.value + pageSize),
);
watch(
  () => [props.snapshot.id, props.tab],
  () => {
    page.value = 1;
  },
);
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
    validateText(description.value, 80, "端口描述");
    const change: InterfaceChange = { name: p.name };
    if (description.value !== p.description)
      change.description = description.value;
    if (enabled.value !== p.enabled) change.enabled = enabled.value;
    if (mode.value !== p.mode) change.mode = mode.value;
    if (mode.value === "access" && access.value !== p.accessVlan)
      change.accessVlan = access.value;
    if (mode.value === "trunk") {
      if (pvid.value !== p.pvid) change.pvid = pvid.value;
      change.addVlans = vlans(add.value);
      change.removeVlans = vlans(remove.value);
    }
    if (ipv4.value !== p.ipv4) change.ipv4 = ipv4.value;
    emit("plan", { interfaces: [change] });
  } catch (e) {
    error.value = String(e);
  }
}
</script>
<template>
  <div v-if="tab === 'ports'" class="resource-layout">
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
          <label
            >端口描述<input
              v-model="description"
              aria-label="端口描述"
              placeholder="端口用途"
            /><small
              :class="utf8Length(description) > 80 ? 'danger-text' : 'muted'"
              >{{ utf8Length(description) }} / 80 字节（UTF-8）</small
            ></label
          ><label class="checkbox"
            ><input v-model="enabled" type="checkbox" />管理状态：启用</label
          ><template v-if="port.mode !== 'route'"
            ><label
              >端口模式<select v-model="mode">
                <option value="access">Access</option>
                <option value="trunk">Trunk</option>
              </select></label
            ><label v-if="mode === 'access'"
              >Access VLAN<input
                v-model.number="access"
                type="number"
                min="1"
                max="4094" /></label
            ><template v-if="mode === 'trunk'"
              ><label
                >PVID<input
                  v-model.number="pvid"
                  type="number"
                  min="1"
                  max="4094" /></label
              ><label
                >添加允许 VLAN<input
                  v-model="add"
                  placeholder="例如 20, 30" /></label
              ><label
                >移除允许 VLAN<input
                  v-model="remove"
                  placeholder="只移除显式填写的 VLAN"
              /></label>
              <p class="muted">
                当前允许：{{ port.allowed.join(", ") }}
              </p></template
            ></template
          ><label v-else
            >IPv4 地址 / 前缀<input
              v-model="ipv4"
              placeholder="192.0.2.1/24；清空表示删除"
          /></label>
          <p v-if="port.unknown.length" class="notice warning">
            此接口含未建模配置，二三层属性变更受到限制。
          </p>
          <p v-if="port.protected" class="notice warning">
            这是受保护接口，普通变更已禁用。
          </p>
          <p v-if="error" class="error-box">{{ error }}</p>
          <button class="primary full-width" :disabled="busy || port.protected">
            {{ batch ? "加入变更草稿" : "预览接口变更" }}
            <Icon name="arrow" :size="16" />
          </button></form
      ></template>
      <div v-else class="empty compact">
        <Icon name="box" :size="36" />
        <h3>选择一个接口</h3>
        <p>配置以采集结果为依据。<br />链路状态与管理启停分别解释。</p>
      </div>
    </section>
  </div>
  <div v-else-if="tab === 'vlans'" class="resource-layout">
    <section class="card">
      <div class="card-heading">
        <h3>VLAN 列表</h3>
        <span class="badge"
          >{{ Object.keys(snapshot.state.vlans).length }} 个 VLAN</span
        >
      </div>
      <table>
        <thead>
          <tr>
            <th>VLAN ID</th>
            <th>名称</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="[id, name] in visibleVLANs" :key="id">
            <td class="mono">{{ id }}</td>
            <td>{{ name || "默认名称" }}</td>
            <td>
              <button
                class="text-button danger-text"
                :disabled="Number(id) === 1 || busy"
                @click="
                  emit('plan', { vlans: [{ id: Number(id), delete: true }] })
                "
              >
                {{ batch ? "加入删除草稿" : "预览删除" }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <ResourcePager
        v-model="page"
        :total="vlanEntries.length"
        :page-size="pageSize"
      />
    </section>
    <section class="card editor-card">
      <div class="card-heading">
        <h3>创建或修改 VLAN</h3>
        <Icon name="plus" />
      </div>
      <form
        @submit.prevent="
          emit('plan', {
            vlans: [
              {
                id: vlanID,
                name: resetVLANName ? '' : vlanName || undefined,
                delete: false,
              },
            ],
          })
        "
      >
        <label
          >VLAN ID<input
            v-model.number="vlanID"
            type="number"
            min="1"
            max="4094"
            required /></label
        ><label
          >名称（可选）<input
            v-model="vlanName"
            :disabled="resetVLANName"
            placeholder="OFFICE"
        /></label>
        <label class="checkbox"
          ><input v-model="resetVLANName" type="checkbox" />恢复 VLAN
          缺省名称</label
        >
        <p class="muted">
          名称留空保留现值；勾选后恢复缺省名称。删除前检查接口引用和未知依赖。
        </p>
        <button class="primary full-width" :disabled="busy">
          {{ batch ? "加入变更草稿" : "生成变更计划" }}
        </button>
      </form>
    </section>
  </div>
  <div v-else class="resource-layout">
    <section class="card">
      <div class="card-heading">
        <h3>IPv4 静态路由</h3>
        <span class="badge">{{ snapshot.state.routes.length }} 条</span>
      </div>
      <table>
        <thead>
          <tr>
            <th>目的网络</th>
            <th>下一跳</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in visibleRoutes" :key="r.prefix + r.nextHop">
            <td class="mono">{{ r.prefix }}</td>
            <td class="mono">{{ r.nextHop }}</td>
            <td>
              <button
                class="text-button danger-text"
                :disabled="busy"
                @click="emit('plan', { routes: [{ ...r, delete: true }] })"
              >
                {{ batch ? "加入删除草稿" : "预览删除" }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <ResourcePager
        v-model="page"
        :total="snapshot.state.routes.length"
        :page-size="pageSize"
      />
      <p v-if="!snapshot.state.routes.length" class="empty-line">
        没有已识别的简单 IPv4 静态路由
      </p>
    </section>
    <section class="card editor-card">
      <div class="card-heading">
        <h3>添加静态路由</h3>
        <Icon name="route" />
      </div>
      <form
        @submit.prevent="
          emit('plan', { routes: [{ prefix, nextHop, delete: false }] })
        "
      >
        <label
          >目的网络 / 前缀<input
            v-model="prefix"
            required
            placeholder="10.20.0.0/16" /></label
        ><label
          >下一跳 IPv4<input
            v-model="nextHop"
            required
            placeholder="192.0.2.254"
        /></label>
        <p class="muted">
          仅管理明确选择的路由；IPv6、VRF、跟踪和多参数路由保留在原配置中。
        </p>
        <button class="primary full-width" :disabled="busy">
          {{ batch ? "加入变更草稿" : "生成变更计划" }}
        </button>
      </form>
    </section>
  </div>
</template>
