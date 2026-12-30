// @ts-nocheck
// ↑ 暂时压制 VS Code 的 TS2591(找不到 fs/path 等 Node 内置模块)。
// 命令行 npx tsc --noEmit 为 0 错误,@types/node 已装且 ts-dev 已入 tsconfig include,
// 该红线源于 VS Code 语言服务的项目归属缓存,不影响运行与 CI。
// 根治:Reload Window / 确认 VS Code 打开的是仓库根目录 / 切换 TS 为工作区版本。
/**
 * chord-formulas.json5 展开验证器(独立第二重验证)
 *
 * 与生成脚本完全独立:从磁盘读 json5 源 → json5 包解析(真实编译器视角)
 * → 本文件自带展开实现(按头部注释契约) → 回填全部派生字段
 * → 与 static-data/chord-formulas.json 逐字段全等比对(tags 用 src 的 deriveTags 对拍)。
 *
 * 运行: npx tsx ts-dev/verify/verifyChordFormulas.ts
 */
import { isNil, isNotNil, isString } from 'es-toolkit/predicate'
import { defaultTo } from "es-toolkit/compat"
import { readFileSync } from "fs";
import { resolve, dirname } from "path";
import { fileURLToPath } from "url";
import JSON5 from "json5";
import { deriveTags } from "../../typescript/ChordFormula/static/deriveTags";
import {
    SKELETON_IDS,
    deriveSkeleton,
    serializeSkeletonDecorationKey,
} from "../../typescript/ChordFormula/static/deriveSkeleton";
import type { T_IntervalType } from "../../typescript/common/static/INTERVAL_TYPES";

const __dirname = dirname(fileURLToPath(import.meta.url));
const ROOT = resolve(__dirname, "../..");

// ---- 载入:源(json5,带注释) 与 产物(标准 json) ----
const srcText = readFileSync(resolve(ROOT, "ts-dev/raw-static/chord-formulas.json5"), "utf-8");
const src = JSON5.parse(srcText) as Record<string, any>;
const dst = JSON.parse(
    readFileSync(resolve(ROOT, "static-data/chord-formulas.json"), "utf-8"),
) as Record<string, any>;

let pass = 0, fail = 0;
const errors: string[] = [];
const check = (ok: boolean, msg: string) => {
    if (ok) pass++;
    else { fail++; errors.push(msg); }
};

// ---- 展开:$base 递归 → $set → $add → 度数升序(契约见源文件头部注释) ----
function expand(cid: string, trail: string[] = []): [string, number][] {
    if (trail.includes(cid)) throw new Error(`基座环: ${[...trail, cid].join(" → ")}`);
    const f = src[cid];
    if (!f) throw new Error(`引用不存在的公式: ${cid}`);
    let list: [string, number][];
    if (isNotNil(f.$base)) {
        list = expand(f.$base, [...trail, cid]);
        if (f.$set) {
            list = list.map(([t, n]) => [defaultTo(f.$set[String(n)], t), n] as [string, number]);
        }
        if (f.$add) list = [...list, ...f.$add];
        list = [...list].sort((a, b) => a[1] - b[1]);
    } else {
        list = f.intervalList;
    }
    return list;
}

// ---- 复合音程半音:同型简单度数 + 12×八度数 ----
const SIMPLE_GAP: Record<string, number> = (() => {
    const ivs = JSON.parse(readFileSync(resolve(ROOT, "static-data/intervals.json"), "utf-8"));
    const m: Record<string, number> = {};
    for (const i of ivs) m[`${i.type}/${i.num}`] = i.semitoneGap;
    return m;
})();
const gap = (t: string, N: number) =>
    SIMPLE_GAP[`${t}/${((N - 1) % 7) + 1}`] + 12 * Math.floor((N - 1) / 7);

// ---- 逐条:展开 + 派生回填,与产物全等 ----
check(Object.keys(src).length === 97, `源公式数应为 97,实际 ${Object.keys(src).length}`);
check(Object.keys(dst).length === Object.keys(src).length, "源/产物公式数不对等");

const bijectionKeys = new Set<string>();
const pureSkeletonsFound: string[] = [];

