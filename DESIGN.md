---
name: Fin
description: A precise household observatory for understanding and acting on personal finances.
colors:
  paper-ground: "#f1eee7"
  clear-surface: "#fffdf8"
  quiet-surface: "#e8e2d7"
  ledger-ink: "#24231f"
  secondary-ink: "#706a60"
  hairline: "#d1cabd"
  structural-line: "#948b7e"
  near-black-navigation: "#252420"
  navigation-ink: "#f4f1e9"
  signal-slate: "#3e5f73"
  signal-slate-soft: "#dce5e8"
  positive: "#39704a"
  negative: "#a44b43"
  warning: "#9a6a27"
  dark-ground: "#12110f"
  dark-surface: "#1b1916"
  dark-ink: "#eee9df"
  dark-signal-slate: "#7fa4b8"
typography:
  headline:
    fontFamily: "ui-sans-serif, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "2.25rem"
    fontWeight: 700
    lineHeight: 1.08
    letterSpacing: "-0.04em"
  body:
    fontFamily: "ui-sans-serif, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.45
  label:
    fontFamily: "SFMono-Regular, Consolas, Liberation Mono, monospace"
    fontSize: "0.66rem"
    fontWeight: 750
    lineHeight: 1.2
    letterSpacing: "0.03em"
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
    backgroundColor: "{colors.signal-slate}"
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

**Creative North Star: "The Household Observatory"**

Fin should feel like a quiet place from which a household can observe its financial position with the confidence of a calibrated instrument. Information is dense enough to explain reality, but hierarchy, alignment, and restrained color keep the interface calm. The system is precise and tactile: controls visibly respond, numbers align, boundaries are purposeful, and the product never hides uncertainty behind decorative polish.

This file documents the current structured-signal implementation as a baseline, not the only visual answer Fin may explore. Light and near-black themes are durable requirements; the present paper-and-slate palette remains provisional. Future directions may change the material character while preserving clarity, reliability, and the product's task-first component behavior.

Fin must never become gamified, resemble a generic tracker assembled from familiar dashboard patterns, imitate a banking app, or position itself visually as a “YNAB killer.”

**Key Characteristics:**

- Dense but breathable financial information
- Strong alignment and tabular numerals
- Restrained semantic color
- Precise, tactile controls
- Responsive structures rather than shrunken desktop layouts
- Light, near-black, and future custom themes driven by semantic tokens

## Colors

The current palette pairs quiet paper-like light surfaces with near-black navigation and a muted slate signal color; dark mode reverses the value structure without introducing neon accents.

### Primary

- **Signal Slate** (`#3e5f73`, dark `#7fa4b8`): primary actions, current selection, focus, and meaningful chart emphasis. It is a signal, never ambient decoration.
- **Signal Slate Soft** (`#dce5e8`): selected and contextual backgrounds where the foreground still carries sufficient contrast.

### Neutral

- **Paper Ground** (`#f1eee7`): current light canvas. This material direction is provisional and must not become a generic “Japanese paper” costume.
- **Clear Surface** (`#fffdf8`): tables, panels, forms, and other working surfaces.
- **Ledger Ink** (`#24231f`): primary light-theme text.
- **Secondary Ink** (`#706a60`): supporting text that must retain a 4.5:1 contrast ratio.
- **Hairline** (`#d1cabd`) and **Structural Line** (`#948b7e`): hierarchy through separation rather than ornamental shadows.
- **Near-black Navigation** (`#252420`) and **Navigation Ink** (`#f4f1e9`): durable shell contrast.
- **Dark Ground** (`#12110f`), **Dark Surface** (`#1b1916`), and **Dark Ink** (`#eee9df`): dark-theme foundation.

### Tertiary

- **Positive** (`#39704a`), **Negative** (`#a44b43`), and **Warning** (`#9a6a27`): state and financial meaning only. Direction must also be expressed with labels, signs, or structure.

### Named Rules

