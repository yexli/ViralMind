// A23 DPI static-bridge screenshots (Playwright headless Edge, synthetic fixture only).
// Run: node e2e/a23-dpi-static-bridge.cjs   (from frontend/).
// Scope: only writes docs/engineering/screenshots and docs/engineering/evidence/A23*.
const { chromium } = require('playwright-core')
const http = require('node:http')
const fs = require('node:fs')
const path = require('node:path')

const REPO_ROOT = path.resolve(__dirname, '..', '..')
const DIST = path.join(REPO_ROOT, 'frontend', 'dist')
const SHOTS = path.join(REPO_ROOT, 'docs', 'engineering', 'screenshots')
const EVID = path.join(REPO_ROOT, 'docs', 'engineering', 'evidence')
const HOST = '127.0.0.1'
const PORT = Number(process.env.A23_PORT || 4173)
const SIZES = [[1366, 768], [1440, 900], [1920, 1080]]
const DPFS = [1, 1.25]

const DATA = {"settings":{"defaultMode":"smart","defaultScope":"smart","defaultStrength":"smart","defaultQuantity":3,"autoAnalyze":false,"autoWiki":false,"visionUploadEnabled":false},"product":{"id":"product-1","name":"折叠水杯","description":"适合通勤与户外的折叠水杯。","imageAssetId":"","revision":1,"tags":[{"id":"tag-1","name":"户外"},{"id":"tag-2","name":"通勤"}],"facts":[{"id":"fact-1","kind":"confirmed","text":"可折叠，方便收纳"}],"createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z","caseCount":2,"experienceCount":1,"creativeCount":1,"image":null},"profile":{"productId":"product-1","productName":"折叠水杯","dictionaryVersion":"v1","totalCases":10,"analyzedCases":6,"pendingCases":2,"failedCases":2,"unclassifiedCases":1,"otherCases":0,"coveragePercent":60,"scaleMax":3,"axes":[{"code":"pain_contrast","label":"痛点与反差","count":3,"share":50,"isGap":false},{"code":"immersive_quality","label":"沉浸与质感","count":2,"share":33.3,"isGap":false},{"code":"real_life","label":"真实生活","count":1,"share":16.7,"isGap":false},{"code":"story_twist","label":"故事与反转","count":0,"share":0,"isGap":true},{"code":"challenge_experiment","label":"挑战与实验","count":0,"share":0,"isGap":true},{"code":"humor_persona","label":"幽默与拟人","count":0,"share":0,"isGap":true}],"gaps":[{"code":"story_twist","label":"故事与反转","count":0,"share":0,"isGap":true},{"code":"challenge_experiment","label":"挑战与实验","count":0,"share":0,"isGap":true},{"code":"humor_persona","label":"幽默与拟人","count":0,"share":0,"isGap":true}],"computedAt":"2026-05-06T08:00:00Z"},"directions":[{"code":"sharpen_hook","label":"强化开场钩子","instruction":"只强化开场钩子的停留力，保持其余结构、时长和事实引用不变。"},{"code":"tighten_pace","label":"加快节奏","instruction":"只精简铺垫、加快节奏，保留原有核心创意、时长上限和事实引用。"},{"code":"boost_product","label":"增强产品关联","instruction":"只增强产品与使用场景的关联，保持原有故事线与事实依据。"},{"code":"new_perspective","label":"换一个视角","instruction":"只改变叙事视角，保留原有目标、时长、产品事实和必要限制。"},{"code":"increase_difference","label":"提高差异化","instruction":"只替换最相似的结构或表现手法以拉开差异，保留其余要求与已确认事实。"},{"code":"tighten_ending","label":"精炼收尾","instruction":"只调整收尾的记忆点与产品落点，保留开场、中段、时长和事实依据。"},{"code":"custom","label":"自定义调整","instruction":""}],"compare":{"versionId":"creative-1","candidates":[{"kind":"creative","id":"creative-2","title":"同批候选创意","group":"same_batch","excerpt":"同批候选的摘要文本","dimensions":[{"key":"hook","label":"开场","level":"high","matches":["先让杯子稳稳落在桌面"]},{"key":"structure","label":"结构","level":"medium","matches":["结果先行"]},{"key":"visual","label":"画面","level":"none","matches":[]},{"key":"marketing","label":"营销","level":"low","matches":[]}],"overall":"high","note":"同批比较注释"},{"kind":"case","id":"case-1","title":"桌面折叠挑战","group":"case","excerpt":"原始案例摘要","dimensions":[{"key":"hook","label":"开场","level":"high","matches":["先让杯子稳稳落在桌面"]},{"key":"structure","label":"结构","level":"medium","matches":["结果先行"]},{"key":"visual","label":"画面","level":"none","matches":[]},{"key":"marketing","label":"营销","level":"low","matches":[]}],"overall":"medium","note":"基于当前有效分析版本的结构化四维比较。"}],"method":"本地结构特征与证据候选；不调用外部模型，不输出相似度百分比。","limitations":"二字符/词形重叠仅用于候选召回和四维解释，不是抄袭或重复率结论；未分析案例只能作为原文关键词候选。","generatedAt":"2026-05-06T08:00:00Z","counts":{"same_batch":1,"case":1}},"feedbacks":[{"id":"fb-1","versionId":"creative-1","publishedAt":"2026-05-08","views":0,"transactions":0,"note":"首次发布观察","observedAt":"2026-05-09T09:00:00Z","createdAt":"2026-05-09T09:00:00Z"},{"id":"fb-2","versionId":"creative-1","note":"仅记录备注","observedAt":"2026-05-07T09:00:00Z","createdAt":"2026-05-07T09:00:00Z"}],"reviewSummary":{"id":"review-1","title":"深度复盘 · 2 条案例","state":"completed","total":2,"processed":2,"failed":0,"stale":0,"pending":0,"coveragePercent":100,"complete":true,"isStale":false,"scope":{"productId":"product-1"},"createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z","completedAt":"2026-05-06T08:00:00Z"},"reviewDetail":{"summary":{"id":"review-1","title":"深度复盘 · 2 条案例","state":"completed","total":2,"processed":2,"failed":0,"stale":0,"pending":0,"coveragePercent":100,"complete":true,"isStale":false,"scope":{"productId":"product-1"},"createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z","completedAt":"2026-05-06T08:00:00Z"},"report":{"generatedAt":"2026-05-06T08:00:00Z","summary":"冻结快照共 2 条有效案例；已处理 2 条（覆盖率 100.0%）。","total":2,"processed":2,"failed":0,"stale":0,"coveragePercent":100,"categoryFrequency":[{"key":"pain_contrast","label":"痛点与反差","count":2,"share":100}],"unclassifiedCount":1,"creativeTags":[{"key":"result-first","label":"结果先行","count":1,"share":50}],"topHooks":[{"caseId":"case-1","caseTitle":"桌面折叠挑战","text":"先让结果出现，再揭晓产品。"}],"topStructures":[{"caseId":"case-1","caseTitle":"桌面折叠挑战","text":"结果先行 → 动作演示 → 定格收尾"}],"gaps":[{"key":"immersive_quality","label":"沉浸与质感","count":0,"share":0}],"failures":[],"notes":["本次覆盖来自冻结快照。"]},"items":[{"ordinal":1,"caseId":"case-1","caseRevision":2,"title":"桌面折叠挑战","state":"completed"},{"ordinal":2,"caseId":"case-2","caseRevision":1,"title":"第二条样本","state":"completed"}]},"reviewPreview":{"total":2,"samples":[{"caseId":"case-1","caseRevision":2,"title":"桌面折叠挑战","productName":"折叠水杯"},{"caseId":"case-2","caseRevision":1,"title":"第二条样本","productName":"折叠水杯"}],"scope":{}},"tasks":[{"id":"task-running","kind":"analyze","state":"running","attempts":1,"maxAttempts":3,"nextRun":"2026-05-06T08:00:00Z","lastError":"","paused":false,"pauseReason":"","cancelRequested":false,"createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z"},{"id":"task-paused","kind":"wiki_merge","state":"paused","attempts":0,"maxAttempts":3,"nextRun":"2026-05-06T08:00:00Z","lastError":"","paused":true,"pauseReason":"user","cancelRequested":false,"createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z"},{"id":"task-failed","kind":"review","state":"failed","attempts":3,"maxAttempts":3,"nextRun":"","lastError":"模型调用超时。","paused":false,"pauseReason":"","cancelRequested":false,"createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z"}],"backupFile":{"path":"C:/ViralMind/backups/20260506-090000.zip","size":34567,"modifiedAt":"2026-05-06T08:00:00Z"},"manifest":{"format":"viralmind-backup","formatVersion":1,"appVersion":"1.3.1","schemaVersion":3,"createdAt":"2026-05-06T08:00:00Z","files":[{"path":"manifest.json","size":120,"sha256":"manifest-sha"},{"path":"db/viralmind.sqlite","size":19000,"sha256":"db-sha"}]},"analysisCategories":[{"code":"pain_contrast","label":"痛点与反差"},{"code":"immersive_quality","label":"沉浸与质感"},{"code":"real_life","label":"真实生活"},{"code":"story_twist","label":"故事与反转"},{"code":"challenge_experiment","label":"挑战与实验"},{"code":"humor_persona","label":"幽默与拟人"}],"wikiCategories":[{"code":"hook","label":"开场钩子"},{"code":"structure","label":"视频结构"},{"code":"visual","label":"视觉表现"},{"code":"product_expression","label":"产品表达"},{"code":"marketing","label":"营销方式"},{"code":"transfer","label":"创意迁移"}],"caseItem":{"id":"case-1","title":"桌面折叠挑战","productId":"product-1","productName":"折叠水杯","productTags":[],"tags":[{"id":"ct-1","name":"折叠","source":"manual"}],"rawPreview":"先让杯子稳稳落在桌面，再让手入镜。","rawSha256":"x","sourceUrl":"","note":"","revision":2,"revisionCount":2,"analysisStatus":"analyzed","chunkState":"indexed","createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z"},"wikiItem":{"id":"wiki-1","title":"结果先行的开场","category":"hook","categoryLabel":"开场钩子","state":"ready","currentRevision":2,"method":"先用可见结果制造疑问。","preview":"先用可见结果制造疑问。","sourceCount":1,"confidenceKind":"multi_case_observation","createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z"},"sessionSummary":{"id":"session-1","title":"桌面折叠创意","productId":"product-1","productName":"折叠水杯","turnCount":1,"lastPreview":"围绕桌面动作给出一个可拍的创意。","createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z"},"detail":{"session":{"id":"session-1","title":"桌面折叠创意","productId":"product-1","productName":"折叠水杯","turnCount":1,"lastPreview":"围绕桌面动作给出一个可拍的创意。","createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z"},"turns":[{"id":"turn-1","sessionId":"session-1","userText":"给折叠水杯写一个 15 秒创意","reply":"围绕桌面动作给出一个可拍的创意。","state":"succeeded","mode":"smart","scope":"smart","strengthRequested":"recombine","strengthUsed":"recombine","error":"","errorCode":"","retryable":false,"model":"test-model","factsSnapshot":[],"brief":{"durationSec":15,"audience":"","restrictions":[],"notes":""},"creatives":[{"id":"creative-1","creativeId":"family-1","parentVersionId":"","versionNo":1,"turnId":"turn-1","productId":"product-1","sessionId":"session-1","outline":{"title":"先让结果出现","type":"悬念开场","hook":"先让杯子稳稳落在桌面，再让手入镜。","development":"镜头沿杯身推近，展示单手开盖。","ending":"手离开画面，杯子停在桌边。","visualNotes":"近景、自然光，一镜到底。","productFit":"对应已确认卖点：杯盖可单手开启。","tags":["悬念开场","近景"],"evidenceIds":["ev-1"],"innovationNotes":"用结果先行替代产品直给。","uncertainty":"未验证桌面是否平整。","segments":[],"claimRefs":["fact-1"]},"userInstruction":"给折叠水杯写一个 15 秒创意","model":"test-model","status":"succeeded","saved":false,"createdAt":"2026-05-06T08:00:00Z","evidence":[{"id":"ev-1","evidenceType":"case","sourceId":"case-1","revision":2,"chunkId":"chunk-1","excerptHash":"h","sourceRole":"manual","field":"hook","purpose":"开场借鉴","startRune":0,"endRune":10,"quote":"先让结果出现，再揭晓产品。","sourceTitle":"桌面折叠挑战"}]}],"references":[{"id":"ref-1","turnId":"turn-1","sourceKind":"case","sourceId":"case-1","revision":2,"title":"桌面折叠挑战","pinned":true,"supplied":true,"used":true,"sourceRole":"manual","unusedReason":"","quote":"先让结果出现，再揭晓产品。","chunkId":"chunk-1","startRune":0,"endRune":10},{"id":"ref-2","turnId":"turn-1","sourceKind":"wiki","sourceId":"wiki-1","revision":2,"title":"结果先行的开场","pinned":false,"supplied":true,"used":false,"sourceRole":"auto","unusedReason":"模型未在大纲中采用","quote":"结果先行。","chunkId":"chunk-2","startRune":0,"endRune":5}],"createdAt":"2026-05-06T08:00:00Z","updatedAt":"2026-05-06T08:00:00Z"}],"pins":[{"sourceKind":"case","sourceId":"case-1","revision":2,"title":"桌面折叠挑战"}]},"creative":{"id":"creative-1","creativeId":"family-1","parentVersionId":"","versionNo":1,"turnId":"turn-1","productId":"product-1","sessionId":"session-1","outline":{"title":"先让结果出现","type":"悬念开场","hook":"先让杯子稳稳落在桌面，再让手入镜。","development":"镜头沿杯身推近，展示单手开盖。","ending":"手离开画面，杯子停在桌边。","visualNotes":"近景、自然光，一镜到底。","productFit":"对应已确认卖点：杯盖可单手开启。","tags":["悬念开场","近景"],"evidenceIds":["ev-1"],"innovationNotes":"用结果先行替代产品直给。","uncertainty":"未验证桌面是否平整。","segments":[],"claimRefs":["fact-1"]},"userInstruction":"给折叠水杯写一个 15 秒创意","model":"test-model","status":"succeeded","saved":false,"createdAt":"2026-05-06T08:00:00Z","evidence":[{"id":"ev-1","evidenceType":"case","sourceId":"case-1","revision":2,"chunkId":"chunk-1","excerptHash":"h","sourceRole":"manual","field":"hook","purpose":"开场借鉴","startRune":0,"endRune":10,"quote":"先让结果出现，再揭晓产品。","sourceTitle":"桌面折叠挑战"}]}}

