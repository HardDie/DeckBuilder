// The app's colors and font, in one place. All of them come from the app icon
// (build/appicon.png), except the two status colors, which are only for errors,
// Delete, Stop, and warnings.
//
// main.js publishes them as CSS variables (--db-brand, --db-sand, …) for
// component styles. themeOverrides gives naive-ui the same colors; App.vue
// applies it (n-config-provider). A new color goes here, never into a component.

const icon = {
  // Greens, light to dark: the box.
  mint: '#8ecc90',
  leaf: '#42b75d',
  brand: '#169747',
  'brand-dark': '#138b44',
  forest: '#12793d',
  deep: '#0d5f30',
  ink: '#154520',
  // Neutrals: the cards.
  paper: '#e6e6e6',
  sand: '#e3ded6',
  'sand-2': '#d5cfc8',
  stone: '#c2baad',
  taupe: '#958b7a',
}

const status = {
  red: '#a3341f',
  amber: '#e0a000',
}

// alpha is a palette color seen through: the hex with an opacity.
export function alpha(hex, a) {
  const [r, g, b] = [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16))
  return `rgba(${r}, ${g}, ${b}, ${a})`
}

export const palette = {
  ...icon,
  ...status,
  // Translucent forms of the colors above.
  backdrop: alpha(icon.deep, 0.75),
  'backdrop-light': alpha(icon.deep, 0.44),
  'sand-veil': alpha(icon.sand, 0.7),
  shadow: alpha(icon.ink, 0.5),
  'shadow-soft': alpha(icon.ink, 0.12),
}

// fontFamily is Noto Sans for every script it covers (ADR 030). The browser picks
// a font per character: Arabic, Hebrew, and Thai get their Noto Sans families;
// Chinese, Japanese, and Korean fall through to the system's fonts.
export const fontFamily =
  "'Noto Sans', 'Noto Sans Arabic', 'Noto Sans Hebrew', 'Noto Sans Thai', system-ui, -apple-system, 'Segoe UI', sans-serif"

const p = palette
const shade = a => alpha(p.ink, a)

// Roles (see the palette proposal): Ink text, Deep muted text and the Ok button,
// Forest controls, Brand surfaces, Paper inputs and menus, Sand backgrounds.
// naive-ui derives most components from `common`; the rest are set per component.
export const themeOverrides = {
  common: {
    fontFamily,
    primaryColor: p.forest,
    primaryColorHover: p.brand,
    primaryColorPressed: p.deep,
    primaryColorSuppl: p.brand,
    infoColor: p.forest,
    infoColorHover: p.brand,
    infoColorPressed: p.deep,
    infoColorSuppl: p.brand,
    successColor: p.forest,
    successColorHover: p.brand,
    successColorPressed: p.deep,
    successColorSuppl: p.brand,
    warningColor: p.amber,
    warningColorHover: p.amber,
    warningColorPressed: p.amber,
    warningColorSuppl: p.amber,
    errorColor: p.red,
    errorColorHover: p.red,
    errorColorPressed: p.red,
    errorColorSuppl: p.red,

    baseColor: p.paper,
    textColorBase: p.ink,
    textColor1: p.ink,
    textColor2: p.ink,
    textColor3: p.deep,
    textColorDisabled: p.taupe,
    placeholderColor: p.taupe,
    placeholderColorDisabled: p.taupe,
    iconColor: p.deep,
    iconColorHover: p.ink,
    iconColorPressed: p.ink,
    iconColorDisabled: p.taupe,
    closeIconColor: p.deep,
    closeIconColorHover: p.ink,
    closeIconColorPressed: p.ink,
    closeColorHover: p['sand-2'],
    closeColorPressed: p.stone,
    clearColor: p.taupe,
    clearColorHover: p.deep,
    clearColorPressed: p.ink,

    dividerColor: p['sand-2'],
    borderColor: p.taupe,
    scrollbarColor: p.taupe,
    scrollbarColorHover: p.deep,
    progressRailColor: p['sand-2'],
    railColor: p.stone,

    bodyColor: p.sand,
    cardColor: p.sand,
    modalColor: p.sand,
    popoverColor: p.paper,
    tableColor: p.paper,
    tableHeaderColor: p.sand,
    tableColorHover: p.mint,
    tableColorStriped: p.sand,
    inputColor: p.paper,
    inputColorDisabled: p['sand-2'],
    actionColor: p.sand,
    hoverColor: p.mint,
    pressedColor: p.mint,
    tagColor: p['sand-2'],
    avatarColor: p['sand-2'],
    codeColor: p['sand-2'],
    tabColor: p['sand-2'],
    invertedColor: p.ink,
    buttonColor2: p['sand-2'],
    buttonColor2Hover: p.stone,
    buttonColor2Pressed: p.stone,

    boxShadow1: `0 1px 2px -2px ${shade(0.08)}, 0 3px 6px 0 ${shade(0.06)}, 0 5px 12px 4px ${shade(0.04)}`,
    boxShadow2: `0 3px 6px -4px ${shade(0.12)}, 0 6px 16px 0 ${shade(0.08)}, 0 9px 28px 8px ${shade(0.05)}`,
    boxShadow3: `0 6px 16px -9px ${shade(0.08)}, 0 9px 28px 0 ${shade(0.05)}, 0 12px 48px 16px ${shade(0.03)}`,
  },
  // Ok fills with Deep: Paper text on the bright greens is too faint to read.
  Button: {
    colorPrimary: p.deep,
    colorHoverPrimary: p.forest,
    colorPressedPrimary: p.ink,
    colorFocusPrimary: p.forest,
    borderPrimary: `1px solid ${p.deep}`,
    borderHoverPrimary: `1px solid ${p.forest}`,
    borderPressedPrimary: `1px solid ${p.ink}`,
    borderFocusPrimary: `1px solid ${p.forest}`,
  },
  Input: {
    boxShadowFocus: `0 0 0 2px ${p.mint}`,
  },
  // naive-ui's tooltip is near-black by default.
  Tooltip: {
    color: p.ink,
    textColor: p.paper,
  },
  // naive-ui's switch has a white knob with a black shadow by default.
  Switch: {
    railColor: p.stone,
    buttonColor: p.paper,
    buttonBoxShadow: `0 1px 4px 0 ${shade(0.3)}, inset 0 0 1px 0 ${shade(0.05)}`,
  },
  Spin: {
    color: p.brand,
  },
  // A progress bar fills with the info color by default, with a white shimmer.
  Progress: {
    fillColor: p.brand,
    railColor: p['sand-2'],
    lineBgProcessing: `linear-gradient(90deg, ${alpha(p.paper, 0.3)} 0%, ${alpha(p.paper, 0.5)} 100%)`,
  },
}

// applyPalette sets the CSS variables on the page root: the colors and --db-font.
export function applyPalette(root = document.documentElement) {
  for (const [name, value] of Object.entries(palette)) {
    root.style.setProperty(`--db-${name}`, value)
  }
  root.style.setProperty('--db-font', fontFamily)
}
