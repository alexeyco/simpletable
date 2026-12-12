#!/usr/bin/env node
// Verifies that the behavior specifications follow the house spec format:
// docs/spec/index.md (the index), every docs/spec/<capability>.md, and the
// glossary the index links to. Prints one `spec-check: <path>:<line>: <problem>`
// line per problem and exits 1 when there is at least one; otherwise prints
// `spec-check: ok` and exits 0. Runs from the repository root with Node
// built-ins only.
import fs from "node:fs";
import path from "node:path";

const root = process.cwd();
const specDir = path.join(root, "docs", "spec");
const problems = [];
const fail = (file, line, message) => problems.push(`${file}:${line}: ${message}`);
const rel = (p) => path.relative(root, p);
const read = (p) => fs.readFileSync(p, "utf8").split("\n");
// Every specification file: all Markdown under docs/spec/ except the index.
const capabilityFiles = () =>
  fs.readdirSync(specDir).filter((x) => x !== "index.md" && x.endsWith(".md")).sort();

const NORMATIVE = /\b(SHALL|MUST)\b/;
const NON_NORMATIVE = /\b(should|may|might|could|optionally|recommended?)\b/i;
// A qualified identifier names the repository's own code: a lowercase owner and
// an uppercase member, as in `strings.TrimSpace`. GitHub Actions expressions
// (`secrets.X`) and version placeholders (`vX.Y.Z`) are not code.
const QUALIFIED = /\b(?!(?:secrets|github|env|inputs|steps|needs|matrix|vars|jobs?)\.)[a-z_][a-z0-9_]*\.[A-Z][A-Za-z0-9_]*/;
const FUNCTION_CALL = /`[a-z_][A-Za-z0-9_]*\(\)`/;
const SOURCE_CITATION = /\.(rs|ts|mjs|toml|yml|yaml|json|sh|md|lock):\d/;
const PREFIXED = /^(Requirement|Scenario):/i;
const outsideCode = (line) => line.replace(/`[^`]*`/g, "");

// True for the delimiter lines of a fenced block and everything inside them. A
// fence closes only with a line of the same character and at least its length,
// so a three-backtick block can sit inside a four-backtick one.
const fenceFlags = (lines) => {
  let open = null;
  return lines.map((l) => {
    const m = l.match(/^\s*(`{3,}|~{3,})/);
    if (!open && m) { open = m[1]; return true; }
    if (open && new RegExp("^\\s*" + open[0] + "{" + open.length + ",}\\s*$").test(l)) { open = null; return true; }
    return open !== null;
  });
};

const checkText = (file, line, i, where) => {
  if (QUALIFIED.test(line)) fail(file, i + 1, `${where} names a qualified identifier`);
  if (FUNCTION_CALL.test(line)) fail(file, i + 1, `${where} names a function call`);
  if (SOURCE_CITATION.test(outsideCode(line))) fail(file, i + 1, `${where} cites a source line`);
};

