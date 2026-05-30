"use client";

import { useState, useEffect } from "react";
import { getConsent, setConsent } from "@/lib/analytics";
import { FEATURES } from "@/lib/config";

export function ConsentBanner() {
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    if (!FEATURES.analytics) return;
    const stored = localStorage.getItem("dt_analytics_consent");
    if (stored === null) setVisible(true);
  }, []);

  if (!visible) return null;

  function handle(value: boolean) {
    setConsent(value);
    setVisible(false);
  }

  return (
    <div
      role="dialog"
      aria-label="Analytics consent"
      style={{
        position: "fixed",
        bottom: 0,
        left: 0,
        right: 0,
        zIndex: 200,
        background: "var(--bg3)",
        borderTop: "1px solid rgba(200,168,75,0.28)",
        padding: "14px 24px",
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        gap: "16px",
        flexWrap: "wrap",
      }}
    >
      <p style={{ color: "var(--cream2)", fontSize: "0.82rem", lineHeight: 1.5, maxWidth: "600px" }}>
        We use privacy-friendly analytics (no cookies, no personal data) to understand how
        people use this site. Accept to help us improve Dr Toke.
      </p>
      <div style={{ display: "flex", gap: "10px", flexShrink: 0 }}>
        <button
          onClick={() => handle(false)}
          style={{
            background: "transparent",
            border: "1px solid rgba(176,160,128,0.35)",
            color: "var(--cream2)",
            fontSize: "0.78rem",
            padding: "6px 14px",
            borderRadius: "3px",
            cursor: "pointer",
          }}
        >
          Decline
        </button>
        <button
          onClick={() => handle(true)}
          style={{
            background: "var(--gold)",
            border: "none",
            color: "var(--bg)",
            fontSize: "0.78rem",
            fontWeight: 600,
            padding: "6px 14px",
            borderRadius: "3px",
            cursor: "pointer",
          }}
        >
          Accept
        </button>
      </div>
    </div>
  );
}
