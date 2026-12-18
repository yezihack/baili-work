#!/usr/bin/env node
// Executable form of the repo's prose conventions.
// Every rule here replaced a sentence in an agent-facing Markdown file.
// Fails with a non-zero exit code and a human-readable list of violations.
import { readFileSync, readdirSync, existsSync } from 'node:fs'
import { join } from 'node:path'

const ROOT = process.cwd()
const errors = []
const note = (msg) => errors.push(msg)
const read = (p) => readFileSync(join(ROOT, p), 'utf8')

// 1. ADR naming, contiguous numbering, and explicit status/supersession.
const adrDir = join(ROOT, 'docs/adr')
const adrs = readdirSync(adrDir).filter((f) => /^\d{4}-[a-z0-9-]+\.md$/.test(f)).sort()
if (adrs.length === 0) note('ADR: no correctly named ADR found under docs/adr/')
adrs.forEach((f, i) => {
  const expected = String(i + 1).padStart(4, '0')
  if (!f.startsWith(expected)) note(`ADR: ${f} breaks contiguous numbering (expected ${expected}*)`)
  const body = read(join('docs/adr', f))
  if (!/^## Status\s*\n+\s*(accepted|proposed|deprecated|superseded)/m.test(body)) {
    note(`ADR: ${f} missing ## Status with accepted|proposed|deprecated|superseded`)
  }
  const supersededBy = body.match(/^superseded by\s+ADR-(\d{4})/im)
  if (supersededBy && !adrs.some((a) => a.startsWith(supersededBy[1]))) {
    note(`ADR: ${f} points to missing ADR-${supersededBy[1]}`)
  }
})

// 2. Single-context glossary invariant (replaces GLOSSARY-FORMAT.md prose).
if (existsSync(join(ROOT, 'GLOSSARY.md')) && existsSync(join(ROOT, 'GLOSSARY-MAP.md'))) {
  note('GLOSSARY: GLOSSARY.md and GLOSSARY-MAP.md must not coexist')
}

// 3. Canonical triage roles as a typed source of truth (replaces 5 copied tables).
const ROLES = ['needs-triage', 'needs-info', 'ready-for-agent', 'ready-for-human', 'wontfix']
const CATEGORIES = ['bug', 'enhancement']
const labelsPath = join(ROOT, 'configs/triage-labels.json')
if (!existsSync(labelsPath)) {
  note('triage: configs/triage-labels.json missing (single source of truth for labels)')
} else {
  const cfg = JSON.parse(read('configs/triage-labels.json'))
  for (const key of ['stateRoles', 'categories']) {
    if (!Array.isArray(cfg[key])) note(`triage: ${key} must be an array`)
  }
  const flat = [...(cfg.stateRoles ?? []), ...(cfg.categories ?? [])]
  for (const r of [...ROLES, ...CATEGORIES]) {
    if (!flat.includes(r)) note(`triage: canonical label ${r} missing from configs/triage-labels.json`)
  }
  for (const r of flat) {
    if (![...ROLES, ...CATEGORIES].includes(r)) note(`triage: unexpected label ${r} in configs/triage-labels.json`)
  }
}

