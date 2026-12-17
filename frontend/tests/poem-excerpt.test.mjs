import assert from 'node:assert/strict'
import test from 'node:test'

import { selectPoemExcerpt } from '../src/utils/poem-excerpt.js'

test('两联绝句默认挑选最具代表性的后联一句，并允许展开阅读全诗', () => {
  const excerpt = selectPoemExcerpt([
    '床前明月光，疑是地上霜。',
    '举头望明月，低头思故乡。',
  ])
  assert.deepEqual(excerpt.lines, ['举头望明月，低头思故乡。'])
  assert.deepEqual(excerpt.indices, [1])
  assert.equal(excerpt.totalLines, 2)
  assert.equal(excerpt.hasMore, true)
})

test('四行单句绝句与元曲按完整句成对摘取 2 行，不在逗号处截断', () => {
  const qu = selectPoemExcerpt([
    '枯藤老树昏鸦，',
    '小桥流水人家，',
    '古道西风瘦马。',
    '夕阳西下，',
    '断肠人在天涯。',
  ])
  assert.deepEqual(qu.lines, ['夕阳西下，', '断肠人在天涯。'])
  assert.deepEqual(qu.indices, [3, 4])
  assert.equal(qu.hasMore, true)

  const jueju = selectPoemExcerpt([
    '床前明月光，',
    '疑是地上霜。',
    '举头望明月，',
    '低头思故乡。',
  ])
  assert.deepEqual(jueju.lines, ['举头望明月，', '低头思故乡。'])
  assert.deepEqual(jueju.indices, [2, 3])
  assert.equal(jueju.hasMore, true)
})

test('律诗与长排律优先挑选对仗工整的颔颈联或意象名句', () => {
  const lvshi = selectPoemExcerpt([
    '下苑他年未可追，西州今日忽相期。',
    '水亭暮雨寒犹在，罗荐春香暖不知。',
    '舞蝶殷勤收落蘂，佳人惆怅卧遥帷。',
    '章台街里芳菲伴，且问宫腰损几枝。',
  ])
  assert.equal(lvshi.lines.length, 1)
  assert.ok(
    lvshi.indices[0] === 1 || lvshi.indices[0] === 2,
    `律诗应优先取颔联或颈联，实际下标 ${lvshi.indices[0]}: ${lvshi.lines[0]}`,
  )
  assert.equal(lvshi.hasMore, true)

  const pailv = selectPoemExcerpt([
    '授钺辞金殿，承恩恋玉墀。',
    '登坛汉主用，讲德蜀人思。',
    '副相韩安国，黄门向子期。',
    '刀州重入梦，剑阁再题词。',
    '春草连青绶，晴花间赤旗。',
    '山莺朝送酒，江月夜供诗。',
    '许国分忧日，荣亲色养时。',
    '苍生望已久，来去不应迟。',
  ])
  assert.deepEqual(pailv.lines, ['山莺朝送酒，江月夜供诗。'])
  assert.equal(pailv.hasMore, true)
})

test('宝塔诗自动跳过开头极短字句，挑选有完整意象的经典句', () => {
  const baota = selectPoemExcerpt([
    '愁。',
    '知不。',
    '空白头。',
    '心事惊秋。',
    '归兴满沧洲。',
    '貂蝉虽出兜鍪。',
    '功名有愧黑貂裘。',
    '夷齐与盗跖总荒丘。',
    '无非蘧蘧栩栩梦庄周。',
    '空教笑倒江上烟雨汀鸥。',
    '一琴一剑一童一鹤一茶瓯。',
    '自不须苦苦高卧元龙百尺楼。',
    '著眼看翻云覆雨处豪杰总成羞。',
    '牙旗金甲蹇驴破帽穷通一任前修。',
    '五湖千万顷明月则尽可棹歌横钓舟。',
  ])
  assert.ok(baota.lines.length >= 1 && baota.lines.length <= 2)
  assert.ok(baota.indices[0] >= 5, `不应摘取开头极短句，实际选到: ${baota.lines.join(' / ')}`)
  assert.ok(baota.lines.every((l) => l.length >= 6))
  assert.equal(baota.hasMore, true)
})

test('宋词长短句优先完整结拍或成对短句，避开夹注行', () => {
  const ci = selectPoemExcerpt([
    '岸柳可藏鸦。',
    '路转溪斜。',
    '忘机鸥鹭立汀沙。',
    '咫尺锺山迷望眼，一半云遮。',
    '临水整乌纱。',
    '两鬓苍华。',
    '故乡心事在天涯。',
    '几日不来春便老，开尽桃花。',
  ])
  assert.ok(ci.lines.length >= 1 && ci.lines.length <= 2)
  assert.ok(ci.lines.includes('几日不来春便老，开尽桃花。'))
  assert.equal(ci.hasMore, true)

  const taoyuan = selectPoemExcerpt([
    '夜来一夜东风暖。',
    '春到桃腮柳眼。',
    '对景可堪肠断。',
    '强把愁眉展。',
    '花期惹起归期念。',
    '前事从头忖遍。',
    '凝想水遥山远。',
    '空结相思怨。',
  ])
  assert.equal(taoyuan.lines.length, 2)
  assert.deepEqual(taoyuan.lines, ['凝想水遥山远。', '空结相思怨。'])
  assert.equal(taoyuan.hasMore, true)

  const withNote = selectPoemExcerpt([
    '（按：此首一作张籍诗，见《全唐诗》卷382。）',
    '红叶可怜秋，不寄相思字。',
    '芙蓉羞粉香，倚竹窥烟霁。',
  ])
  assert.deepEqual(withNote.lines, ['红叶可怜秋，不寄相思字。'])
})

test('空内容、单行与两行短单句安全兜底且不展示无效展开按钮', () => {
  assert.deepEqual(selectPoemExcerpt([]), {
    indices: [],
    lines: [],
    totalLines: 0,
    hasMore: false,
  })

  const single = selectPoemExcerpt(['', '  春眠不觉晓，处处闻啼鸟。 ', ''])
  assert.deepEqual(single, {
    indices: [1],
    lines: ['春眠不觉晓，处处闻啼鸟。'],
    totalLines: 1,
    hasMore: false,
  })

  const twoShort = selectPoemExcerpt(['床前明月光，', '疑是地上霜。'])
  assert.deepEqual(twoShort, {
    indices: [0, 1],
    lines: ['床前明月光，', '疑是地上霜。'],
    totalLines: 2,
    hasMore: false,
  })
})
