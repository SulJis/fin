---
name: Fin
description: A calm working ledger for understanding and acting on personal finances.
colors:
  neutral-ground: "#f5f6f4"
  clear-surface: "#ffffff"
  quiet-surface: "#eef1ed"
  ledger-ink: "#1f2823"
  secondary-ink: "#56615b"
  hairline: "#d5d9d5"
  structural-line: "#a8b0aa"
  instrument-green: "#3f6b56"
  instrument-green-strong: "#2e5a45"
  instrument-green-soft: "#dfe9e2"
  positive: "#39704a"
  negative: "#a44b43"
  warning: "#9a6a27"
  dark-ground: "#171817"
  dark-surface: "#202320"
  dark-ink: "#f5f6f4"
  dark-instrument-green: "#69a185"
typography:
  headline:
    fontFamily: "IBM Plex Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "2.25rem"
    fontWeight: 700
    lineHeight: 1.08
    letterSpacing: "-0.04em"
  body:
    fontFamily: "IBM Plex Sans, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.45
  label:
    fontFamily: "IBM Plex Mono, SFMono-Regular, Consolas, monospace"
    fontSize: "0.66rem"
    fontWeight: 750
    lineHeight: 1.2
    letterSpacing: "0.03em"
  scale:
    display: "2.25rem"
    display-compact: "2rem"
    headline: "1.75rem"
    section: "1.4rem"
    subhead: "1.2rem"
    title: "1rem"
    root-wide: "1.125rem"
    body: "0.875rem"
    navigation: "0.8125rem"
    metadata: "0.78rem"
    label: "0.75rem"
    compact: "0.72rem"
    supporting: "0.7rem"
    instrument: "0.66rem"
    micro: "0.65rem"
    micro-small: "0.64rem"
rounded:
  control: "2px"
  overlay: "4px"
spacing:
  1: "0.25rem"
  2: "0.5rem"
  3: "0.75rem"
  4: "1rem"
  5: "1.5rem"
  6: "2rem"
components:
  button-primary:
    backgroundColor: "{colors.instrument-green}"
    textColor: "#ffffff"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "0.42rem 0.7rem"
    height: "2rem"
  button-quiet:
    backgroundColor: "{colors.clear-surface}"
    textColor: "{colors.ledger-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "0.42rem 0.7rem"
    height: "2rem"
  field:
    backgroundColor: "{colors.clear-surface}"
    textColor: "{colors.ledger-ink}"
    rounded: "{rounded.control}"
    padding: "0.45rem 0.55rem"
    height: "2.25rem"
  panel:
    backgroundColor: "{colors.clear-surface}"
    textColor: "{colors.ledger-ink}"
    rounded: "{rounded.control}"
    padding: "1rem"
---

# Design System: Fin

## Overview

**Creative North Star: "The Working Ledger"**

Fin should feel like a ledger made comfortable for daily work: trustworthy enough to inspect closely, quick enough to update without ceremony, and clear enough to support a decision at a glance. Information is dense enough to explain reality, but hierarchy, alignment, and restrained color keep the interface calm. The system is precise and selectively tactile: controls visibly respond, content stays flat, numbers align, boundaries are purposeful, and the product never hides uncertainty behind decorative polish.

This file documents the working-ledger direction now used by the application shell and core ledgers. Light and near-black themes are durable requirements; future refinements may change the material character while preserving clarity, reliability, and the product's task-first component behavior.

Fin must never become gamified, resemble a generic tracker assembled from familiar dashboard patterns, imitate a banking app, or position itself visually as a “YNAB killer.”

**Key Characteristics:**

- Dense but breathable financial information
- Strong alignment and tabular numerals
- Restrained semantic color
- Precise, tactile controls
- Responsive structures rather than shrunken desktop layouts
- Light, near-black, and future custom themes driven by semantic tokens

## Colors

The current palette pairs neutral light surfaces with a calibrated instrument green. Dark mode reverses the value structure without introducing neon accents.

### Primary

- **Instrument Green** (`#3f6b56`, dark `#69a185`): primary actions, current selection, focus, and meaningful chart emphasis. It is a signal, never ambient decoration.
- **Instrument Green Soft** (`#dfe9e2`): selected and contextual backgrounds where the foreground still carries sufficient contrast.

### Neutral