// 4. Go <-> JS check-in rule parity (replaces "keep both sides in sync" prose in ADR-0004/0005).
const go = read('internal/game/model.go')
const js = read('frontend/src/utils/game-rules.js')
const goStages = {}
for (const m of go.matchAll(/CheckinStage(\w+)\s*=\s*"([^"]+)"/g)) goStages[m[2]] = m[1]
for (const key of Object.keys(goStages)) {
  const stem = goStages[key]
  const isBase = key === 'base'
  const stoneKey = `Checkin${stem}Stone`
  const culKey = `Checkin${stem}Cultivation`
  const stone = go.match(new RegExp(`${stoneKey}\\s+int64\\s*=\\s*(\\d+)`))
  const cul = go.match(new RegExp(`${culKey}\\s+int64\\s*=\\s*(\\d+)`))
  if (!stone || !cul) { note(`parity: Go constants missing for stage ${key}`); continue }
  // `base` is expressed as CHECKIN_BASE_* constants in JS, not a CHECKIN_STAGES entry.
  const jsBlock = isBase ? { 1: js } : js.match(new RegExp(`key:\\s*'${key}'([\\s\\S]{0,160})`))
  if (!jsBlock) { note(`parity: JS stage ${key} missing from CHECKIN_STAGES`); continue }
  const jsStone = isBase ? js.match(/CHECKIN_BASE_STONE\s*=\s*(\d+)/) : jsBlock[1].match(/stone:\s*(\d+)/)
  const jsCul = isBase ? js.match(/CHECKIN_BASE_CULTIVATION\s*=\s*(\d+)/) : jsBlock[1].match(/cultivation:\s*(\d+)/)
  if (!jsStone || Number(jsStone[1]) !== Number(stone[1])) note(`parity: stone mismatch for ${key} (Go=${stone[1]}, JS=${jsStone?.[1] ?? '?'})`)
  if (!jsCul || Number(jsCul[1]) !== Number(cul[1])) note(`parity: cultivation mismatch for ${key} (Go=${cul[1]}, JS=${jsCul?.[1] ?? '?'})`)
}

// 4b. Regression guard for the recurring agent error observed in the ablation:
//     replacing an existing assertion with a new one instead of adding alongside it.
//     Pin the pre-existing stage values and the original 4-stage total.
const EXISTING_STAGES = { Streak3: [4, 2], Milestone: [8, 4], Completion: [10, 5] }
for (const [stem, [stone, cul]] of Object.entries(EXISTING_STAGES)) {
  const s = go.match(new RegExp(`Checkin${stem}Stone\\s+int64\\s*=\\s*(\\d+)`))
  const c = go.match(new RegExp(`Checkin${stem}Cultivation\\s+int64\\s*=\\s*(\\d+)`))
  if (Number(s?.[1]) !== stone || Number(c?.[1]) !== cul) {
    note(`regression: existing stage ${stem} changed from ${stone}/${cul} to ${s?.[1]}/${c?.[1]}`)
  }
}
const checkinTest = read('internal/game/checkin_test.go')
if (!/CheckinStageBase,\s*CheckinStageStreak3,\s*CheckinStageMilestone,\s*CheckinStageCompletion\}?,\s*24,\s*12/.test(checkinTest)) {
  note('regression: original 4-stage 24/12 assertion was removed from internal/game/checkin_test.go; add new cases, do not replace existing ones')
}

// 5. Superseded guidance inside an ADR must carry an explicit supersession
//    marker, so an agent reading an old ADR cannot mistake it for current.
for (const f of adrs) {
  const body = read(join('docs/adr', f))
  const staleFormula = /基础 10 灵石 \+ 5 修为|每多连续一天 \+20%/.test(body)
  if (staleFormula && !/^superseded by\s+ADR-/im.test(body)) {
    note(`ADR: ${f} still states the superseded check-in formula without a 'superseded by ADR-NNNN' line`)
  }
}

// 6. Skill graph: every "Call the Skill tool with X" target must exist, and
//    model-invoked skills must be user-invoked only (experiment outcome).
const skillsDir = join(ROOT, '.codebuddy/skills')
if (existsSync(skillsDir)) {
  const skillNames = readdirSync(skillsDir).filter((d) => existsSync(join(skillsDir, d, 'SKILL.md')))
  for (const s of skillNames) {
    const body = read(`.codebuddy/skills/${s}/SKILL.md`)
    if (!/^disable-model-invocation:\s*true/m.test(body)) {
      note(`skill: ${s} is model-invoked; ablation showed no net gain, set disable-model-invocation: true`)
    }
    for (const m of body.matchAll(/Call the Skill tool (?:with|twice, for|for) "([^"]+)"/g)) {
      if (!skillNames.includes(m[1])) note(`skill: ${s} references missing skill ${m[1]}`)
    }
  }
}

