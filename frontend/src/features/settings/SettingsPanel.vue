<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import type { StorageStats, MaintenancePreview } from "../../shared/types";
import { api, errorText } from "../../shared/api";
import Icon from "../../shared/Icon.vue";
import { utf8Length } from "../../shared/validation";
defineProps<{
  info: { version: string; mode: string; dataDirectory: string };
}>();
const emit = defineEmits<{ changed: [] }>();
const password = ref("");
const busy = ref(false);
const message = ref("");
const stats = ref<StorageStats>();
const preview = ref<MaintenancePreview>();
async function previewCleanup() {
  if (busy.value) return;
  busy.value = true;
  message.value = "";
  preview.value = undefined;
  try {
    preview.value = await api.previewMaintenance();
  } catch (error) {
    message.value = errorText(error);
  } finally {
    busy.value = false;
  }
}
const mib = (bytes: number) => (bytes / 1048576).toFixed(2) + " MiB";
let statsRequest = 0;
let disposed = false;
onUnmounted(() => {
  disposed = true;
  statsRequest++;
});
async function refreshStats() {
  const request = ++statsRequest;
  try {
    const value = await api.storageStats();
    if (!disposed && request === statsRequest) stats.value = value;
  } catch (e) {
    if (!disposed && request === statsRequest)
      message.value += ` 统计刷新失败：${errorText(e)}`;
  }
}
onMounted(refreshStats);
async function maintain() {
  if (busy.value) return;
  busy.value = true;
  message.value = "";
  try {
    const result = await api.maintainStorage();
    preview.value = undefined;
    ++statsRequest;
    stats.value = result.after;
    const count = Object.values(result.deleted).reduce((a, b) => a + b, 0);
    message.value = `已清理 ${count} 条过期或无引用记录，数据库页占用 ${mib(result.before.databaseBytes)} → ${mib(result.after.databaseBytes)}。`;
    emit("changed");
  } catch (e) {
    message.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function archive(importing = false) {
  if (busy.value) return;
  busy.value = true;
  message.value = "";
  try {
    message.value = importing
      ? await api.importBackup(password.value)
      : await api.exportBackup(password.value);
    password.value = "";
    emit("changed");
    if (importing) {
      preview.value = undefined;
      await refreshStats();
    }
  } catch (e) {
    message.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div class="settings-layout">
    <section class="card editor-card">
      <div class="card-heading">
        <div>
          <span class="eyebrow">LOCAL FIRST</span>
          <h3>数据与恢复</h3>
        </div>
        <Icon name="shield" />
      </div>
      <p>
        数据保存在下方所示目录，配置、凭据、计划和历史均经过加密。跨电脑迁移请使用加密恢复包，单独复制数据库不能解锁数据。
      </p>
      <div class="key-value">
        <span>程序版本</span><code>{{ info.version }}</code
        ><span>运行方式</span
        ><strong>{{
          info.mode === "review" ? "本地浏览器 · 仅模拟" : "Windows 桌面"
        }}</strong
        ><span>数据目录</span><code class="wrap">{{ info.dataDirectory }}</code>
      </div>
      <label
        >恢复包口令<input
          v-model="password"
          :disabled="busy"
          type="password"
          autocomplete="new-password"
          placeholder="至少 12 字节，请自行妥善保存"
      /></label>
      <p class="muted">
        恢复包包含设备凭据、配置和历史，采用 NWBK6
        流式压缩加密，仅支持当前格式。恢复必须使用空数据目录，历史作业不会自动继续。
      </p>
      <div class="row">
        <button
          class="primary"
          :disabled="
            busy || utf8Length(password) < 12 || utf8Length(password) > 1024
          "
          @click="archive()"
        >
          <Icon name="download" :size="16" />导出加密恢复包</button
        ><button :disabled="busy || !password" @click="archive(true)">
          从恢复包导入
        </button>
      </div>
      <div v-if="stats" class="key-value">
        <span>数据库页占用</span><strong>{{ mib(stats.databaseBytes) }}</strong>
        <span>加密记录</span><strong>{{ mib(stats.recordBytes) }}</strong>
        <span>快照 / 计划 / 作业</span
        ><strong
          >{{ stats.records.snapshot || 0 }} / {{ stats.records.plan || 0 }} /
          {{ stats.records.job || 0 }}</strong
        >
      </div>
      <p class="muted">
        整理时保留所有作业证据、当前会话和有效计划引用；普通快照保留每台最近 20
        份及最近 30 天记录。 清理 7 天前未执行的草稿、超过 24
        小时且无引用的凭据，并按空间阈值回收数据库空闲页；保留记录不会被重复改写。
      </p>
      <button :disabled="busy" @click="previewCleanup">预览可清理记录</button>
      <p v-if="preview" class="notice">
        可清理
        {{
          Object.values(preview.candidates).reduce(
            (sum, count) => sum + count,
            0,
          )
        }}
        条记录，加密内容约
        {{
          mib(preview.recordBytes)
        }}。实际清理时重新核对引用；此值不等于文件缩减量。
      </p>
      <button :disabled="busy" @click="maintain">
        {{ busy ? "处理中…" : "整理过期数据并回收空间" }}
      </button>
      <p v-if="message" class="notice" role="status">{{ message }}</p>
    </section>
    <section class="card editor-card">
      <span class="eyebrow">OFFLINE HELP</span>
      <h3>操作指南</h3>
      <ol class="help-list">
        <li>
          <strong>建立档案并连接</strong>
          <p>
            同一设备的 SSH 与 Console 放在同一个档案。首次 SSH
            指纹必须从可信渠道核对。
          </p>
        </li>
        <li>
          <strong>读取后按字段修改</strong>
          <p>
            原始配置加密保留，界面仅编辑已识别资源。管理或上联接口可在档案中保护。
          </p>
        </li>
        <li>
          <strong>审核不可变计划</strong>
          <p>
            核对目标、差异、命令顺序与影响。连接、终端操作或设备漂移会使旧计划失效。
          </p>
        </li>
        <li>
          <strong>验证与保存分开查看</strong>
          <p>
            未保存的配置可能在设备重启后丢失。保存失败不会抹去已生效的事实。
          </p>
        </li>
        <li>
          <strong>清空后另行开局</strong>
          <p>
            先备份并核对主备启动状态，再通过 Console
            重启。默认状态验证后生成新的开局计划。
          </p>
        </li>
      </ol>
      <p class="notice warning">
        当前实机认证组合为
        0。模拟演练不构成设备兼容认证；真实设备自动写入和清空保持关闭。
      </p>
    </section>
  </div>
</template>
