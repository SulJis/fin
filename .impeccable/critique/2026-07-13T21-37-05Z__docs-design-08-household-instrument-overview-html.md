---
target: "Image #1 / docs/design/08-household-instrument-overview.html"
total_score: 20
p0_count: 0
p1_count: 3
timestamp: 2026-07-13T21-37-05Z
slug: docs-design-08-household-instrument-overview-html
---
# Design Health Score

| # | Heuristic | Score | Key issue |
|---|---|---:|---|
| 1 | Visibility of System Status | 2 | Active navigation, sync, pagination, and pressed states are visible; form submissions close silently and chart updates are not announced. |
| 2 | Match System / Real World | 2 | Familiar language, but “Your position” does not define net worth, liquidity, inclusions, or valuation basis. |
| 3 | User Control and Freedom | 2 | Native dialogs can be dismissed, but no undo, reset, draft recovery, or recovery after silent submission is shown. |
| 4 | Consistency and Standards | 3 | Cohesive components and alignment; the icon-only intermediate sidebar breaks the labeled-navigation standard. |
| 5 | Error Prevention | 1 | Transaction and affordability forms lack critical constraints, assumptions, validation, and defaults. |
| 6 | Recognition Rather Than Recall | 3 | Most actions are labeled, but desktop creation/search rely on remembered shortcuts and compressed navigation loses labels. |
| 7 | Flexibility and Efficiency | 3 | Strong shortcuts and direct links; no bulk ledger controls and only limited table navigation. |
| 8 | Aesthetic and Minimalist Design | 2 | Calm but over-panelized; chart/trends duplicate information and the decorative grid dilutes focus. |
| 9 | Error Recovery | 0 | No preserved-value, validation, error, or actionable recovery state is represented. |
| 10 | Help and Documentation | 2 | Shortcut help exists; position, FX provenance, stale data, and affordability assumptions lack contextual explanation. |
| **Total** | | **20/40** | **Acceptable — significant improvements needed** |

# Anti-Patterns Verdict

**LLM assessment:** Narrow fail. The square controls, tactile states, tabular numbers, semantic colors, and dense alignment are intentional and credible. However, the composition still follows the generic finance-dashboard recipe: large balance, line chart, drivers, transaction table, and small goal/account panels. The two-axis decorative grid is also an explicit AI/Codex tell. The surface is polished, but not yet distinctive enough to fulfill “The Household Observatory” or the anti-reference against generic trackers.

**Deterministic scan:** 33 advisory findings in `docs/design/08-household-instrument-overview.html`: 28 `design-system-font-size` findings and 5 `design-system-color` findings. At least 17 are strong false positives: all five `#fff` values match documented `#ffffff`; nine `.75rem` values match documented `0.75rem`; and three `1rem` values match the title scale. `2.1rem` is plausibly acceptable as a responsive balance size. The credible residue is token drift across `.7`, `.72`, `.8125`, `.9375`, `1.05`, `1.0625`, `1.3125`, and `1.35rem`; the desktop balance at `2.5rem` exceeds DESIGN.md’s `2.25rem` headline maximum.

**Visual overlays:** No reliable overlay was available because the in-app browser connection returned `Browser is not available: iab`. Evidence came from the supplied 1440×1100 screenshot and direct source inspection.

# Overall Impression

The screen feels calm, precise, and unusually good at connecting movement to causes. It aligns with Fin’s long-term reporting and decision-support direction, but it depicts phase-7 reporting/investment capabilities while the roadmap prioritizes the core ledger. Treat it as a future north-star surface, not a reason to pull overview implementation ahead of reconciliation-quality data.

The biggest opportunity is to turn apparent precision into inspectable truth: define the headline metric, expose FX and freshness provenance, and make uncertainty visible. That shift would move the product from “well-made dashboard” to “trustworthy household observatory.”

# What’s Working

- **Financial scanning:** tabular numerals, aligned signs and amounts, explicit currency codes, and words/arrows alongside color make comparisons fast and legible.
- **Disciplined system:** square geometry, structural borders, restrained green, focus styling, semantic markup, native dialogs, reduced-motion support, and theme tokens fit the calibrated-instrument idea.
- **Cause-and-effect narrative:** annotated salary, utilities, market gain, and FX events answer “why did this move?” instead of using the chart as decoration.

# Cognitive Load

**5 of 8 checks fail: high cognitive load.** Grouping, one-thing-at-a-time scanning, and a narrowly sufficient visual hierarchy pass. Single focus, chunking, minimal choices, working-memory burden, and progressive disclosure fail. Nine flat navigation destinations, five chart periods, five shortcut hints, native-currency balances, EUR percentages, goal/account utilities, and duplicate chart/trend content are exposed simultaneously.