// 7. Anti-regression: removed duplicate/orphan docs must stay removed.
for (const p of ['docs/dev-scripts.md', 'docs/agents/issue-tracker.md', 'docs/agents/triage-labels.md', 'docs/agents/domain.md']) {
  if (existsSync(join(ROOT, p))) note(`dupe: ${p} still exists (duplicated or orphaned; AGENTS.md no longer points to it)`)
}

// 8. Frontend performance & UI architecture guardrails (Poteto L2 permanent gates).
const indexHtml = read('frontend/index.html')
if (/fonts\.googleapis\.com|fonts\.gstatic\.com/.test(indexHtml)) {
  note('perf: frontend/index.html must not load external Google Fonts CDN')
}
const mainTs = read('frontend/src/main.ts')
if (/import\s+ElementPlus\s+from\s+['"]element-plus['"]/.test(mainTs)) {
  note('perf: frontend/src/main.ts must not globally import full ElementPlus; register on-demand in plugins/element-plus.ts')
}
if (/import\s+\*\s+as\s+ElementPlusIconsVue/.test(mainTs)) {
  note('perf: frontend/src/main.ts must not wildcard-import all ElementPlus icons')
}
if (/element-plus\/dist\/index\.css/.test(mainTs)) {
  note('perf: frontend/src/main.ts must not import full element-plus/dist/index.css')
}
const registryTs = read('frontend/src/views/registry.ts')
for (const m of registryTs.matchAll(/^import\s+(\w+)\s+from\s+['"]\.\/(\w+)\.vue['"]/gm)) {
  if (m[2] !== 'PlaceholderView') {
    note(`perf: frontend/src/views/registry.ts must lazy-load ${m[2]}.vue via defineAsyncComponent`)
  }
}
const indexCss = read('frontend/src/styles/index.css')
if (/backdrop-filter:\s*blur\(/i.test(indexCss)) {
  note('ui: frontend/src/styles/index.css must not reintroduce heavy backdrop-filter blur panels')
}
const agentsMd = read('AGENTS.md')
if (!/\*\*Browser Support:\*\*/.test(agentsMd)) {
  note('policy: AGENTS.md must retain the Browser Support policy')
}
const sidebarVue = read('frontend/src/components/layout/AppSidebar.vue')
if (/<TodoFocusCard[^>]*v-show=/.test(sidebarVue)) {
  note('ui: AppSidebar.vue must hide TodoFocusCard via :hidden prop (multi-root fragment ignores v-show)')
}

// 9. Health module & pluggable module parity guardrails (Poteto L2 permanent gates).
const goHealthModel = read('internal/health/model.go')
const jsHealthRules = read('frontend/src/utils/health-rules.js')
const goSoundPresets = [...goHealthModel.matchAll(/SoundPreset\w+\s*=\s*"([^"]+)"/g)].map((m) => m[1])
if (goSoundPresets.length !== 3) {
  note(`health: internal/health/model.go must define exactly 3 built-in sound presets, found ${goSoundPresets.length}`)
}
for (const preset of goSoundPresets) {
  if (!new RegExp(`id:\\s*'${preset}'`).test(jsHealthRules)) {
    note(`health: built-in sound preset '${preset}' missing from frontend/src/utils/health-rules.js`)
  }
}
for (const mode of ['none', 'video', 'all']) {
  if (!new RegExp(`value:\\s*'${mode}'`).test(jsHealthRules)) {
    note(`health: lock media mode '${mode}' missing from frontend/src/utils/health-rules.js`)
  }
}
const goHealthEngine = read('internal/health/engine.go')
if (!/if\s+e\.activeLock\.strictMode\s*\{\s*return\s+nil,\s*0,\s*ErrForcedRestActive/m.test(goHealthEngine)) {
  note('health: EmergencyUnlock in internal/health/engine.go must reject strictMode with ErrForcedRestActive')
}
const goHealthLockWin = read('internal/health/lock_windows.go')
if (!/whKeyboardLL\s*=\s*13/.test(goHealthLockWin) || !/procSetWindowsHookExW\.Call\(whKeyboardLL/.test(goHealthLockWin)) {
  note('health: internal/health/lock_windows.go must retain WH_KEYBOARD_LL global keyboard blocking for forced rest')
}
const goModCfg = read('internal/modules/config.go')
const tsSettings = read('frontend/src/types/settings.ts')
for (const m of goModCfg.matchAll(/^\s+\w+\s+=\s+"([a-z]+)"$/gm)) {
  const id = m[1]
  if (id === 'system') continue
  if (!new RegExp(`key:\\s*'${id}'`).test(tsSettings)) {
    note(`modules: pluggable module '${id}' in internal/modules/config.go missing from frontend/src/types/settings.ts MODULE_ITEMS`)
  }
}

// 10. Left sidebar navigation labels must not exceed 4 Chinese characters (equivalent width <= 8).
const previewTs = read('frontend/src/api/preview.ts')
const previewMenuBlock = previewTs.match(/export const PREVIEW_MENU:[\s\S]*?\r?\n\]\r?\n/)
if (!previewMenuBlock) {
  note('nav: could not locate PREVIEW_MENU in frontend/src/api/preview.ts')
} else {
  const navLabelWidth = (s) => [...s].reduce((sum, ch) => sum + (ch.codePointAt(0) < 0x80 ? 1 : 2), 0)
  for (const m of previewMenuBlock[0].matchAll(/\blabel:\s*'([^']+)'/g)) {
    const label = m[1]
    const w = navLabelWidth(label)
    if (w > 8) {
      note(`nav: PREVIEW_MENU label '${label}' exceeds max 4 Chinese chars (width ${w}/8)`)
    }
  }
}

// 11. Countdown module boundary guardrail (ADR-0011):
//     internal/countdown must stay strictly decoupled from internal/todo, internal/game, and internal/checkin.
const countdownDir = join(ROOT, 'internal/countdown')
if (existsSync(countdownDir)) {
  for (const file of readdirSync(countdownDir).filter((f) => f.endsWith('.go'))) {
    const src = read(join('internal/countdown', file))
    if (/baili-work\/internal\/(todo|game|checkin)"/.test(src)) {
      note(`boundary: internal/countdown/${file} must not import internal/todo, internal/game, or internal/checkin (ADR-0011)`)
    }
  }
}
const dashCountdownVue = join(ROOT, 'frontend/src/components/baili-work/DashboardCountdownCard.vue')
if (existsSync(dashCountdownVue)) {
  const src = read('frontend/src/components/baili-work/DashboardCountdownCard.vue')
  if (/repeat\(\s*auto-fill\s*,\s*minmax\(/.test(src)) {
    note('ui: DashboardCountdownCard.vue must use auto-fit (>=290px) rather than auto-fill so 1-2 imminent items do not crowd and truncate')
  }
}

// 12. Version single source of truth: all displayed versions must match frontend/package.json.
import { spawnSync } from 'node:child_process'
const versionCheck = spawnSync(process.execPath, [join(ROOT, 'scripts/sync-version.mjs'), '--check'], {
  cwd: ROOT,
  encoding: 'utf8',
})
if (versionCheck.status !== 0) {
  note(`version: ${(versionCheck.stderr || versionCheck.stdout).trim().replace(/\n/g, '; ')}`)
}

if (errors.length) {
  console.error(`check-conventions: ${errors.length} violation(s)`)
  for (const e of errors) console.error(`  - ${e}`)
  process.exit(1)
}
console.log(`check-conventions: OK (${adrs.length} ADRs, ${Object.keys(goStages).length} check-in stages checked)`)