const checkCapability = (file, lines) => {
  const fenced = fenceFlags(lines);
  if (!/^# \S/.test(lines[0] ?? "")) fail(file, 1, "needs a level-one title on the first line");
  const sections = [];
  let titles = 0;
  lines.forEach((l, i) => {
    if (fenced[i]) return;
    if (l.startsWith("# ")) titles++;
    else if (l.startsWith("## ")) sections.push({ name: l.slice(3).trim(), line: i });
  });
  if (titles !== 1) fail(file, 1, `has ${titles} level-one headings, expected 1`);
  const order = ["Purpose", "Global Constraints", "Requirements", "Out of Scope"];
  const names = sections.map((s) => s.name);
  for (const s of ["Purpose", "Global Constraints", "Requirements"]) {
    if (!names.includes(s)) fail(file, 1, `missing section "## ${s}"`);
  }
  for (const n of names) if (!order.includes(n)) fail(file, 1, `unknown section "## ${n}"`);
  const ranks = names.map((n) => order.indexOf(n));
  if (ranks.some((r, i) => i > 0 && r <= ranks[i - 1])) fail(file, 1, `sections out of order: ${names.join(", ")}`);
  for (const s of sections.filter((x) => x.name !== "Requirements" && x.name !== "Out of Scope")) {
    const next = sections.find((x) => x.line > s.line)?.line ?? lines.length;
    if (!lines.slice(s.line + 1, next).some((l) => l.trim() !== "")) fail(file, s.line + 1, `section "## ${s.name}" is empty`);
  }

  const req = sections.find((s) => s.name === "Requirements");
  if (!req) return;
  const end = sections.find((s) => s.line > req.line)?.line ?? lines.length;
  let current = null;
  let scenario = null;
  const finishScenario = () => {
    if (scenario && (scenario.whenLine < 0 || scenario.thenLine < 0 || scenario.whenLine > scenario.thenLine)) {
      fail(file, scenario.line + 1, `scenario "${scenario.name}" needs WHEN (or GIVEN) before THEN`);
    }
    scenario = null;
  };
  const finishRequirement = () => {
    finishScenario();
    if (!current) return;
    const text = current.statement.join(" ");
    if (text.trim() === "") fail(file, current.line + 1, `requirement "${current.name}" has no statement`);
    else if (!NORMATIVE.test(text)) fail(file, current.line + 1, `requirement "${current.name}" does not use SHALL or MUST`);
    if (current.scenarios === 0) fail(file, current.line + 1, `requirement "${current.name}" has no scenario`);
    current = null;
  };
  for (let i = req.line + 1; i < end; i++) {
    const l = lines[i];
    if (fenced[i]) continue;
    if (l.startsWith("### ")) {
      finishRequirement();
      const name = l.slice(4).trim();
      if (PREFIXED.test(name)) fail(file, i + 1, `requirement heading "${name}" carries a Requirement: or Scenario: prefix`);
      current = { name, line: i, statement: [], scenarios: 0 };
    } else if (l.startsWith("#### ")) {
      if (!current) { fail(file, i + 1, `scenario "${l.slice(5).trim()}" sits outside a requirement`); continue; }
      finishScenario();
      const name = l.slice(5).trim();
      if (PREFIXED.test(name)) fail(file, i + 1, `scenario heading "${name}" carries a Requirement: or Scenario: prefix`);
      scenario = { name, line: i, whenLine: -1, thenLine: -1 };
      current.scenarios++;
    } else if (l.startsWith("#")) {
      fail(file, i + 1, "heading inside ## Requirements is neither a requirement (###) nor a scenario (####)");
    } else if (scenario) {
      if (/^\s*- \*\*(WHEN|GIVEN)\*\*/.test(l) && scenario.whenLine < 0) scenario.whenLine = i;
      if (/^\s*- \*\*THEN\*\*/.test(l) && scenario.thenLine < 0) scenario.thenLine = i;
      checkText(file, l, i, `scenario "${scenario.name}"`);
    } else if (current) {
      if (l.trim() === "") continue;
      current.statement.push(l);
      checkText(file, l, i, `requirement "${current.name}"`);
      if (NON_NORMATIVE.test(outsideCode(l))) {
        fail(file, i + 1, `requirement "${current.name}" uses a non-normative word (should, may, might, could, optionally, recommended)`);
      }
    } else if (l.trim() !== "") {
      fail(file, i + 1, "text under ## Requirements before the first requirement");
    }
  }
  finishRequirement();
};

const checkIndex = () => {
  const file = path.join(specDir, "index.md");
  if (!fs.existsSync(file)) { fail(rel(path.join(specDir, "index.md")), 1, "missing index"); return; }
  const lines = read(file);
  const text = lines.join("\n");
  if (!/^# \S/.test(lines[0] ?? "")) fail(rel(file), 1, "needs a level-one title on the first line");
  if (!/\]\(\.\.\/glossary\.md(?:#[^)]*)?\)/.test(text)) fail(rel(file), 1, "does not link the glossary");
  const oos = lines.indexOf("## Out of Scope");
  if (oos < 0) fail(rel(file), 1, 'missing section "## Out of Scope"');
  else if (!lines.slice(oos + 1).some((l) => /^- \S/.test(l))) fail(rel(file), oos + 1, "the Out of Scope list is empty");
  const listed = new Set();
  lines.forEach((l, i) => {
    const m = l.match(/^- \[[^\]]+\]\(([^)]+\.md)\)/);
    if (!m) return;
    listed.add(m[1]);
    if (!fs.existsSync(path.join(specDir, m[1]))) fail(rel(file), i + 1, `links a missing file ${m[1]}`);
  });
  if (listed.size === 0) fail(rel(file), 1, "has no list of capabilities");
  for (const f of capabilityFiles()) {
    const entry = rel(path.join(specDir, f));
    if (!listed.has(f)) { fail(entry, 1, "not listed in index.md"); continue; }
    if (!/^(?!\d\d-)[a-z0-9]+(?:-[a-z0-9]+)*\.md$/.test(f)) fail(entry, 1, "file name is not <kebab-case-capability>.md");
  }
};

const checkGlossary = () => {
  const file = path.join(root, "docs", "glossary.md");
  if (!fs.existsSync(file)) { fail(rel(file), 1, "missing glossary (linked from docs/spec/index.md)"); return; }
  const lines = read(file);
  if (!/^# \S/.test(lines[0] ?? "")) fail(rel(file), 1, "needs a level-one title on the first line");
  const names = [];
  lines.forEach((l, i) => {
    if (l.startsWith("|")) fail(rel(file), i + 1, "uses a table; glossary entries are a bullet list");
    if (l.startsWith("- ") && !/^- \*\*[^*]+\*\* — \S/.test(l)) fail(rel(file), i + 1, 'entry is not "- **Term** — definition"');
    const m = l.match(/^- \*\*([^*]+)\*\* — /);
    if (m) names.push([m[1], i + 1]);
  });
  names.forEach(([name, line], i) => {
    if (i > 0 && names[i - 1][0].toLowerCase() > name.toLowerCase()) fail(rel(file), line, `entry "${name}" is out of alphabetical order`);
  });
};

if (!fs.existsSync(specDir)) {
  console.error(`spec-check: ${rel(specDir)}: missing directory`);
  process.exit(1);
}
checkIndex();
for (const f of capabilityFiles()) {
  const file = path.join(specDir, f);
  checkCapability(rel(file), read(file));
}
checkGlossary();

for (const p of problems) console.error(`spec-check: ${p}`);
console.log(problems.length ? `spec-check: ${problems.length} problem(s)` : "spec-check: ok");
process.exit(problems.length ? 1 : 0);