**The Signal Rule.** Accent color is reserved for primary action, selection, focus, and data meaning; if it does not help a user act or interpret, remove it.

**The Theme Contract.** Components consume semantic roles. Light, near-black, and custom themes change token values, never component markup.

**The Paper Restraint Rule.** Texture may suggest an instrument or record, but never use decorative grids, simulated fibers, or ornamental noise as a substitute for hierarchy.

## Typography

**Display Font:** system sans-serif (`ui-sans-serif`, `system-ui`, `-apple-system`, `Segoe UI`, sans-serif)  
**Body Font:** system sans-serif (`ui-sans-serif`, `system-ui`, `-apple-system`, `Segoe UI`, sans-serif)  
**Label/Mono Font:** system monospace (`SFMono-Regular`, `Consolas`, `Liberation Mono`, monospace)

**Character:** The sans family keeps instructions and workflows familiar. Monospace is functional instrumentation for amounts, dates, codes, and compact labels—not a terminal costume.

### Hierarchy

- **Headline** (700, up to `2.25rem`, `1.08`): page purpose and major financial conclusions; balanced wrapping and no tighter than `-0.04em` tracking.
- **Title** (700, `1rem`): local feature and record emphasis.
- **Body** (400, `0.875rem`, `1.45`): explanations and task copy, capped around 70 characters when prose runs long.
- **Section Label** (700, `0.75rem`, `0.06em`): sparse panel headings; uppercase only where compact scanning benefits.
- **Instrument Label** (750, `0.66rem`, `0.03em`): buttons, data labels, dates, and codes.
- **Financial Number** (monospace, tabular numerals and slashed zero): aligned balances, rates, and comparative figures.

### Named Rules

**The Instrument, Not Terminal Rule.** Monospace clarifies financial data and compact controls. It must never turn prose or the entire product into terminal cosplay.

**The Number Alignment Rule.** Comparable monetary values share alignment, precision, sign treatment, and tabular numeral settings.

## Elevation

The system is structurally flat. Lines, tonal layers, and controlled overlap establish hierarchy. The current tactile control shadow is deliberately hard-edged; broad shadow is limited to a true overlay such as the form drawer.

### Shadow Vocabulary

- **Tactile Control** (`inset 0 1px 0 var(--color-control-highlight), 2px 2px 0 var(--color-control-shadow)`): resting buttons only; active controls compress to an inset treatment.
- **Overlay Separation** (`-8px 0 24px rgb(0 0 0 / 22%)`): the slide-over drawer where physical separation from the page is semantically real.

### Named Rules

**The Structural Flatness Rule.** Panels and tables use borders or tonal change, never decorative floating-card shadows.

**The Earned Elevation Rule.** A shadow communicates pressability or overlay depth. If neither applies, it is forbidden.

## Components

Components are precise and tactile. Their shape stays compact, their states are visible, and their behavior remains familiar across themes and input methods.

### Buttons

- **Shape:** compact, nearly square corners (`2px`) with a minimum `2rem` height; important touch contexts should increase the hit area toward `44px` without inflating the visual control.
- **Primary:** Signal Slate with white text, mono instrument label, and tactile hard-edged depth.
- **Hover / Focus:** small brightness response, a `2px` semantic focus outline, and no layout shift. Active state moves by one pixel and compresses the shadow.
- **Quiet:** working-surface background with a clear edge and no resting shadow.
- **Danger:** semantic negative fill and explicit destructive copy; never color alone.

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

Desktop uses a near-black top bar and a persistent light sidebar, compressing to coded navigation at intermediate widths. Mobile replaces the sidebar with a fixed bottom navigation. Current location is expressed through `aria-current`, text contrast, surface treatment, and accent—not color alone.

### Financial Data Regions

Tables preserve meaningful headers, aligned amounts, and intentional horizontal scrolling when the data genuinely cannot reflow. Overview visualizations pair every graphical comparison with exact values and explanatory labels.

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
