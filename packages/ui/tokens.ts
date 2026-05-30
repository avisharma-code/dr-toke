// packages/ui/tokens.ts
// Single source of truth for all design decisions.
// When Sid/Toad deliver Figma frames, update ONLY this file.

export const colors = {
  bg:     "#080f08",
  bg2:    "#0c1a0d",
  bg3:    "#132015",
  bg4:    "#1a2e1c",
  gold:   "#c8a84b",
  gold2:  "#e0c878",
  gold3:  "#a07828",
  green:  "#3a7a2f",
  green2: "#5aaa4a",
  green3: "#2a5a20",
  cream:  "#ede4d0",
  cream2: "#b0a080",
  red2:   "#e07a5a",
} as const

export const fonts = {
  display: "'Cormorant Garamond', Georgia, serif",
  body:    "'DM Sans', system-ui, sans-serif",
} as const

export const easing = {
  spring: "cubic-bezier(0.22, 1, 0.36, 1)",
  smooth: "cubic-bezier(0.4, 0, 0.2, 1)",
  snappy: "cubic-bezier(0.25, 0.46, 0.45, 0.94)",
} as const

export const radius = {
  sm: "2px",
  md: "4px",
  lg: "6px",
  pill: "9999px",
} as const

// CSS custom properties string — inject into :root
export const cssVars = Object.entries(colors)
  .map(([k, v]) => `--${k}: ${v};`)
  .join("\n  ")
