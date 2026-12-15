// A23 UI-ACCEPTANCE 19-state gap screenshots: Playwright headless Edge + static bridge.
// Covers #home #products #detail #edit #add #error #assign #defaults #restore which were missing
// from the existing docs/engineering/screenshots set. Synthetic fixture data only, not a real DB.
// Run from frontend/: node e2e/a23-ui-state-gap-static-bridge.cjs
const { chromium } = require('playwright-core')
const http = require('node:http')
const fs = require('node:fs')
const path = require('node:path')

const REPO_ROOT = path.resolve(__dirname, '..', '..')
const DIST = path.join(REPO_ROOT, 'frontend', 'dist')
const SHOTS = path.join(REPO_ROOT, 'docs', 'engineering', 'screenshots')
const EVID = path.join(REPO_ROOT, 'docs', 'engineering', 'evidence')
const HOST = '127.0.0.1'
const PORT = Number(process.env.A23_STATE_PORT || 4173)
const BASE = 'http://' + HOST + ':' + PORT + '/#/'
const EDGE = process.env.A23_BROWSER || 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe'
const PAYLOAD = {"data":{"settings":{"defaultMode":"smart","defaultScope":"smart","defaultStrength":"smart","defaultQuantity":3,"autoAnalyze":false,"autoWiki":false,"visionUploadEnabled":false},"product":{"id":"product-1","name":"折叠水杯","description":"适合通勤与户外的折叠水杯。","imageAssetId":"","revision":1,"tags":[{"id":"tag-1","name":"户外"},{"id":"tag-2","name":"通勤"}],"facts":[{"id":"fact-1","kind":"confirmed","text":"可折叠，方便收纳"},{"id":"fact-2","kind":"forbidden","text":"永久续航"}],"createdAt":"2026-05-01T08:00:00Z","updatedAt":"2026-05-02T08:00:00Z","caseCount":2,"experienceCount":1,"creativeCount":0,"image":null},"analysisCategories":[{"code":"pain_contrast","label":"痛点与反差"},{"code":"immersive_quality","label":"沉浸与质感"},{"code":"real_life","label":"真实生活"},{"code":"story_twist","label":"故事与反转"},{"code":"challenge_experiment","label":"挑战与实验"},{"code":"humor_persona","label":"幽默与拟人"}],"wikiCategories":[{"code":"hook","label":"开场钩子"},{"code":"structure","label":"视频结构"},{"code":"visual","label":"视觉表现"},{"code":"product_expression","label":"产品表达"},{"code":"marketing","label":"营销方式"},{"code":"transfer","label":"创意迁移"}],"caseListItem":{"id":"case-1","title":"桌面折叠挑战","productId":"product-1","productName":"折叠水杯","productTags":[{"id":"tag-1","name":"户外"}],"tags":[{"id":"ct-1","name":"折叠","source":"manual"},{"id":"ct-2","name":"开箱","source":"analyzed"}],"rawPreview":"先让杯子稳稳落在桌面，再让手入镜。镜头沿杯身推近，展示单手开盖。","rawSha256":"case-sha-1","sourceUrl":"https://example.com/videos/1","note":"来自收藏夹","revision":2,"revisionCount":2,"analysisStatus":"analyzed","chunkState":"indexed","createdAt":"2026-05-01T08:00:00Z","updatedAt":"2026-05-02T08:00:00Z"},"caseDetail":{"id":"case-1","title":"桌面折叠挑战","productId":"product-1","productName":"折叠水杯","productTags":[{"id":"tag-1","name":"户外"}],"tags":[{"id":"ct-1","name":"折叠","source":"manual"},{"id":"ct-2","name":"开箱","source":"analyzed"}],"rawText":"先让杯子稳稳落在桌面，再让手入镜。镜头沿杯身推近，展示单手开盖。\n\n收尾时，杯身折叠成一半大小，画面静止两秒。","rawPreview":"先让杯子稳稳落在桌面，再让手入镜。镜头沿杯身推近，展示单手开盖。","rawSha256":"case-sha-1","sourceUrl":"https://example.com/videos/1","note":"来自收藏夹","revision":2,"revisionCount":2,"analysisStatus":"analyzed","chunkState":"indexed","revisions":[{"caseId":"case-1","revision":1,"title":"旧版桌面挑战","rawSha256":"old","sourceUrl":"","note":"旧备注","createdAt":"2026-05-01T08:00:00Z"},{"caseId":"case-1","revision":2,"title":"桌面折叠挑战","rawSha256":"case-sha-1","sourceUrl":"https://example.com/videos/1","note":"来自收藏夹","createdAt":"2026-05-02T08:00:00Z"}],"createdAt":"2026-05-01T08:00:00Z","updatedAt":"2026-05-02T08:00:00Z"},"analysis":{"analysisId":"analysis-1","caseId":"case-1","revision":2,"schemaVersion":"1.0","templateVersion":"case-analysis-v1","modelFingerprint":"fp-analysis-1","structured":{"summary":"用结果先行的方式展示折叠的便携性。","hook":"先让杯子稳稳落在桌面，再让手入镜。","structure":"结果先行 → 动作演示 → 定格收尾","shots":["桌面近景","手掌开盖","杯身折叠"],"marketing":"用可拍动作替代功效陈述","productExpression":"突出可折叠与单手开盖","creativeTags":["结果先行","一镜到底"],"categories":["pain_contrast","story_twist"],"evidence":[{"field":"hook","quote":"先让结果出现，再揭晓产品。"}],"limitations":"未验证桌面平整度。"},"createdAt":"2026-05-03T08:00:00Z"},"wikiList":[{"id":"wiki-1","title":"结果先行的开场","category":"hook","categoryLabel":"开场钩子","state":"ready","currentRevision":2,"method":"先用可见结果制造疑问，再让产品入镜回应。","preview":"先用可见结果制造疑问，再让产品入镜回应。","sourceCount":1,"confidenceKind":"multi_case_observation","createdAt":"2026-05-01T08:00:00Z","updatedAt":"2026-05-02T08:00:00Z"},{"id":"wiki-2","title":"失效的场景迁移","category":"transfer","categoryLabel":"创意迁移","state":"stale","currentRevision":1,"method":"把原场景替换成新的生活场景。","preview":"把原场景替换成新的生活场景。","sourceCount":1,"confidenceKind":"single_case","createdAt":"2026-05-01T08:00:00Z","updatedAt":"2026-05-02T08:00:00Z"},{"id":"wiki-3","title":"已归档的旧经验","category":"structure","categoryLabel":"视频结构","state":"archived","currentRevision":2,"method":"旧的三段式结构。","preview":"旧的三段式结构。","sourceCount":1,"confidenceKind":"single_case","createdAt":"2026-05-01T08:00:00Z","updatedAt":"2026-05-02T08:00:00Z"}],"wikiDetail":{"id":"wiki-1","title":"结果先行的开场","category":"hook","categoryLabel":"开场钩子","state":"ready","currentRevision":2,"method":"先用可见结果制造疑问，再让产品入镜回应。","conditions":"适用于有明确使用结果的实物产品。","transfer":"保留悬念结构，替换动作与场景。","limitations":"不适用于需要先交代参数的复杂产品。","confidenceKind":"multi_case_observation","model":"test-model","templateVersion":"wiki-v1","sources":[{"ordinal":0,"caseId":"case-1","caseTitle":"桌面折叠挑战","caseRevision":2,"startRune":0,"endRune":12,"excerptHash":"h1","quote":"先让结果出现，再揭晓产品。"}],"links":[],"revisions":[{"wikiId":"wiki-1","revision":1,"title":"旧版经验","method":"旧方法","conditions":"旧条件","transfer":"旧迁移","limitations":"旧局限","confidenceKind":"single_case","model":"m","templateVersion":"wiki-v1","createdAt":"2026-05-01T08:00:00Z"},{"wikiId":"wiki-1","revision":2,"title":"结果先行的开场","method":"先用可见结果制造疑问，再让产品入镜回应。","conditions":"适用于有明确使用结果的实物产品。","transfer":"保留悬念结构，替换动作与场景。","limitations":"不适用于需要先交代参数的复杂产品。","confidenceKind":"multi_case_observation","model":"test-model","templateVersion":"wiki-v1","createdAt":"2026-05-02T08:00:00Z"}],"createdAt":"2026-05-01T08:00:00Z","updatedAt":"2026-05-02T08:00:00Z"},"profile":{"productId":"product-1","productName":"折叠水杯","dictionaryVersion":"v1","totalCases":10,"analyzedCases":6,"pendingCases":2,"failedCases":2,"unclassifiedCases":1,"otherCases":0,"coveragePercent":60,"scaleMax":3,"axes":[{"code":"pain_contrast","label":"痛点与反差","count":3,"share":50,"isGap":false},{"code":"immersive_quality","label":"沉浸与质感","count":2,"share":33.3,"isGap":false},{"code":"real_life","label":"真实生活","count":1,"share":16.7,"isGap":false},{"code":"story_twist","label":"故事与反转","count":0,"share":0,"isGap":true},{"code":"challenge_experiment","label":"挑战与实验","count":0,"share":0,"isGap":true},{"code":"humor_persona","label":"幽默与拟人","count":0,"share":0,"isGap":true}],"gaps":[{"code":"story_twist","label":"故事与反转","count":0,"share":0,"isGap":true},{"code":"challenge_experiment","label":"挑战与实验","count":0,"share":0,"isGap":true},{"code":"humor_persona","label":"幽默与拟人","count":0,"share":0,"isGap":true}],"computedAt":"2026-05-05T08:00:00Z"},"models":[{"id":"model-1","displayName":"日常对话模型","protocol":"openai","baseUrl":"https://api.example.com/v1","model":"chat-model","credentialMask":"sk-••••••••","hasCredential":true,"capabilities":{"chat":true,"streaming":true,"tools":true,"vision":false,"embedding":true,"rerank":false},"dimension":1024,"configFingerprint":"fp-model-1","verifiedAt":"2026-05-04T08:00:00Z","assignedRoles":["chat"],"createdAt":"2026-05-04T07:00:00Z","updatedAt":"2026-05-04T08:00:00Z"}],"assignments":{"chat":"model-1","embedding":"","vision":"","rerank":""},"generations":[{"id":"gen-1","profileId":"model-1","provider":"openai","model":"embed-model","dimension":1024,"configFingerprint":"fp-embed-1","state":"active","error":"","createdAt":"2026-05-04T08:00:00Z","updatedAt":"2026-05-04T08:30:00Z"}],"backupFile":{"path":"C:/ViralMind/backups/20260506-090000.zip","size":34567,"modifiedAt":"2026-05-06T08:00:00Z"},"manifest":{"format":"viralmind-backup","formatVersion":1,"appVersion":"1.3.1","schemaVersion":3,"createdAt":"2026-05-06T08:00:00Z","files":[{"path":"manifest.json","size":120,"sha256":"manifest-sha"},{"path":"db/viralmind.sqlite","size":19000,"sha256":"db-sha"}]}},"failure":{"ok":false,"fingerprint":"fp-model-error","protocol":"openai","baseUrl":"https://api.example.com/v1","model":"chat-model","capabilities":{"chat":false,"streaming":false,"tools":false,"vision":false,"embedding":false,"rerank":false},"dimension":0,"checks":[{"key":"chat","label":"对话","status":"failed","detail":"HTTP 401：API Key 被拒绝。","latencyMs":35},{"key":"streaming","label":"流式","status":"skipped","detail":"前置对话检测失败，跳过。","latencyMs":0},{"key":"tools","label":"工具调用","status":"skipped","detail":"前置对话检测失败，跳过。","latencyMs":0},{"key":"vision","label":"视觉","status":"skipped","detail":"前置对话检测失败，跳过。","latencyMs":0}],"errorCode":"UNAUTHORIZED","errorMessage":"API Key 被拒绝（HTTP 401）。","testedAt":"2026-05-04T08:00:00Z"}}

