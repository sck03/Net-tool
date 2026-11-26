<script setup lang="ts">
import { ref } from "vue";
import { api, errorText } from "../../shared/api";
import Icon from "../../shared/Icon.vue";
defineProps<{
  info: { version: string; mode: string; dataDirectory: string };
}>();
const emit = defineEmits<{ changed: [] }>();
const password = ref("");
const busy = ref(false);
const message = ref("");
async function archive(importing = false) {
  busy.value = true;
  message.value = "";
  try {
    message.value = importing
      ? await api.importBackup(password.value)
      : await api.exportBackup(password.value);
    password.value = "";
    emit("changed");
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
        数据位于当前 Windows
        用户目录，配置、凭据、计划和历史均经过加密。跨电脑迁移请使用加密恢复包，单独复制数据库不能解锁数据。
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
          type="password"
          autocomplete="new-password"
          placeholder="至少 12 字节，请自行妥善保存"
      /></label>
      <p class="muted">
        恢复包包含设备凭据、配置和历史。恢复必须使用空数据目录，历史作业不会自动继续。
      </p>
      <div class="row">
        <button
          class="primary"
          :disabled="busy || password.length < 12"
          @click="archive()"
        >
          <Icon name="download" :size="16" />导出加密恢复包</button
        ><button :disabled="busy || !password" @click="archive(true)">
          从恢复包导入
        </button>
      </div>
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
