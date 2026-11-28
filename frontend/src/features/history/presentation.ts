import type { JobStatus } from "../../shared/types";
export const statusText: Record<JobStatus, string> = {
  queued: "已排队",
  preflight: "执行前核对",
  applying: "正在应用",
  verifying: "验证配置",
  management_verifying: "验证 SSH",
  persisting: "正在保存",
  persisted: "已验证并保存",
  applied_unsaved: "已生效 · 未保存",
  save_uncertain: "已生效 · 保存未确认",
  stale: "计划已失效",
  interrupted: "操作中断",
  verification_failed: "验证失败",
  storage_failed: "记录写入失败",
  recovery_required: "需要恢复检查",
  clearing_startup: "清除启动配置",
  startup_cleared: "已清除启动配置",
  rebooting: "重启中",
  reidentifying: "核对默认状态",
  awaiting_bootstrap: "默认状态通过 · 等待新开局",
  not_started: "未执行",
};

export const effectText: Record<string, string> = {
  none: "无设备写入",
  read: "只读",
  possible: "可能已修改设备",
  confirmed: "已观察操作结果",
};
