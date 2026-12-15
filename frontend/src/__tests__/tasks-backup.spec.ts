import { describe, expect, it, vi } from "vitest"
import type { BackupFile, BackupManifest, BackupResult, TaskView } from "../types"
import {
  bodyText,
  byId,
  clickAria,
  fail,
  installBridge,
  mountApp,
  ok,
  queryByAriaLabel,
  setField,
  settle,
} from "./helpers/harness"

function makeTask(overrides: Partial<TaskView> = {}): TaskView {
  return {
    id: "task-1",
    kind: "analyze",
    state: "running",
    attempts: 1,
    maxAttempts: 3,
    nextRun: "2026-05-06T08:00:00Z",
    lastError: "",
    paused: false,
    pauseReason: "",
    cancelRequested: false,
    createdAt: "2026-05-06T07:00:00Z",
    updatedAt: "2026-05-06T07:30:00Z",
    ...overrides,
  }
}

describe("P6.2 设置 · 知识任务真列表", () => {
  it("TaskList 显示 kind/state/pauseReason/lastError，按状态只给合法操作并调用对应 Task API", async () => {
    const tasks: TaskView[] = [
      makeTask({ id: "task-running", kind: "analyze", state: "running", attempts: 1 }),
      makeTask({ id: "task-paused", kind: "wiki_merge", state: "paused", paused: true, pauseReason: "user" }),
      makeTask({ id: "task-failed", kind: "review", state: "failed", attempts: 3, lastError: "模型调用超时。" }),
      makeTask({ id: "task-cancelled", kind: "rebuild", state: "cancelled", cancelRequested: true }),
      makeTask({ id: "task-done", kind: "analyze", state: "succeeded" }),
    ]
    const taskList = vi.fn(() => ok(tasks))
    const taskPause = vi.fn(() => ok(null))
    const taskResume = vi.fn(() => ok(null))
    const taskCancel = vi.fn(() => ok(null))
    const taskRetry = vi.fn(() => ok(null))
    installBridge({
      TaskList: taskList,
      TaskPause: taskPause,
      TaskResume: taskResume,
      TaskCancel: taskCancel,
      TaskRetry: taskRetry,
    })
    const { wrapper } = await mountApp("/settings?tab=tasks")
    await vi.waitFor(() => expect(wrapper.text()).toContain("task-running"))
    expect(taskList).toHaveBeenCalledWith(100)
    expect(wrapper.text()).toContain("analyze")
    expect(wrapper.text()).toContain("running")
    expect(wrapper.text()).toContain("暂停原因：user")
    expect(wrapper.text()).toContain("模型调用超时。")
    expect(wrapper.text()).toContain("review")
    expect(wrapper.text()).toContain("succeeded")
    expect(wrapper.text()).toContain("列表每 5 秒自动刷新")

    expect(queryByAriaLabel("暂停任务：task-running")).toBeTruthy()
    expect(queryByAriaLabel("取消任务：task-running")).toBeTruthy()
    expect(queryByAriaLabel("继续任务：task-running")).toBeNull()
    expect(queryByAriaLabel("重试任务：task-running")).toBeNull()

    expect(queryByAriaLabel("继续任务：task-paused")).toBeTruthy()
    expect(queryByAriaLabel("取消任务：task-paused")).toBeTruthy()
    expect(queryByAriaLabel("暂停任务：task-paused")).toBeNull()

    expect(queryByAriaLabel("重试任务：task-failed")).toBeTruthy()
    expect(queryByAriaLabel("暂停任务：task-failed")).toBeNull()
    expect(queryByAriaLabel("取消任务：task-failed")).toBeNull()
    expect(queryByAriaLabel("重试任务：task-cancelled")).toBeTruthy()
    expect(queryByAriaLabel("暂停任务：task-done")).toBeNull()
    expect(queryByAriaLabel("重试任务：task-done")).toBeNull()

    await clickAria("暂停任务：task-running")
    await vi.waitFor(() => expect(taskPause).toHaveBeenCalledWith("task-running"))
    await clickAria("继续任务：task-paused")
    await vi.waitFor(() => expect(taskResume).toHaveBeenCalledWith("task-paused"))
    await clickAria("重试任务：task-failed")
    await vi.waitFor(() => expect(taskRetry).toHaveBeenCalledWith("task-failed"))
    await clickAria("取消任务：task-running")
    await vi.waitFor(() => expect(taskCancel).toHaveBeenCalledWith("task-running"))
    await vi.waitFor(() => expect(taskList.mock.calls.length).toBeGreaterThan(1))
  })

  it("操作错误原样展示，刷新按钮重新 TaskList；空态真实", async () => {
    const taskList = vi.fn()
      .mockReturnValueOnce(ok([makeTask({ id: "task-rest", state: "running" })]))
      .mockReturnValueOnce(ok([]))
      .mockReturnValue(ok([]))
    installBridge({
      TaskList: taskList,
      TaskPause: () => fail("任务当前状态无法暂停。", "CONFLICT"),
    })
    const { wrapper } = await mountApp("/settings?tab=tasks")
    await vi.waitFor(() => expect(wrapper.text()).toContain("task-rest"))
    await clickAria("暂停任务：task-rest")
    await vi.waitFor(() => expect(bodyText()).toContain("任务当前状态无法暂停。"))
    await clickAria("刷新知识任务列表")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有知识任务"))
    expect(wrapper.text()).toContain("刷新")
  })
})

const backupResult: BackupResult = {
  path: "C:/ViralMind/backups/custom.zip",
  size: 2048,
  sha256: "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
  fileCount: 2,
  schemaVersion: 3,
  createdAt: "2026-05-06T09:00:00Z",
}

