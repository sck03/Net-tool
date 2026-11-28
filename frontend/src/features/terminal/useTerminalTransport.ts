import { computed, onUnmounted, ref } from "vue";
import { api, errorText } from "../../shared/api";

const encoder = new TextEncoder();
export const maxQueuedInput = 65536;
const readRetryDelays = [250, 750, 1500];

// Own the byte protocol, acknowledgements and scheduling independently of xterm.
// The renderer calls consumed only after it has accepted a complete chunk.
export function useTerminalTransport(
  id: string,
  consume: (bytes: Uint8Array, consumed: () => void) => void,
  visible: () => boolean,
  onEnded: () => void,
) {
  const fatal = ref("");
  const readFailure = ref("");
  const failure = computed(() => fatal.value || readFailure.value);
  const recovering = computed(() => !!readFailure.value && !fatal.value);
  const ended = ref(false);
  const closing = ref(false);
  const ready = ref(false);
  const unavailable = computed(
    () => !ready.value || ended.value || closing.value || !!failure.value,
  );
  let disposed = false;
  let reading = false;
  let cursor = 0;
  let sequence = 0;
  let epoch = 0;
  let pendingBytes = 0;
  let idleDelay = 80;
  let readFailures = 0;
  let wakeSerial = 0;
  let writes = Promise.resolve();
  let timer: ReturnType<typeof setTimeout> | undefined;
  let finishRendering: (() => void) | undefined;
  let resizing = false;
  let pendingSize: { cols: number; rows: number } | undefined;
  let appliedSize = "";
  const clientID = crypto.randomUUID();

  const attached = api
    .attachTerminal(id, clientID)
    .then((state) => {
      if (disposed) return;
      cursor = state.cursor;
      sequence = state.sequence;
      epoch = state.epoch;
      ready.value = true;
      wake();
    })
    .catch((error) => {
      if (!disposed) fatal.value = errorText(error);
    });

  // Serialize PTY requests and retain only the latest size while one is pending.
  // A slow transport must not apply an older window size after a newer one.
  async function resize(cols: number, rows: number) {
    await attached;
    if (disposed || unavailable.value) return;
    pendingSize = { cols, rows };
    if (resizing) return;
    resizing = true;
    try {
      while (pendingSize && !disposed && !unavailable.value) {
        const size = pendingSize;
        pendingSize = undefined;
        const key = `${size.cols}:${size.rows}`;
        if (key === appliedSize) continue;
        await api.resizeTerminal(id, epoch, size.cols, size.rows);
        appliedSize = key;
      }
    } catch (error) {
      if (!disposed && !closing.value && !ended.value)
        fatal.value = errorText(error);
    } finally {
      pendingSize = undefined;
      resizing = false;
    }
  }

  const canRead = () =>
    ready.value && !disposed && !ended.value && !closing.value && !fatal.value;
  function schedule(delay: number) {
    clearTimeout(timer);
    if (canRead() && !reading)
      timer = setTimeout(
        read,
        readFailures ? readRetryDelays[readFailures - 1] : delay,
      );
  }
  function wake() {
    ++wakeSerial;
    idleDelay = 80;
    schedule(0);
  }
  function send(bytes: Uint8Array) {
    if (unavailable.value || disposed || bytes.length === 0) return;
    if (pendingBytes + bytes.length > maxQueuedInput) {
      fatal.value = "输入队列超过 64 KiB，请关闭后核对设备状态";
      return;
    }
    pendingBytes += bytes.length;
    writes = writes.then(async () => {
      try {
        for (let offset = 0; offset < bytes.length; offset += 4096) {
          // A read retry pauses new input, but must not truncate an already queued paste.
          if (disposed || ended.value || closing.value || fatal.value) return;
          const chunk = bytes.subarray(offset, offset + 4096);
          await api.writeTerminal(
            id,
            epoch,
            ++sequence,
            btoa(String.fromCharCode(...chunk)),
          );
          wake();
        }
      } catch (error) {
        if (!disposed) fatal.value = errorText(error);
      } finally {
        pendingBytes -= bytes.length;
      }
    });
  }
  async function read() {
    if (!canRead() || reading) return;
    reading = true;
    const wakeVersion = wakeSerial;
    let delay = idleDelay;
    try {
      const output = await api.readTerminal(id, epoch, cursor);
      if (disposed || closing.value) return;
      if (output.data) {
        const bytes = Uint8Array.from(atob(output.data), (c) =>
          c.charCodeAt(0),
        );
        await new Promise<void>((resolve) => {
          finishRendering = resolve;
          consume(bytes, resolve);
        });
        finishRendering = undefined;
        if (disposed) return;
      }
      cursor = output.cursor;
      readFailures = 0;
      readFailure.value = "";
      if (output.closed) {
        ended.value = true;
        fatal.value = output.reason;
        onEnded();
        return;
      }
      delay = output.data ? (visible() ? 0 : 250) : idleDelay;
      idleDelay = output.data
        ? 80
        : Math.min(visible() ? 1000 : 2000, idleDelay * 2);
    } catch (error) {
      if (canRead()) {
        ++readFailures;
        if (readFailures <= readRetryDelays.length)
          readFailure.value = `终端读取暂时失败，正在重试（${readFailures}/${readRetryDelays.length}）：${errorText(error)}`;
        else
          fatal.value = `终端读取连续失败，请关闭并重新连接：${errorText(error)}`;
      }
    } finally {
      finishRendering = undefined;
      reading = false;
      // Input/visibility may wake us while an older idle read is in flight.
      // Preserve that wake-up instead of delaying fresh output by the old backoff.
      schedule(wakeVersion === wakeSerial ? delay : 0);
    }
  }
  async function close() {
    if (closing.value) return false;
    closing.value = true;
    clearTimeout(timer);
    try {
      await attached;
      if (epoch === 0) {
        // Recover only this attachment; a newer screen remains the owner.
        const state = await api.attachTerminal(id, clientID, true);
        epoch = state.epoch;
      }
      await api.closeTerminal(id, epoch);
      ended.value = true;
      return true;
    } catch (error) {
      if (!disposed) fatal.value = errorText(error);
      return false;
    } finally {
      closing.value = false;
    }
  }
  onUnmounted(() => {
    disposed = true;
    clearTimeout(timer);
    finishRendering?.();
    finishRendering = undefined;
  });
  return {
    failure,
    recovering,
    ready,
    ended,
    closing,
    unavailable,
    send,
    sendText: (text: string) => send(encoder.encode(text)),
    wake,
    resize,
    close,
  };
}
