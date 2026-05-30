// PHILOSOPHY.md §3.3 — disclaimer is editorial voice, not liability boilerplate
// It is always visible. It cannot be dismissed. It is written like a friend.

export function Disclaimer() {
  return (
    <div
      role="note"
      aria-label="Site disclaimer"
      className="bg-[rgba(58,122,47,0.12)] border-b border-[rgba(58,122,47,0.25)] px-4 py-[0.6rem] text-center"
    >
      <p className="text-[0.78rem] text-cream2 leading-relaxed">
        <span aria-hidden="true">🪷 </span>
        <strong className="text-cream font-semibold">Educational resource only.</strong>{" "}
        Dr Toke doesn&apos;t sell products. What&apos;s legal depends on where you are in India —
        this guide helps you figure that out. Not medical advice.
      </p>
    </div>
  );
}
