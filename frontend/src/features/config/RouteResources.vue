<script setup lang="ts">
import { computed, ref } from "vue";
import Icon from "../../shared/Icon.vue";
import ResourcePager from "../../shared/ResourcePager.vue";
import { useResourcePage } from "../../shared/useResourcePage";
import { implemented } from "../../shared/capabilities";
import type { ResourceProps } from "./resourceTypes";
import type { Intent } from "../../shared/types";
import { validateIPv4Route } from "../../shared/validation";
import { errorText } from "../../shared/api";
const props = defineProps<ResourceProps>();
const emit = defineEmits<{ plan: [Intent] }>();
const prefix = ref("0.0.0.0/0");
const nextHop = ref("");
const error = ref("");
function planRoute() {
  error.value = "";
  try {
    validateIPv4Route(prefix.value, nextHop.value);
    emit("plan", {
      routes: [{ prefix: prefix.value, nextHop: nextHop.value, delete: false }],
    });
  } catch (e) {
    error.value = errorText(e);
  }
}
const routes = computed(() => props.snapshot.state.routes);
const { page, pageSize, visible: visibleRoutes } = useResourcePage(routes);
</script>
<template>
  <div class="resource-layout">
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
                :disabled="
                  busy || !implemented(capabilities, 'route.static.ipv4')
                "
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
      <form @submit.prevent="planRoute">
        <fieldset
          class="form-fields"
          :disabled="busy || !implemented(capabilities, 'route.static.ipv4')"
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
          <p v-if="error" class="error-box" role="alert">{{ error }}</p>
          <button
            class="primary full-width"
            :disabled="busy || !implemented(capabilities, 'route.static.ipv4')"
          >
            {{ batch ? "加入变更草稿" : "生成变更计划" }}
          </button>
        </fieldset>
      </form>
    </section>
  </div>
</template>
