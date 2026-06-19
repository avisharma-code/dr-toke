// Tailwind v4 is processed via its PostCSS plugin. Without this file Next never
// expands `@import "tailwindcss"`, so NO utility classes are generated (grid,
// padding, flex, colors) and the whole layout collapses.
const config = {
  plugins: {
    "@tailwindcss/postcss": {},
  },
};

export default config;
