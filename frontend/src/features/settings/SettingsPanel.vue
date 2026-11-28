<script setup lang="ts">
import { onMounted, ref, toRefs } from "vue";
import Icon from "../../shared/Icon.vue";
import { utf8Length } from "../../shared/validation";
import { mib, type StorageActions } from "./useStorageActions";
import type { AppInfo } from "../../shared/types";
const props = defineProps<{
  info: AppInfo;
  actions: StorageActions;
}>();
const password = ref("");
const { busy, message, stats, preview, operation } = toRefs(
  props.actions.state,
);
const { refreshStats, previewCleanup, maintain } = props.actions;
onMounted(() => {
  void refreshStats();
});
function archive(importing = false) {
  if (busy.value) return;
  const secret = password.value;
  password.value = "";
  void props.actions.archive(secret, importing);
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
        <span>连接预算</span
        ><span
          >自动连接 {{ info.maxConnections }} 个；手工终端
          {{ info.maxTerminalSessions }} 个（均含连接中）</span
        >
      </div>
      <label
        >恢复包口令<input
          v-model="password"
          :disabled="busy || info.mode !== 'desktop'"
          type="password"
          autocomplete="new-password"
          placeholder="至少 12 字节，请自行妥善保存"
      /></label>
      <p class="muted">
        恢复包包含设备凭据、配置和历史，采用
        流式压缩加密，仅支持当前格式。恢复必须使用空数据目录，历史作业不会自动继续。
      </p>
      <div class="row">
        <button
          class="primary"
          :disabled="
            busy ||
            info.mode !== 'desktop' ||
            utf8Length(password) < 12 ||
            utf8Length(password) > 1024
          "
          @click="archive()"
        >
          <Icon name="download" :size="16" />导出加密恢复包</button
        ><button
          :disabled="
            busy ||
            info.mode !== 'desktop' ||
            !password ||
            utf8Length(password) > 1024
          "
          @click="archive(true)"
        >
          从恢复包导入
        </button>
      </div>
      <p v-if="info.mode === 'review'" class="muted">
        浏览器审阅模式仅支持模拟；恢复包导入与导出请使用 Windows 桌面版。
      </p>
      <p v-if="busy" class="notice" role="status">
        {{ operation }}中…切换页面后操作会继续。
      </p>
      <div v-if="stats" class="key-value">
        <span>数据库页占用</span><strong>{{ mib(stats.databaseBytes) }}</strong>
        <span>加密记录</span><strong>{{ mib(stats.recordBytes) }}</strong>
        <span>可回收空闲页</span
        ><strong>{{ mib(stats.reclaimableBytes) }}</strong> <span>作业事件</span
        ><strong>{{ stats.records.event || 0 }}</strong>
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
        作业和关联证据长期保留，会随使用增长，不会因整理被自动删除。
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
