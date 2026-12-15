// A23 real-backend browser smoke via Wails dev.
// This is *not* a native-window click E2E. It uses Playwright against the
// Wails dev HTTP DevServer (http://localhost:34115) whose /wails/ipc.js bridge
// forwards bound Go methods to the real ViralMind backend process.
//
// Preconditions: start `wails dev` with an isolated VIRALMIND_DATA_DIR, then run:
//   set A23_DEV_URL=http://localhost:34115/
//   node e2e/a23-real-backend-browser-smoke.cjs
// Environment: A23_DEV_URL (default http://localhost:34115/), optional A23_SCREENSHOT_DIR.
const { chromium } = require("playwright-core")
const fs = require("node:fs")
const os = require("node:os")
const path = require("node:path")
const zlib = require("node:zlib")

const URL_BASE = (process.env.A23_DEV_URL || "http://localhost:34115/").replace(/\/$/, "")
const OUT_DIR = process.env.A23_SCREENSHOT_DIR || path.resolve(__dirname, "..", "..", "docs", "engineering", "screenshots")
const TMP_DIR = path.join(os.homedir(), "AppData", "Local", "Temp")
const PRODUCT_NAME = "A23 真实后端浏览器烟测产品"

function crc32(buf) {
  let c = 0xffffffff
  for (const byte of buf) {
    c ^= byte
    for (let i = 0; i < 8; i++) c = (c >>> 1) ^ (0xedb88320 & -(c & 1))
  }
  return (c ^ 0xffffffff) >>> 0
}

function chunk(type, data) {
  const len = Buffer.alloc(4)
  len.writeUInt32BE(data.length, 0)
  const body = Buffer.concat([Buffer.from(type), data])
  const crc = Buffer.alloc(4)
  crc.writeUInt32BE(crc32(body), 0)
  return Buffer.concat([len, body, crc])
}

function writeWhitePng(file, width = 320, height = 240) {
  const sig = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a])
  const ihdr = Buffer.alloc(13)
  ihdr.writeUInt32BE(width, 0)
  ihdr.writeUInt32BE(height, 4)
  ihdr[8] = 8
  ihdr[9] = 6
  const row = Buffer.alloc(1 + width * 4)
  row[0] = 0 // filter type: None
  row.fill(255, 1)
  const raw = Buffer.concat(Array.from({ length: height }, () => row))
  const idat = zlib.deflateSync(raw)
  fs.writeFileSync(file, Buffer.concat([sig, chunk("IHDR", ihdr), chunk("IDAT", idat), chunk("IEND", Buffer.alloc(0))]))
}

async function main() {
  fs.mkdirSync(OUT_DIR, { recursive: true })
  const pngFile = path.join(TMP_DIR, "a23-e2e-white-product.png")
  writeWhitePng(pngFile)
  const browser = await chromium.launch({
    executablePath: "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
    headless: true,
    args: ["--no-sandbox"],
  })
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await context.newPage()
  const pageErrors = []
  const consoleErrors = []
  page.on("pageerror", (err) => pageErrors.push(err.stack || err.message))
  page.on("console", (msg) => { if (msg.type() === "error") consoleErrors.push(msg.text()) })
  const result = { ok: false, url: URL_BASE, startedAt: new Date().toISOString(), steps: [] }
  try {
    const response = await page.goto(URL_BASE + "/", { waitUntil: "domcontentloaded", timeout: 30000 })
    result.httpStatus = response ? response.status() : null
    await page.getByText("开始你的第一次创作").waitFor({ timeout: 20000 })
    result.steps.push("home-loaded")
    result.hasWailsBridge = await page.evaluate(() => Boolean(window.go && window.go.main && window.go.main.App && window.go.main.App.GetHealth))
    result.health = await page.evaluate(() => window.go.main.App.GetHealth())
    result.steps.push("real-health-called")

    await page.getByRole("link", { name: /^产品库$/ }).first().click()
    await page.getByText("还没有产品").waitFor({ timeout: 15000 })
    result.steps.push("products-empty-via-ui")

    await page.locator('[aria-label="新增产品"]').first().click()
    await page.locator("#product-name").waitFor({ timeout: 10000 })
    await page.locator('input[type="file"]').first().setInputFiles(pngFile)
    await page.locator('[aria-label="更换产品白底图"]').waitFor({ timeout: 15000 })
    await page.locator("#product-name").fill(PRODUCT_NAME)
    await page.locator("#product-tags").fill("A23")
    await page.locator("#product-tags").press("Enter")
    await page.locator("#product-white-confirm").check()
    await page.locator('[aria-label="保存产品"]').click()
    await page.getByText("产品概览").waitFor({ timeout: 30000 })
    result.steps.push("product-created-via-ui")
    result.afterCreateUrl = page.url()

    result.productListAfterCreate = await page.evaluate(() => window.go.main.App.ProductList())
    const list = result.productListAfterCreate && result.productListAfterCreate.data
    result.createdProductVisible = Array.isArray(list) && list.some((p) => p.name === PRODUCT_NAME)

    await page.screenshot({ path: path.join(OUT_DIR, "a23-real-backend-product-1440.png") })
    result.steps.push("screenshot-saved")

    await page.goto(URL_BASE + "/#/knowledge", { waitUntil: "domcontentloaded" })
    await page.getByText("还没有原始案例").waitFor({ timeout: 15000 })
    result.steps.push("knowledge-empty-via-hash")
    await page.goto(URL_BASE + "/#/settings?tab=tasks", { waitUntil: "domcontentloaded" })
    await page.getByText("还没有知识任务").waitFor({ timeout: 15000 })
    result.steps.push("tasks-empty-via-hash")
    await page.goto(URL_BASE + "/#/settings?tab=data", { waitUntil: "domcontentloaded" })
    await page.getByText("备份与恢复").waitFor({ timeout: 15000 })
    await page.getByText("当前没有待生效的恢复。").waitFor({ timeout: 15000 })
    result.steps.push("data-safety-loaded")

    result.ok = Boolean(result.hasWailsBridge && result.createdProductVisible)
  } catch (err) {
    result.error = String(err && err.stack || err)
  } finally {
    result.pageErrors = pageErrors
    result.consoleErrors = consoleErrors
    result.finishedAt = new Date().toISOString()
    console.log(JSON.stringify(result, null, 2))
    await context.close()
    await browser.close()
    if (!result.ok) process.exitCode = 1
  }
}

main().catch((err) => { console.error(err); process.exit(1) })