# Emotional Journey

The opening is calm and reassuring. Annotated causes are the emotional peak because they begin to explain the household’s reality. Trust drops when the user cannot determine what “position” includes, how currencies were converted, how fresh rates are, or whether data is missing. The lowest point is the “Can I afford this?” promise: it sounds definitive but the prototype collects too little information and produces no transparent result.

# Priority Issues

## [P1] The headline financial truth is not auditable

**Why it matters:** `€42,580.24` appears exact while its definition, included assets and liabilities, exchange-rate source/time, conversion method, and missing-rate behavior are absent. Native balances paired with EUR shares are easy to misread.

**Fix:** Rename it explicitly, for example “Net position in EUR.” Add compact provenance such as “Assets − liabilities · valued 31 May · ECB rates updated 09:42.” Show native and EUR-equivalent values together, define percentages, and surface stale/missing rates with an inspectable warning.

**Suggested command:** `$impeccable clarify`

## [P1] Core desktop actions are hidden behind recall

**Why it matters:** Recording activity is central, but “New transaction” and search only appear as keyboard hints on desktop. Shortcuts should accelerate visible actions, not substitute for discoverability.

**Fix:** Add a visible primary “New transaction” control and visible search/command entry to the top bar while retaining shortcuts.

**Suggested command:** `$impeccable layout`

## [P1] High-stakes and data-entry flows lack prevention and recovery

**Why it matters:** The transaction form omits account, currency, type, date, required-state, validation, success, and error behavior. The affordability flow implies advice without assumptions or evidence. Both silently close.

**Fix:** Use complete server-owned normal-form flows with inline validation, preserved values, success/error states, and undo where appropriate. Affordability must disclose liquidity horizon, obligations, safety buffer, exchange assumptions, uncertainty, and evidence.

**Suggested command:** `$impeccable harden`

## [P2] The overview is organized like a generic tracker

**Why it matters:** Repeated bordered panels, duplicate chart/trend content, nine flat nav destinations, and the decorative grid weaken the distinct advisory purpose.

**Fix:** Remove the decorative grid. Group navigation into task domains. Build the overview as a sequence: position and confidence → what changed and why → records needing attention → planning action. Merge chart annotations and Current trends unless each delivers distinct insight.

**Suggested command:** `$impeccable distill`

## [P2] Period and responsive chart behavior compromise information integrity

**Why it matters:** Period selection changes only the line and title; dates, axes, points, annotations, and accessible description remain May-specific. Mobile hides YTD/1Y and uses a 42rem horizontally scrolling SVG.

**Fix:** Bind the entire chart model to period selection, including accessible summaries. Put overflow periods in a labeled menu and provide a responsive summary rather than requiring horizontal chart exploration.

**Suggested command:** `$impeccable adapt`

# Persona Red Flags

**Alex — power user:** The shortcut rail is excellent, but there is no bulk transaction handling, page-size/filter control, or direct pagination. Entire rows look clickable to mouse users while only the nested description link is keyboard-operable. Search is efficient only after memorization.

**Sam — keyboard/screen-reader/low-vision:** Semantic foundations are strong. At the compressed breakpoint, sidebar text is removed and the SVG-only links have no `aria-label`, leaving inaccessible navigation names. Chart changes are not announced and leave stale descriptive content. The profile menu does not move focus into the opened menu. Clickable-looking rows expose unequal mouse and keyboard affordances.

**Jordan — first-timer:** “Position,” “reporting context,” “drivers,” and “FX impact” are unexplained. The core creation action is not visible on desktop. EUR totals, native balances, and percentages appear contradictory without conversion context. The affordability promise sounds definitive despite insufficient inputs.

# Minor Observations

- Current trends largely repeats chart annotations.
- “Local data · Synced” needs a date/time and scope, not only a green square.
- Inter and IBM Plex are named but not vendored with `@font-face`, so rendering varies by machine.
- The fixed May 2025 range can look current beside an undated sync status.
- The chart panel carries more vertical whitespace than its information requires.
- “Keep browsing” is less recognizable than “Cancel.”
- Positive/negative meaning is responsibly expressed through text/signs as well as color.

# Questions to Consider

- Is “position” net worth, liquid money, or purchasing capacity?
- What evidence could make this impossible to confuse with a generic finance tracker?
- Should a new household see all nine destinations before recording and reconciling its first month?
- If affordability cannot account for obligations, liquidity, exchange risk, and a safety buffer, should it be called a “scenario check”?
- Could duplicate panels collapse into one household conclusion explaining the month’s movement?