- **Neutral Ground** (`#f5f6f4`): quiet application canvas without decorative texture.
- **Clear Surface** (`#ffffff`): tables, panels, forms, and other working surfaces.
- **Ledger Ink** (`#1f2823`): primary light-theme text.
- **Secondary Ink** (`#56615b`): supporting text that must retain a 4.5:1 contrast ratio.
- **Hairline** (`#d5d9d5`) and **Structural Line** (`#a8b0aa`): hierarchy through separation rather than ornamental shadows.
- **Dark Ground** (`#171817`), **Dark Surface** (`#202320`), and **Dark Ink** (`#f5f6f4`): dark-theme foundation.

### Tertiary

- **Positive** (`#39704a`), **Negative** (`#a44b43`), and **Warning** (`#9a6a27`): state and financial meaning only. Direction must also be expressed with labels, signs, or structure.

### Named Rules

**The Signal Rule.** Accent color is reserved for primary action, selection, focus, and data meaning; if it does not help a user act or interpret, remove it.

**The Theme Contract.** Components consume semantic roles. Light, near-black, and custom themes change token values, never component markup.

**The Surface Restraint Rule.** Tonal layers may suggest an instrument or record, but never use decorative grids, simulated fibers, or ornamental noise as a substitute for hierarchy.

**The Selective Tactility Rule.** Depth belongs to things a person can press. Financial content, tables, and panels remain flat so the interface feels responsive without becoming retro-themed.

## Typography

**Display Font:** locally hosted IBM Plex Sans (`IBM Plex Sans`, system sans-serif fallback)

**Body Font:** locally hosted IBM Plex Sans (`IBM Plex Sans`, system sans-serif fallback)

**Measurement Font:** locally hosted IBM Plex Mono (`IBM Plex Mono`, system monospace fallback)

**Character:** Plex Sans gives instructions, names, navigation, and workflows one calm human voice. Plex Mono is functional instrumentation for amounts, calendar markers, codes, and compact status metadata—not a terminal costume. Both are vendored with the application so the voice remains stable across platforms.

### Hierarchy

- **Headline** (700, up to `2.25rem`, `1.08`): page purpose and major financial conclusions; balanced wrapping and no tighter than `-0.04em` tracking.
- **Title** (700, `1rem`): local feature and record emphasis.
- **Body** (400, `0.875rem`, `1.45`): explanations and task copy, capped around 70 characters when prose runs long.
- **Section Label** (700, `0.75rem`, `0.06em`): sparse panel headings; uppercase only where compact scanning benefits.
- **Instrument Label** (700, `0.66rem`, `0.03em`): amounts, calendar markers, codes, and compact status metadata. Buttons and navigation stay in the sans family.
- **Financial Number** (monospace, tabular numerals and slashed zero): aligned balances, rates, and comparative figures.

### Named Rules

**The Instrument, Not Terminal Rule.** Monospace clarifies financial data and compact controls. It must never turn prose or the entire product into terminal cosplay.

**The Number Alignment Rule.** Comparable monetary values share alignment, precision, sign treatment, and tabular numeral settings.

## Elevation

The system is structurally flat. Lines, tonal layers, and controlled overlap establish hierarchy. The current tactile control shadow is deliberately hard-edged; broad shadow is limited to a true overlay such as the form drawer.

### Shadow Vocabulary

- **Tactile Control** (`inset 0 1px 0 var(--color-control-highlight), 1px 1px 0 var(--color-control-shadow)`): resting buttons only; active controls compress to an inset treatment.
- **Overlay Separation** (`-8px 0 24px rgb(0 0 0 / 22%)`): the slide-over drawer where physical separation from the page is semantically real.

### Named Rules

**The Structural Flatness Rule.** Panels and tables use borders or tonal change, never decorative floating-card shadows.

**The Earned Elevation Rule.** A shadow communicates pressability or overlay depth. If neither applies, it is forbidden.

## Components

Components are precise and tactile. Their shape stays compact, their states are visible, and their behavior remains familiar across themes and input methods.

### Buttons

- **Shape:** compact, nearly square corners (`2px`) with a shared `2.25rem` visual height; coarse-pointer contexts increase the hit area to `44px`.
- **Primary:** Instrument Green with white text and tactile hard-edged depth.
- **Hover / Focus:** small brightness response, a `2px` semantic focus outline, and no layout shift. Active state moves by one pixel and compresses the shadow.
- **Quiet:** working-surface background, clear edge, and the same tactile resting depth as primary controls.
- **Danger:** semantic negative fill and explicit destructive copy; never color alone.

