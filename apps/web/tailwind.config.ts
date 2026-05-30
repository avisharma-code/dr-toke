import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{ts,tsx}",
    "./components/**/*.{ts,tsx}",
    "./lib/**/*.{ts,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        bg:     "var(--bg)",
        bg2:    "var(--bg2)",
        bg3:    "var(--bg3)",
        bg4:    "var(--bg4)",
        gold:   "var(--gold)",
        gold2:  "var(--gold2)",
        gold3:  "var(--gold3)",
        green:  "var(--green)",
        green2: "var(--green2)",
        green3: "var(--green3)",
        cream:  "var(--cream)",
        cream2: "var(--cream2)",
        red2:   "var(--red2)",
      },
      fontFamily: {
        display: ["var(--font-display)", "Georgia", "serif"],
        body:    ["var(--font-body)", "system-ui", "sans-serif"],
      },
      transitionTimingFunction: {
        spring: "cubic-bezier(0.22, 1, 0.36, 1)",
        smooth: "cubic-bezier(0.4, 0, 0.2, 1)",
      },
    },
  },
  plugins: [],
};

export default config;