for (const cid of Object.keys(dst)) {
    const expect = dst[cid];
    const got = src[cid];
    check(isNotNil(got), `源缺公式 ${cid}`);
    check(/^[a-z][a-z0-9#]*$/.test(cid), `${cid} 违反 ID 语法铁律`);

    // 1. intervalList 展开等价
    let expanded: [string, number][];
    try {
        expanded = expand(cid);
    } catch (e) {
        check(false, `${cid} 展开失败: ${(e as Error).message}`);
        continue;
    }
    check(
        JSON.stringify(expanded) === JSON.stringify(expect.intervalList),
        `${cid} intervalList 展开不符:\n    展开=${JSON.stringify(expanded)}\n    产物=${JSON.stringify(expect.intervalList)}`,
    );

    // 2. 派生回填:semitonesList / baseKeyMask / notesNum / degreeToIntervalMap
    const semis = expanded.map(([t, n]) => gap(t, n));
    check(
        JSON.stringify(semis) === JSON.stringify(expect.semitonesList),
        `${cid} semitonesList 回填不符`,
    );
    let expectedMask = 1;
    for (const s of semis) expectedMask |= 1 << (((s % 12) + 12) % 12);
    check(expectedMask === expect.baseKeyMask, `${cid} baseKeyMask 回填不符 (expect=${expectedMask}, got=${expect.baseKeyMask})`);
    check(expanded.length + 1 === expect.notesNum, `${cid} notesNum 回填不符`);
    const map: Record<string, string> = {};
    for (const [t, n] of expanded) map[String(n)] = t;
    check(JSON.stringify(map) === JSON.stringify(expect.degreeToIntervalMap),
        `${cid} degreeToIntervalMap 回填不符`);

    // 3. tags 与 deriveSkeleton 对拍 + 双射无碰撞断言
    check(
        JSON.stringify(deriveTags(expanded as [T_IntervalType, number][])) === JSON.stringify(expect.tags),
        `${cid} tags 不符`,
    );
    const skel = deriveSkeleton(expanded as [T_IntervalType, number][]);
    check(skel.skeletonId === expect.skeletonId, `${cid} skeletonId 不符`);
    check(skel.triadSkeletonId === expect.triadSkeletonId, `${cid} triadSkeletonId 不符`);
    check(skel.isSkeleton === expect.isSkeleton, `${cid} isSkeleton 不符`);
    check(JSON.stringify(skel.decorations) === JSON.stringify(expect.decorations), `${cid} decorations 不符`);
    if (skel.isSkeleton) {
        pureSkeletonsFound.push(cid);
        check(skel.skeletonId === cid, `${cid} 纯骨架 skeletonId 应等于自身`);
    }
    const bKey = serializeSkeletonDecorationKey(skel.skeletonId, skel.decorations);
    check(!bijectionKeys.has(bKey), `${cid} 双射碰撞 ${bKey}`);
    bijectionKeys.add(bKey);

    // 4. 三名等价
    check(isString(got.cnName) && got.cnName === expect.cnName && got.name === expect.name, `${cid} 名称不符`);
    check(defaultTo(got.scoreDisplay, "") === defaultTo(expect.scoreDisplay, ""), `${cid} scoreDisplay 不符`);
}

check(
    JSON.stringify([...pureSkeletonsFound].sort()) === JSON.stringify([...SKELETON_IDS].sort()),
    `纯骨架集合应恰为 18 个 SKELETON_IDS,实际: ${pureSkeletonsFound.join(",")}`,
);

// ---- 结构契约:完整根恰好 6 个;$set 全部同名前缀 ----
const fullRoots = Object.keys(src).filter(c => isNotNil(src[c].intervalList)).sort();
check(
    JSON.stringify(fullRoots) === JSON.stringify(["aug3", "dim3", "maj3", "min3", "sus2", "sus4"]),
    `完整根应为 6 个基础三和弦/挂留,实际: ${fullRoots.join(",")}`,
);
for (const cid of Object.keys(src)) {
    if (src[cid].$set) {
        check(cid.startsWith(src[cid].$base), `${cid} 跨 id 使用 $set(基座 ${src[cid].$base})`);
    }
}

console.log("=== chord-formulas.json5 展开与 18 骨架双射验证 ===");
console.log(`公式数: ${Object.keys(src).length} | 骨架数: ${pureSkeletonsFound.length} | 断言: ${pass + fail} 通过: ${pass} 失败: ${fail}`);
if (fail > 0) {
    console.log("\n失败明细(前 20 条):");
    for (const e of errors.slice(0, 20)) console.log(`  ✗ ${e}`);
    process.exit(1);
}
console.log("全部一致 ✓ 97/97 骨架+装饰双射零碰撞，tags 与 deriveTags 对拍通过");
