const encoder = new TextEncoder();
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