const manifest: BackupManifest = {
  format: "viralmind-backup",
  formatVersion: 1,
  appVersion: "1.3.1",
  schemaVersion: 3,
  createdAt: "2026-05-06T09:00:00Z",
  files: [
    { path: "manifest.json", size: 120, sha256: "manifest-sha" },
    { path: "db/viralmind.sqlite", size: 1900, sha256: "db-sha" },
  ],
}

const backupFile: BackupFile = { path: backupResult.path, size: backupResult.size, modifiedAt: "2026-05-06T09:00:00Z" }

describe("P6.2 设置 · 数据安全备份恢复", () => {
  it("BackupCreate(destination) 显示 path/hash；BackupList→Inspect→确认 PrepareRestore→Pending 显示", async () => {
    let backups: BackupFile[] = []
    let pending = false
    const create = vi.fn((_destination: string) => {
      backups = [backupFile]
      return ok(backupResult)
    })
    const list = vi.fn(() => ok(backups))
    const pendingFn = vi.fn(() => ok({ pending }))
    const inspect = vi.fn((_path: string) => ok(manifest))
    const prepare = vi.fn((_path: string) => {
      pending = true
      return ok(manifest)
    })
    installBridge({
      BackupCreate: create,
      BackupList: list,
      BackupPending: pendingFn,
      BackupInspect: inspect,
      BackupPrepareRestore: prepare,
    })
    const { wrapper } = await mountApp("/settings?tab=data")
    await vi.waitFor(() => expect(bodyText()).toContain("当前没有待生效的恢复。"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有备份文件。"))
    expect(bodyText()).toContain("恢复只会在下次启动时生效，不会立即切换当前数据库。")

    setField(byId<HTMLInputElement>("backup-destination"), "C:/ViralMind/backups/custom.zip")
    await settle()
    await clickAria("创建备份")
    await vi.waitFor(() => expect(create).toHaveBeenCalledWith("C:/ViralMind/backups/custom.zip"))
    await vi.waitFor(() => expect(bodyText()).toContain("备份已创建"))
    expect(bodyText()).toContain(backupResult.path)
    expect(bodyText()).toContain(backupResult.sha256)
    expect(bodyText()).toContain("文件 2 个")
    await vi.waitFor(() => expect(queryByAriaLabel("选择备份：" + backupResult.path)).toBeTruthy())

    await clickAria("检查所选备份")
    await vi.waitFor(() => expect(inspect).toHaveBeenCalledWith(backupResult.path))
    await vi.waitFor(() => expect(bodyText()).toContain("已通过检查的备份 manifest"))
    expect(bodyText()).toContain("viralmind-backup")
    expect(bodyText()).toContain("formatVersion 1")
    expect(bodyText()).toContain("db/viralmind.sqlite")
    expect(bodyText()).toContain("db-sha")

    await clickAria("将所选备份用于下次启动恢复")
    await vi.waitFor(() => expect(bodyText()).toContain("确认登记「下次启动恢复」？"))
    expect(bodyText()).toContain("旧数据会保存在 backups")
    expect(bodyText()).toContain("恢复不会立即切换当前数据库")
    expect(prepare).not.toHaveBeenCalled()

    await clickAria("确认下次启动恢复")
    await vi.waitFor(() => expect(prepare).toHaveBeenCalledWith(backupResult.path))
    await vi.waitFor(() => expect(bodyText()).toContain("存在待生效的恢复"))
    expect(bodyText()).toContain("重启前不会切换当前数据库")
    expect(bodyText()).toContain("已登记下次启动恢复")
    expect(pendingFn.mock.calls.length).toBeGreaterThanOrEqual(2)
  })

  it("BackupInspect 与 BackupPrepareRestore 的失败信息原样展示", async () => {
    const inspect = vi.fn()
      .mockReturnValueOnce(fail("备份校验失败：manifest 不匹配。", "INVALID_BACKUP"))
      .mockReturnValue(ok(manifest))
    const prepare = vi.fn(() => fail("恢复登记失败：备份与当前版本不兼容。", "INVALID_BACKUP"))
    installBridge({
      BackupList: () => ok([backupFile]),
      BackupPending: () => ok({ pending: false }),
      BackupInspect: inspect,
      BackupPrepareRestore: prepare,
    })
    const { wrapper } = await mountApp("/settings?tab=data")
    await vi.waitFor(() => expect(queryByAriaLabel("选择备份：" + backupResult.path)).toBeTruthy())
    await clickAria("选择备份：" + backupResult.path)
    await clickAria("检查所选备份")
    await vi.waitFor(() => expect(bodyText()).toContain("备份校验失败：manifest 不匹配。"))

    await clickAria("检查所选备份")
    await vi.waitFor(() => expect(bodyText()).toContain("已通过检查的备份 manifest"))
    await clickAria("将所选备份用于下次启动恢复")
    await clickAria("确认下次启动恢复")
    await vi.waitFor(() => expect(prepare).toHaveBeenCalledWith(backupResult.path))
    await vi.waitFor(() => expect(bodyText()).toContain("恢复登记失败：备份与当前版本不兼容。"))
    expect(wrapper.text()).toContain("当前没有待生效的恢复。")
  })

  it("BackupCreate 空目标参数传空字符串（使用后端默认 backups 目录）", async () => {
    const create = vi.fn((_destination: string) => ok(backupResult))
    installBridge({ BackupCreate: create, BackupList: () => ok([]), BackupPending: () => ok({ pending: false }) })
    await mountApp("/settings?tab=data")
    await vi.waitFor(() => expect(bodyText()).toContain("当前没有待生效的恢复。"))
    await clickAria("创建备份")
    await vi.waitFor(() => expect(create).toHaveBeenCalledWith(""))
  })
})
