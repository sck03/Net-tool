<script setup lang="ts">
import ModalFrame from "../../shared/ModalFrame.vue";
import {
  computed,
  nextTick,
  onMounted,
  onUnmounted,
  ref,
  shallowRef,
  watch,
} from "vue";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { SearchAddon } from "@xterm/addon-search";
import "@xterm/xterm/css/xterm.css";
import { api } from "../../shared/api";
import type { TerminalInfo, CommandReference } from "../../shared/types";
import { maxQueuedInput, useTerminalTransport } from "./useTerminalTransport";

const props = defineProps<{
  session: TerminalInfo;
  platform: string;
  platforms: { id: string; label: string }[];
  visible: boolean;
  scrollback: number;
}>();
const emit = defineEmits<{ closed: []; ended: [] }>();
const host = ref<HTMLDivElement>();
const notice = ref("");
const search = ref("");
const filter = ref("");
const category = ref("");
const reference = shallowRef<CommandReference[]>([]);
const referencePlatform = ref(props.platform === "auto" ? "" : props.platform);
const referenceOpen = ref(false);
let referenceSerial = 0;
let loadedReferencePlatform = "";
const paste = ref<string>();
const referenceDraft = ref(false);
const fontSize = ref(14);
const term = new Terminal({
  cols: 100,
  rows: 30,
  cursorBlink: true,
  scrollback: props.scrollback,
  fontSize: 14,
  fontFamily: 'Consolas, "Courier New", monospace',
  allowProposedApi: false,
  allowTransparency: false,
  linkHandler: { activate: () => {} },
  theme: { background: "#102735", foreground: "#e0eeee", cursor: "#63d3be" },
});
const fit = new FitAddon();
const finder = new SearchAddon();
term.loadAddon(fit);
term.loadAddon(finder);
// Device control sequences cannot read/write the host clipboard or execute links.
term.parser.registerOscHandler(52, () => true);
const {
  failure,
  recovering,
  closing,
  unavailable,
  send,
  sendText,
  wake,
  resize: resizeTransport,
  close: closeTransport,
} = useTerminalTransport(
  props.session.id,
  (bytes, consumed) => term.write(bytes, consumed),
  () => props.visible,
  () => emit("ended"),
);
const encoder = new TextEncoder();
const pasteTooLarge = computed(
  () => encoder.encode(paste.value || "").length > maxQueuedInput - 12,
);
let disposed = false;
let resizeTimer: ReturnType<typeof setTimeout> | undefined;
let observer: ResizeObserver | undefined;
const categories = computed(() => [
  ...new Set(reference.value.map((r) => r.category)),
]);
const entries = computed(() =>
  reference.value.filter(
    (r) =>
      (!category.value || r.category === category.value) &&
      (r.title + r.command + r.scope)
        .toLowerCase()
        .includes(filter.value.toLowerCase()),
  ),
);
function resize() {
  clearTimeout(resizeTimer);
  resizeTimer = setTimeout(() => {
    if (
      !props.visible ||
      disposed ||
      unavailable.value ||
      !host.value?.clientWidth
    )
      return;
    const size = fit.proposeDimensions();
    if (!size) return;
    const cols = Math.max(2, Math.min(500, size.cols));
    const rows = Math.max(1, Math.min(200, size.rows));
    term.resize(cols, rows);
    void resizeTransport(cols, rows);
  }, 100);
}
async function close() {
  if (await closeTransport()) emit("closed");
}
async function copy() {
  try {
    await navigator.clipboard.writeText(term.getSelection());
  } catch {
    notice.value = "剪贴板不可用，请选中文本并使用系统复制快捷键。";
  }
}
function confirmPaste() {
  if (paste.value === undefined || pasteTooLarge.value || unavailable.value)
    return;
  if (referenceDraft.value && /<[^>]+>/.test(paste.value)) return;
  // Convert pasted line endings once; never append an implicit final Enter.
  term.paste(paste.value.replace(/\r\n|\n/g, "\r"));
  paste.value = undefined;
  term.focus();
}
function capturePaste(event: ClipboardEvent) {
  paste.value = event.clipboardData?.getData("text/plain") || "";
  referenceDraft.value = false;
}
function useReference(entry: CommandReference) {
  referenceDraft.value = true;
  paste.value = entry.command;
}
watch(
  () => props.visible,
  async (visible) => {
    if (visible) {
      await nextTick();
      resize();
      wake();
      term.focus();
    }
  },
);
watch(unavailable, (value) => {
  if (!value) resize();
});
watch(
  () => props.scrollback,
  (value) => {
    term.options.scrollback = value;
  },
);
watch(fontSize, (value) => {
  if (!Number.isFinite(value) || value < 10 || value > 24) return;
  term.options.fontSize = value;
  resize();
});
watch(referencePlatform, () => {
  category.value = "";
  reference.value = [];
  loadedReferencePlatform = "";
});
watch(
  [referencePlatform, referenceOpen],
  async ([platform, open]) => {
    const serial = ++referenceSerial;
    if (!open || !platform || loadedReferencePlatform === platform) return;
    try {
      const entries = await api.commandReference(platform);
      if (!disposed && serial === referenceSerial) {
        reference.value = entries;
        loadedReferencePlatform = platform;
      }
    } catch {
      if (!disposed && serial === referenceSerial) reference.value = [];
    }
  },
  { immediate: true },
);
onMounted(async () => {
  term.open(host.value!);
  term.onData(sendText);
  term.onBinary((data) => send(Uint8Array.from(data, (c) => c.charCodeAt(0))));
  term.attachCustomKeyEventHandler((event) => {
    if (
      event.type === "keydown" &&
      event.ctrlKey &&
      event.shiftKey &&
      event.code === "KeyC"
    ) {
      void copy();
      return false;
    }
    if (event.ctrlKey && event.shiftKey && event.code === "KeyV") return false;
    return true;
  });
  observer = new ResizeObserver(resize);
  observer.observe(host.value!);
  resize();
  term.focus();
  wake();
});
onUnmounted(() => {
  disposed = true;
  clearTimeout(resizeTimer);
  observer?.disconnect();
  term.dispose();
});
</script>
<template>
  <section class="card manual-terminal">
    <div class="card-heading">
      <div>
        <h3>手工终端</h3>
        <p>输入立即发送 · 自行核对保存结果 · 退出后重新采集 · UTF-8</p>
      </div>
      <button @click="close" :disabled="closing">
        {{ closing ? "正在关闭…" : "关闭手工终端" }}
      </button>
    </div>
    <div class="terminal-controls">
      <button @click="copy">复制选中</button
      ><button
        :disabled="unavailable"
        @click="
          referenceDraft = false;
          paste = '';
        "
      >
        粘贴…
      </button>
      <button :disabled="unavailable" @click="sendText('\x03')">Ctrl+C</button
      ><button :disabled="unavailable" @click="sendText('\x1a')">Ctrl+Z</button>
      <button @click="term.clear()">清屏</button>
      <label
        >字号<input
          v-model.number="fontSize"
          aria-label="终端字号"
          type="number"
          min="10"
          max="24"
      /></label>
      <input
        v-model="search"
        aria-label="搜索终端内容"
        placeholder="搜索输出"
        @keydown.enter="finder.findNext(search)"
      />
      <button @click="finder.findPrevious(search)">上一个</button
      ><button @click="finder.findNext(search)">下一个</button>
    </div>
    <p v-if="failure" class="error-box" role="alert">
      {{ failure
      }}<template v-if="!recovering"
        >。最后一次输入可能已经发送，不自动重试。</template
      >
    </p>
    <p v-if="notice" class="notice" role="status">{{ notice }}</p>
    <div
      ref="host"
      class="terminal-screen"
      @paste.capture.stop.prevent="capturePaste"
    ></div>
    <details
      class="command-reference"
      @toggle="referenceOpen = ($event.target as HTMLDetailsElement).open"
    >
      <summary>
        命令参考 · {{ referencePlatform || "请选择系统" }} ·
        {{ reference.length }} 项
      </summary>
      <template v-if="referenceOpen">
        <p>
          按视图和版本核对后使用；参考命令不会自动执行，也不代表当前固件已认证。
        </p>
        <div class="terminal-controls">
          <label
            >参考系统<select v-model="referencePlatform" aria-label="参考系统">
              <option disabled value="">请选择系统</option>
              <option
                v-for="family in platforms"
                :key="family.id"
                :value="family.id"
              >
                {{ family.label }}
              </option>
            </select></label
          >
          <input
            v-model="filter"
            aria-label="查找参考命令"
            placeholder="命令、用途或型号"
          />
          <select v-model="category" aria-label="命令分类">
            <option value="">全部分类</option>
            <option v-for="c in categories" :key="c">{{ c }}</option>
          </select>
        </div>
        <p class="muted">选择仅切换参考内容，不修改设备档案或识别结果。</p>
        <article
          v-for="entry in entries"
          :key="entry.id"
          class="reference-entry"
        >
          <div>
            <strong>{{ entry.title }}</strong> · {{ entry.view }} ·
            {{ entry.effect === "read" ? "查询" : "修改/交互" }}
          </div>
          <pre>{{ entry.command }}</pre>
          <p>{{ entry.scope }} · {{ entry.notes }}</p>
          <small>{{ entry.evidence }} · {{ entry.source }}</small>
          <button :disabled="unavailable" @click="useReference(entry)">
            放入待输入区
          </button>
        </article>
      </template>
    </details>
    <ModalFrame
      v-if="paste !== undefined"
      label="审阅终端粘贴"
      @close="paste = undefined"
    >
      <section class="dialog narrow">
        <h3>审阅终端粘贴</h3>
        <p>换行会执行命令；发送后不会自动补回车。请核对目标设备及每一行。</p>
        <textarea
          v-model="paste"
          aria-label="待发送文本"
          rows="10"
          maxlength="32768"
        ></textarea>
        <p
          v-if="referenceDraft && /<[^>]+>/.test(paste)"
          class="notice warning"
        >
          请先替换所有 &lt;参数&gt; 占位符。
        </p>
        <p v-if="pasteTooLarge" class="notice warning">
          单次粘贴最多 64 KiB，请分段发送。
        </p>
        <footer>
          <button @click="paste = undefined">取消</button
          ><button
            class="primary"
            :disabled="
              unavailable ||
              !paste ||
              pasteTooLarge ||
              (referenceDraft && /<[^>]+>/.test(paste))
            "
            @click="confirmPaste"
          >
            发送到终端
          </button>
        </footer>
      </section>
    </ModalFrame>
  </section>
</template>
<style scoped>
.terminal-controls {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 12px 20px;
  align-items: center;
}
.terminal-controls input {
  width: 160px;
}
.terminal-controls label {
  display: flex;
  align-items: center;
  gap: 6px;
}
.terminal-controls label input {
  width: 65px;
}
.terminal-screen {
  height: 480px;
  padding: 12px;
  background: #102735;
  overflow: hidden;
}
.command-reference {
  padding: 20px;
}
.command-reference summary {
  cursor: pointer;
  font-weight: 600;
}
.reference-entry {
  padding: 14px 0;
  border-bottom: 1px solid #dce6ea;
}
.reference-entry pre {
  white-space: pre-wrap;
  padding: 8px;
  background: #f0f5f7;
}
.reference-entry small {
  display: block;
  overflow-wrap: anywhere;
  margin-bottom: 8px;
}
.manual-terminal textarea {
  width: 100%;
  font-family: Consolas, monospace;
}
.manual-terminal .error-box {
  margin: 12px 20px;
}
</style>
