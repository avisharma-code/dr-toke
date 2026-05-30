interface SectionHeaderProps {
  label?: string;
  title: string;
  subtitle?: string;
  className?: string;
}

export function SectionHeader({
  label,
  title,
  subtitle,
  className = "",
}: SectionHeaderProps) {
  return (
    <div className={className}>
      {label && (
        <p className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
          {label}
        </p>
      )}
      <h2 className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
        style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
      >
        {title}
      </h2>
      {subtitle && (
        <p className="reveal reveal-delay-2 text-cream2 text-base max-w-[620px] leading-[1.7] mb-10">
          {subtitle}
        </p>
      )}
    </div>
  );
}