const MIME = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.css': 'text/css; charset=utf-8', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' }
function startStaticServer() {
  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      try {
        const requestPath = decodeURIComponent(new URL(req.url, 'http://' + HOST).pathname)
        const relative = requestPath === '/' ? 'index.html' : requestPath.replace(/^\/+/, '')
        const filePath = path.resolve(DIST, relative)
        if (!filePath.startsWith(path.resolve(DIST))) { res.writeHead(403); res.end('forbidden'); return }
        if (!fs.existsSync(filePath) || fs.statSync(filePath).isDirectory()) { res.writeHead(404); res.end('not found'); return }
        res.writeHead(200, { 'Content-Type': MIME[path.extname(filePath)] || 'application/octet-stream', 'Cache-Control': 'no-store' })
        fs.createReadStream(filePath).pipe(res)
      } catch (e) { res.writeHead(500); res.end(String(e)) }
    })
    server.on('error', reject)
    server.listen(PORT, HOST, () => resolve(server))
  })
}

function pngDimensions(file) {
  const b = fs.readFileSync(file)
  if (b.readUInt32BE(0) !== 0x89504e47) throw new Error('not png: ' + file)
  return { width: b.readUInt32BE(16), height: b.readUInt32BE(20) }
}

async function installStaticBridge(page) {
  await page.addInitScript(({ data, failure }) => {
    const ok = (v) => ({ ok: true, data: v })
    const fail = (message, code) => ({ ok: false, error: { code: code || 'INVALID_INPUT', message: message, retryable: false } })
    let pendingRestore = false
    const bridge = {
      GetHealth: () => ({ status: 'ready', version: '1.3.1', schemaVersion: 3, dataDir: 'C:/Users/Test/AppData/Local/ViralMind' }),
      ProductList: () => ok([data.product]),
      ProductGet: () => ok(data.product),
      SettingsGet: () => ok(data.settings),
      SettingsSave: (s) => ok(s),
      StudioSessions: () => ok([]),
      StudioSession: () => fail('会话不存在。', 'NOT_FOUND'),
      CaseList: () => ok([data.caseListItem]),
      CaseGet: () => ok(data.caseDetail),
      CaseGetRevision: () => ok(Object.assign({}, data.caseDetail, { revision: 1, rawText: '第一版原文。', title: '旧版桌面挑战' })),
      CaseAnalysisGet: () => ok(data.analysis),
      AnalysisCategories: () => ok(data.analysisCategories),
      WikiCategories: () => ok(data.wikiCategories),
      WikiList: () => ok(data.wikiList),
      WikiGet: () => ok(data.wikiDetail),
      ProfileGet: () => ok(data.profile),
      ModelList: () => ok(data.models),
      ModelAssignments: () => ok(data.assignments),
      EmbeddingGenerations: () => ok(data.generations),
      ModelTest: () => ok(failure),
      ModelSave: () => fail('409 不应在检测失败后保存。', 'CONFLICT'),
      BackupList: () => ok([data.backupFile]),
      BackupPending: () => ok({ pending: pendingRestore }),
      BackupInspect: () => ok(data.manifest),
      BackupPrepareRestore: () => { pendingRestore = true; return ok(data.manifest) },
      BackupCreate: () => fail('未在本状态截图脚本中创建备份。', 'CONFLICT'),
    }
    window.go = { main: { App: new Proxy(bridge, { get(t, p) { if (p in t) return t[p]; return () => ok(null) } }) } }
  }, PAYLOAD)
}

