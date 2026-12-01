<script setup lang="ts">
import { computed } from "vue";
import type { AuditDHCPRange } from "../../shared/types";
import ResourcePager from "../../shared/ResourcePager.vue";
import { useResourcePage } from "../../shared/useResourcePage";

const props = defineProps<{ items: AuditDHCPRange[] }>();
const { page, pageSize, visible } = useResourcePage(
  computed(() => props.items),
);
const labels: Record<string, string> = {
  network: "网段范围",
  public: "公共地址段",
  class: "用户类地址段",
  static: "静态绑定地址",
  excluded: "排除项",
  unparsed: "范围未完整解析",
};
</script>

<template>
  <section v-if="items.length" aria-label="DHCP 地址范围">
    <h3>DHCP 地址范围 · {{ items.length }} 项</h3>
    <p class="muted">
      以下是配置摘要，未扣除排除项或现有租约，不代表可用地址数量。静态绑定仅显示地址，客户端归属需另外核实。
    </p>
    <div class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>设备 / 地址池</th>
            <th>类型 / 用户类</th>
            <th>网段</th>
            <th>起始地址</th>
            <th>结束地址</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, index) in visible" :key="index">
            <td>{{ item.device }} / {{ item.pool || "全局" }}</td>
            <td>
              {{ labels[item.kind] || item.kind
              }}<span v-if="item.class"> · {{ item.class }}</span>
            </td>
            <td>{{ item.network || "—" }}</td>
            <td>{{ item.start || "—" }}</td>
            <td>{{ item.end || "—" }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <ResourcePager v-model="page" :total="items.length" :page-size="pageSize" />
  </section>
</template>