function findBrowser() {
  const candidates = [process.env.A23_BROWSER, 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe', 'C:/Program Files/Microsoft/Edge/Application/msedge.exe', 'C:/Program Files/Google/Chrome/Application/chrome.exe'].filter(Boolean)
  const found = candidates.find((p) => fs.existsSync(p))
  if (!found) throw new Error('No Chromium/Edge executable found; set A23_BROWSER')
  return found
}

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

function round(n) { return Math.round(n * 100) / 100 }
function rectOf(r) { return { left: round(r.left), top: round(r.top), right: round(r.right), bottom: round(r.bottom), width: round(r.width), height: round(r.height) } }

async function setupBridge(page) {
  await page.addInitScript((data) => {
    const ok = v => ({ ok: true, data: v })
    const fail = (message, code) => ({ ok: false, error: { code: code || 'INVALID_INPUT', message, retryable: false } })
    const bridge = {
      GetHealth: () => ({ status: 'ready', version: '1.3.1', schemaVersion: 3, dataDir: 'C:/Users/Test/AppData/Local/ViralMind' }),
      ProductList: () => ok([data.product]), ProductGet: () => ok(data.product),
      SettingsGet: () => ok(data.settings), SettingsSave: s => ok(s),
      StudioSessions: () => ok([data.sessionSummary]), StudioSession: () => ok(data.detail),
      StudioCreativeVersions: () => ok([data.creative]),
      StudioCreativeSetSaved: (id, saved) => ok(Object.assign({}, data.creative, { saved })),
      StudioSetPins: (sid, pins) => ok(pins.map(p => p.sourceKind === 'case' ? { sourceKind: 'case', sourceId: p.sourceId, revision: 2, title: '桌面折叠挑战' } : { sourceKind: 'wiki', sourceId: p.sourceId, revision: 2, title: '结果先行的开场' })),
      StudioIterationDirections: () => ok(data.directions),
      StudioCreativeCompare: () => ok(data.compare),
      StudioCreativeFeedbackList: () => ok(data.feedbacks),
      StudioCreativeFeedbackAdd: input => ok(Object.assign({ id: 'fb-new', versionId: 'creative-1', note: '', observedAt: new Date().toISOString(), createdAt: new Date().toISOString() }, input)),
      StudioCreativeFeedbackDelete: () => ok(null),
      StudioCreativeIterate: () => fail('not expected in DPI smoke'), StudioTurn: () => fail('not expected in DPI smoke'),
      ProfileGet: () => ok(data.profile),
      CaseList: () => ok([data.caseItem]), WikiList: () => ok([data.wikiItem]),
      CaseGet: () => fail('no detail', 'NOT_FOUND'), WikiGet: () => fail('no detail', 'NOT_FOUND'),
      CaseAnalysisGet: () => fail('暂无有效分析。', 'NOT_FOUND'),
      AnalysisCategories: () => ok(data.analysisCategories), WikiCategories: () => ok(data.wikiCategories),
      ReviewList: () => ok([data.reviewSummary]), ReviewGet: () => ok(data.reviewDetail),
      ReviewPreview: () => ok(data.reviewPreview), ReviewStart: () => ok(data.reviewDetail),
      ReviewPause: () => ok(null), ReviewResume: () => ok(null), ReviewCancel: () => ok(null), ReviewRetryFailed: () => ok(data.reviewDetail),
      TaskList: () => ok(data.tasks), TaskPause: () => ok(null), TaskResume: () => ok(null), TaskCancel: () => ok(null), TaskRetry: () => ok(null),
      BackupList: () => ok([data.backupFile]), BackupPending: () => ok({ pending: false }), BackupInspect: () => ok(data.manifest), BackupPrepareRestore: () => ok(data.manifest),
      BackupCreate: () => ok({ path: 'C:/ViralMind/backups/new.zip', size: 34567, sha256: 'abcdefabcdef', fileCount: 2, schemaVersion: 3, createdAt: '2026-05-06T09:00:00Z' }),
    }
    window.go = { main: { App: new Proxy(bridge, { get(t, p) { if (p in t) return t[p]; return () => ok(null) } }) } }
  }, DATA)
}

async function measure(page) {
  return page.evaluate(() => {
    const r = (sel) => { const el = document.querySelector(sel); if (!el) return null; const b = el.getBoundingClientRect(); return { left: b.left, top: b.top, right: b.right, bottom: b.bottom, width: b.width, height: b.height } }
    const sidebar = r('.app-sidebar'), main = r('.app-main'), stage = r('.stage'), rail = r('.desk-rail'), topbar = r('.app-topbar')
    const html = document.documentElement, body = document.body
    return {
      innerWidth: window.innerWidth, innerHeight: window.innerHeight, dpr: window.devicePixelRatio,
      htmlClientWidth: html.clientWidth, htmlScrollWidth: html.scrollWidth, bodyScrollWidth: body.scrollWidth,
      htmlScrollHeight: html.scrollHeight, bodyScrollHeight: body.scrollHeight,
      sidebar, main, stage, rail, topbar,
      css: { left: getComputedStyle(document.documentElement).getPropertyValue('--left').trim(), right: getComputedStyle(document.documentElement).getPropertyValue('--right').trim() },
      mainContent: r('#main-content'),
      visible: { sidebar: !!sidebar, stage: !!stage, rail: !!rail, railDisplay: rail ? getComputedStyle(document.querySelector('.desk-rail')).display : null },
    }
  })
}

function assess(size, dpr, m, png) {
  const [w, h] = size
  const issues = []
  if (m.innerWidth !== w || m.innerHeight !== h) issues.push('viewport mismatch')
  if (Math.abs(m.dpr - dpr) > 0.001) issues.push('DPR mismatch: ' + m.dpr)
  if (m.htmlScrollWidth > w || m.bodyScrollWidth > w) issues.push('horizontal overflow: ' + m.htmlScrollWidth + '/' + m.bodyScrollWidth + ' > ' + w)
  if (!m.sidebar || !m.stage || !m.rail) issues.push('missing three-column element(s)')
  if (m.sidebar && (m.sidebar.left < -0.5 || Math.abs(m.sidebar.left) > 0.5)) issues.push('sidebar not at left edge')
  if (m.sidebar && m.main && m.main.left < m.sidebar.right - 0.5) issues.push('main overlaps sidebar')
  if (m.stage && m.rail && m.stage.right > m.rail.left + 0.5) issues.push('stage overlaps rail')
  if (m.rail && (m.rail.right > w + 0.5 || m.rail.left < 0)) issues.push('rail outside viewport')
  if (m.stage && (m.stage.width < 400)) issues.push('stage too narrow: ' + m.stage.width)
  if (m.rail && m.rail.width < 260) issues.push('rail too narrow: ' + m.rail.width)
  if (png.width !== Math.round(w * dpr) || png.height !== Math.round(h * dpr)) issues.push('screenshot pixel dimensions mismatch: ' + JSON.stringify(png))
  return issues
}

async function main() {
  fs.mkdirSync(SHOTS, { recursive: true }); fs.mkdirSync(EVID, { recursive: true })
  const server = await startStaticServer()
  const browser = await chromium.launch({ executablePath: findBrowser(), headless: true, args: ['--no-sandbox'] })
  const results = [], errors = []
  try {
    for (const size of SIZES) {
      const [w, h] = size
      for (const dpr of DPFS) {
        const context = await browser.newContext({ viewport: { width: w, height: h }, deviceScaleFactor: dpr })
        const page = await context.newPage()
        const pageErrors = []
        page.on('console', msg => { if (msg.type() === 'error') pageErrors.push('console: ' + msg.text()) })
        page.on('pageerror', err => pageErrors.push('pageerror: ' + err.message))
        await setupBridge(page)
        await page.goto('http://' + HOST + ':' + PORT + '/#/', { waitUntil: 'domcontentloaded' })
        await page.getByText('桌面折叠创意').first().waitFor()
        await page.locator('[aria-label="打开会话：桌面折叠创意"]').click()
        await page.getByText('已分析 6 / 10').waitFor()
        await page.waitForTimeout(250)
        const m = await measure(page)
        const dprTag = dpr === 1 ? '100' : '125'
        const file = 'a23-workspace-' + w + 'x' + h + '-dpr' + dprTag + '.png'
        const shot = path.join(SHOTS, file)
        await page.screenshot({ path: shot })
        const png = pngDimensions(shot)
        const issues = assess(size, dpr, m, png)
        if (pageErrors.length) issues.push(...pageErrors)
        results.push({ viewport: { width: w, height: h }, dpr, screenshot: file, screenshotPixels: png, issues, metrics: m, consoleErrors: pageErrors })
        console.log(JSON.stringify({ viewport: w + 'x' + h, dpr, screenshotPixels: png, issues, sidebar: m.sidebar && m.sidebar.width, stage: m.stage && m.stage.width, rail: m.rail && m.rail.width, scrollWidth: m.htmlScrollWidth, innerWidth: m.innerWidth }))
        await context.close()
      }
    }
  } finally {
    await browser.close(); server.close()
  }
  fs.writeFileSync(path.join(EVID, 'A23-dpi-measurements.json'), JSON.stringify({ generatedAt: new Date().toISOString(), script: 'frontend/e2e/a23-dpi-static-bridge.cjs', sizes: SIZES, dpfs: DPFS, results }, null, 2))
  const bad = results.filter(r => r.issues.length)
  console.log('TOTAL', results.length, 'FAILED', bad.length)
  if (bad.length) process.exitCode = 1
}

main().catch(err => { console.error(err); process.exit(1) })