async function snapshot(page, records, state, file, waitText) {
  if (waitText) await page.getByText(waitText).first().waitFor()
  await page.waitForTimeout(120)
  const metric = await page.evaluate(() => ({ innerWidth: window.innerWidth, innerHeight: window.innerHeight, scrollWidth: document.documentElement.scrollWidth, scrollHeight: document.documentElement.scrollHeight, bodyScrollWidth: document.body.scrollWidth, title: document.title }))
  const issues = []
  if (metric.scrollWidth > metric.innerWidth || metric.bodyScrollWidth > metric.innerWidth) issues.push('horizontal overflow ' + metric.scrollWidth + '/' + metric.bodyScrollWidth + ' > ' + metric.innerWidth)
  if (metric.innerWidth !== 1440 || metric.innerHeight !== 900) issues.push('unexpected viewport')
  await page.screenshot({ path: path.join(SHOTS, file) })
  const png = pngDimensions(path.join(SHOTS, file))
  if (png.width !== 1440 || png.height !== 900) issues.push('unexpected png size ' + JSON.stringify(png))
  records.push({ state, file, metric, png, issues })
  console.log(JSON.stringify({ state, file, issues, scrollWidth: metric.scrollWidth, scrollHeight: metric.scrollHeight }))
}

async function main() {
  const server = await startStaticServer()
  const browser = await chromium.launch({ executablePath: EDGE, headless: true, args: ['--no-sandbox'] })
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1 })
  const page = await context.newPage()
  const pageErrors = []
  const consoleErrors = []
  page.on('pageerror', (e) => pageErrors.push(e.message))
  page.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(m.text()) })
  await installStaticBridge(page)
  const records = []
  try {
    await page.goto(BASE, { waitUntil: 'domcontentloaded' })
    await snapshot(page, records, 'home', 'a23-state-home.png', '今天，想创造什么？')

    await page.goto(BASE + 'products', { waitUntil: 'domcontentloaded' })
    await page.getByText('折叠水杯').first().waitFor()
    await snapshot(page, records, 'products', 'a23-state-products.png')

    await page.goto(BASE + 'products/product-1', { waitUntil: 'domcontentloaded' })
    await page.getByText('折叠水杯').first().waitFor()
    await snapshot(page, records, 'detail', 'a23-state-detail.png')
    await page.locator('[aria-label="编辑产品"]').click()
    await page.getByRole('dialog').waitFor()
    await page.locator('#product-name').waitFor()
    await snapshot(page, records, 'edit', 'a23-state-edit-product.png')

    await page.goto(BASE + 'settings?tab=models', { waitUntil: 'domcontentloaded' })
    await page.getByText('日常对话模型').first().waitFor()
    await page.locator('[aria-label="添加模型"]').first().click()
    await page.locator('#model-display-name').waitFor()
    await snapshot(page, records, 'add', 'a23-state-add-model.png')
    await page.locator('#model-display-name').fill('连接失败示例')
    await page.locator('#model-base-url').fill('https://api.example.com/v1')
    await page.locator('#model-model').fill('chat-model')
    await page.locator('#model-api-key').fill('sk-static-synthetic')
    await page.locator('[aria-label="保存并检测模型连接"]').click()
    await page.getByText('检测未通过，尚未保存，已有配置保持不变。').waitFor()
    await page.getByText('API Key 被拒绝（HTTP 401）。').first().scrollIntoViewIfNeeded()
    await snapshot(page, records, 'error', 'a23-state-model-error.png')

    await page.locator('[aria-label="取消模型连接编辑"]').click()
    await page.getByRole('dialog').waitFor({ state: 'detached' })
    await page.getByText('日常对话模型').first().waitFor()
    await page.locator('section[aria-label="模型角色分配"]').scrollIntoViewIfNeeded()
    await page.waitForTimeout(200)
    await snapshot(page, records, 'assign', 'a23-state-assign.png')

    await page.goto(BASE + 'settings?tab=defaults', { waitUntil: 'domcontentloaded' })
    await page.locator('section[aria-label="创作默认项"]').waitFor()
    await snapshot(page, records, 'defaults', 'a23-state-defaults.png')

    await page.goto(BASE + 'settings?tab=data', { waitUntil: 'domcontentloaded' })
    await page.getByText('备份与恢复').first().waitFor()
    await page.locator('[aria-label="选择备份：' + PAYLOAD.data.backupFile.path + '"]').click()
    await page.locator('[aria-label="检查所选备份"]').click()
    await page.getByText('已通过检查的备份 manifest').waitFor()
    await page.locator('[aria-label="将所选备份用于下次启动恢复"]').click()
    await page.getByText('确认登记「下次启动恢复」？').waitFor()
    await page.getByText('确认登记「下次启动恢复」？').scrollIntoViewIfNeeded()
    await snapshot(page, records, 'restore', 'a23-state-restore.png')
    await page.locator('[aria-label="确认下次启动恢复"]').click()
    await page.getByText('存在待生效的恢复').waitFor()
    await snapshot(page, records, 'restore-pending', 'a23-state-restore-pending.png')
  } finally {
    await browser.close(); server.close()
  }
  const out = { capturedAt: new Date().toISOString(), script: 'frontend/e2e/a23-ui-state-gap-static-bridge.cjs', viewport: { width: 1440, height: 900, dpr: 1 }, fixture: 'synthetic static bridge fixture (folded cup)', records, consoleErrors, pageErrors }
  fs.writeFileSync(path.join(EVID, 'A23-ui-state-gap-measurements.json'), JSON.stringify(out, null, 2) + '\n')
  console.log('TOTAL', records.length, 'ISSUES', records.filter(r => r.issues.length).length, 'consoleErrors', JSON.stringify(consoleErrors), 'pageErrors', JSON.stringify(pageErrors))
  if (records.some(r => r.issues.length) || consoleErrors.length || pageErrors.length) process.exitCode = 1
}

main().catch((e) => { console.error(e); process.exit(1) })