**Shared Control Contract.** Buttons, pagination links, sidebar navigation, and compact row actions use the same edge, depth, focus, and pressed-state mechanics. Variants only change semantic color and emphasis.

### Chips

- **Style:** compact bordered status badges with a square indicator, mono label, and semantic foreground/background pairing.
- **State:** status meaning is written in text and may not rely on hue alone.

### Cards / Containers

- **Corner Style:** square or subtly softened (`0–2px`); no oversized radii.
- **Background:** Clear Surface over the theme ground.
- **Shadow Strategy:** flat by default; see Elevation.
- **Border:** Structural Line for panels, Hairline for internal divisions.
- **Internal Padding:** `0.75rem–1rem` for dense regions and `1.5rem` for focused or empty states.

### Inputs / Fields

- **Style:** Clear Surface, `1px` control edge, `2px` corners, and a restrained inset tactile cue.
- **Focus:** visible `2px` focus outline independent of border color.
- **Error / Disabled:** nearby written error with semantic color; disabled state reduces emphasis and preserves legibility.

### Navigation

Desktop uses one persistent light sidebar with the Fin mark, primary routes, a square profile control, and local-data status. Page identity and breadcrumbs live in the working surface rather than a global top bar. One adaptive page-heading component gives top-level routes a visible title and concise purpose, while detail and full-page form routes add linked ancestors above the still-visible title. Breadcrumbs are semantic paths: the current page is marked with `aria-current`, and ancestors remain keyboard-accessible links. Page actions share the heading row on wide screens and wrap below it on narrow screens. Overview-specific currency and period controls live in a local reporting toolbar below its heading instead of making every page carry a global top bar. At intermediate widths the sidebar compresses to icon navigation; mobile replaces it with fixed bottom navigation. Current location is expressed through `aria-current`, text contrast, surface treatment, and accent—not color alone.

### Financial Data Regions

Tables preserve meaningful headers, aligned amounts, and intentional horizontal scrolling when the data genuinely cannot reflow. The transaction ledger uses one restrained rule system and a tonal date gutter: each local calendar date occupies a larger row-spanning cell beside its transactions, with a stronger horizontal rule separating day groups and quieter hairlines separating entries within a day. Category and optional comment lead each entry, and running balance closes the financial columns. Row actions expose one Details control; destructive action belongs in the focused edit surface. Overview visualizations pair every graphical comparison with exact values and explanatory labels.

**The Ledger Rhythm Rule.** Use quiet hairlines within a day and one stronger full-width rule between days.

### Responsive Scale

The application keeps a 16px root scale through ordinary laptop widths and fluidly reaches 18px on expansive desktop displays. The working canvas is bounded at `104rem`; sidebar width, spacing, and controls scale in the same rhythm rather than leaving a fixed MacBook-sized interface isolated in a 4K viewport.

### Focused Drawer

Create and edit tasks use a native modal dialog as a right-side drawer on wide screens and a full-width surface on mobile. The underlying normal-form route remains complete without HTMX or JavaScript.

## Do's and Don'ts

### Do:

- **Do** answer the current financial position before exposing secondary controls.
- **Do** explain why totals changed through labels, comparisons, and inspectable underlying records.
- **Do** preserve precise financial alignment with tabular numerals and stable currency notation.
- **Do** make keyboard focus visible, keep touch targets usable, and honor reduced motion.
- **Do** build light, near-black, and custom themes by changing semantic tokens.
- **Do** make import, export, and data provenance feel dependable and inspectable.

### Don't:

- **Don't** use gamification, streaks, confetti, shame, or artificial urgency.
- **Don't** resemble a generic tracker assembled from interchangeable metric cards and dashboard templates.
- **Don't** imitate a banking app or use promotional gloss to imply institutional authority.
- **Don't** position Fin as a “YNAB killer” in copy or visual rhetoric.
- **Don't** turn Japanese paper into a costume through decorative grids, simulated grain, or parchment clichés.
- **Don't** use terminal styling as an aesthetic shortcut; monospace must earn its place through data function.
- **Don't** use color as the only expression of gain, loss, warning, selection, or focus.
- **Don't** add oversized radii, glass surfaces, gradient text, side-stripe accents, or floating ghost cards.
