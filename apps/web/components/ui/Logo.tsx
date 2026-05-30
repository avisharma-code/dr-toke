"use client";

interface LogoProps {
  size?: number;
  className?: string;
}

export function Logo({ size = 44, className }: LogoProps) {
  const h = Math.round(size * 1.35);

  return (
    <svg
      width={size}
      height={h}
      viewBox="0 0 100 135"
      fill="none"
      aria-label="Dr Toke logo"
      className={className}
    >
      {/* Leaf body */}
      <path
        d="M50 6 C32 22,10 48,11 78 C13 100,30 126,50 131 C70 126,87 100,89 78 C90 48,68 22,50 6Z"
        stroke="var(--gold)"
        strokeWidth="1.8"
        fill="var(--bg2)"
      />
      {/* Central vein */}
      <path d="M50 18 L50 122" stroke="var(--green3)" strokeWidth="0.7" opacity="0.5" />
      {/* Side veins */}
      {(
        [
          [50, 38, 24, 62],
          [50, 38, 76, 62],
          [50, 58, 20, 84],
          [50, 58, 80, 84],
          [50, 73, 28, 100],
          [50, 73, 72, 100],
        ] as [number, number, number, number][]
      ).map(([x1, y1, x2, y2], i) => (
        <path
          key={i}
          d={`M${x1} ${y1} L${x2} ${y2}`}
          stroke="var(--green3)"
          strokeWidth="0.55"
          opacity="0.4"
        />
      ))}
      {/* Cross-hatch horizontal */}
      {[36, 46, 56, 66, 76, 86, 96].map((y) => (
        <line
          key={`h${y}`}
          x1="18"
          y1={y}
          x2="82"
          y2={y}
          stroke="var(--green3)"
          strokeWidth="0.25"
          opacity="0.18"
        />
      ))}
      {/* Cross-hatch vertical */}
      {[28, 38, 50, 62, 72].map((x) => (
        <line
          key={`v${x}`}
          x1={x}
          y1="28"
          x2={x}
          y2="122"
          stroke="var(--green3)"
          strokeWidth="0.25"
          opacity="0.18"
        />
      ))}
      {/* Spiral motif */}
      <path
        d="M50 66 C56 60,62 63,59 70 C56 77,46 78,43 71 C40 64,45 57,53 56"
        stroke="var(--gold)"
        strokeWidth="1.6"
        fill="none"
        opacity="0.75"
      />
      {/* Serrated leaf edges */}
      {[22, 32, 42, 52, 62, 72, 82, 92, 105, 118].map((y, i) => {
        const lx =
          11 + Math.sin(y * 0.12) * 2.5 + (y > 48 && y < 105 ? -2.5 : 0);
        const rx =
          89 - Math.sin(y * 0.12) * 2.5 - (y > 48 && y < 105 ? -2.5 : 0);
        return (
          <g key={`s${i}`}>
            <line
              x1={lx - 3}
              y1={y - 2}
              x2={lx + 0.5}
              y2={y + 3}
              stroke="var(--gold)"
              strokeWidth="0.9"
              opacity="0.45"
            />
            <line
              x1={rx + 3}
              y1={y - 2}
              x2={rx - 0.5}
              y2={y + 3}
              stroke="var(--gold)"
              strokeWidth="0.9"
              opacity="0.45"
            />
          </g>
        );
      })}
      {/* DR */}
      <text
        x="50"
        y="50"
        textAnchor="middle"
        fill="var(--gold)"
        fontFamily="var(--font-display), Georgia, serif"
        fontSize="17"
        fontWeight="700"
        letterSpacing="3.5"
      >
        DR
      </text>
      {/* TOKE */}
      <text
        x="50"
        y="96"
        textAnchor="middle"
        fill="var(--gold)"
        fontFamily="var(--font-display), Georgia, serif"
        fontSize="21"
        fontWeight="700"
        letterSpacing="2.5"
      >
        TOKE
      </text>
    </svg>
  );
}
