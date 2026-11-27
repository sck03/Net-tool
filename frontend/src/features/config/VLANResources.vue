<script setup lang="ts">
import { computed, ref } from "vue";
import Icon from "../../shared/Icon.vue";
import ResourcePager from "../../shared/ResourcePager.vue";
import { useResourcePage } from "../../shared/useResourcePage";
import { implemented } from "../../shared/capabilities";
import type { ResourceProps } from "./resourceTypes";
import type { Intent } from "../../shared/types";
const props = defineProps<ResourceProps>();
const emit = defineEmits<{ plan: [Intent] }>();
const vlanID = ref(20);
const vlanName = ref("");
const resetVLANName = ref(false);
const vlanEntries = computed(() => Object.entries(props.snapshot.state.vlans));
const { page, pageSize, visible: visibleVLANs } = useResourcePage(vlanEntries);
</script>
<template>
  <div class="resource-layout">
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
                :disabled="
                  Number(id) === 1 ||
                  busy ||
                  !implemented(capabilities, 'vlan.delete')
                "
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
        <fieldset
          class="form-fields"
          :disabled="busy || !implemented(capabilities, 'vlan.ensure')"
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
        </fieldset>
      </form>
    </section>
  </div>
</template>
