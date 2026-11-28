import type { InterfaceIPv4Constraints } from "./types";

const encoder = new TextEncoder();
function ipv4(text: string): number | undefined {
  const octets = text.split(".");
  if (
    octets.length !== 4 ||
    octets.some((v) => !/^(0|[1-9]\d{0,2})$/.test(v) || Number(v) > 255)
  )
    return undefined;
  return octets.reduce((n, v) => n * 256 + Number(v), 0);
}
function prefix(text: string) {
  const [host, bits, extra] = text.split("/");
  const address = ipv4(host || "");
  if (
    extra !== undefined ||
    address === undefined ||
    bits === undefined ||
    !/^(0|[1-9]\d?)$/.test(bits) ||
    Number(bits) > 32
  )
    throw new Error("请使用有效 IPv4 地址/前缀");
  return { address, bits: Number(bits), host: host! };
}
export function validateIPv4Host(text: string, label = "IPv4 地址") {
  const address = ipv4(text);
  const first = address === undefined ? -1 : Math.floor(address / 2 ** 24);
  if (first <= 0 || first === 127 || first >= 224)
    throw new Error(
      `${label}须为有效 IPv4 单播地址，不能使用回环、组播或保留地址`,
    );
}
export function validateIPv4Interface(
  text: string,
  name = "",
  constraints?: InterfaceIPv4Constraints | null,
) {
  const p = prefix(text);
  validateIPv4Host(p.host, "接口地址");
  if (constraints) {
    const limit = constraints.hostPrefixInterfaces.some((prefix) =>
      name.startsWith(prefix),
    )
      ? 32
      : constraints.maxPrefixLength;
    if (p.bits > limit)
      throw new Error(`当前接口 ${name} 的 IPv4 前缀须在 /1–/${limit} 之间`);
  }
  const size = 2 ** (32 - p.bits);
  const host = p.address % size;
  if (p.bits === 0 || (p.bits < 31 && (host === 0 || host === size - 1)))
    throw new Error(
      "接口地址不能使用网络地址或广播地址；/31 和 /32 按主机地址处理",
    );
}
export function validateIPv4Route(text: string, nextHop: string) {
  const p = prefix(text);
  if (p.address % 2 ** (32 - p.bits) !== 0)
    throw new Error("路由目的须为规范 IPv4 网络前缀");
  validateIPv4Host(nextHop, "路由下一跳");
}
export const utf8Length = (text: string) => encoder.encode(text).length;
export function validateText(text: string, limit: number, label: string) {
  if (
    utf8Length(text) > limit ||
    /[;?"'\\\p{Cc}]/u.test(text) ||
    text.includes("$" + "{")
  )
    throw new Error(
      label +
        "不能包含控制字符或命令特殊字符，且不能超过 " +
        limit +
        " 字节（UTF-8）",
    );
}
