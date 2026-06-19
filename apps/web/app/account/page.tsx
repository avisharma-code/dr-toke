"use client";

import { useState } from "react";
import Link from "next/link";
import { apiFetch, ApiError } from "@/lib/api";
import { useFetch } from "@/lib/useFetch";
import { useAuth } from "@/components/auth/useAuth";

interface MyComment {
  id: string;
  body: string;
  rating: number | null;
  verified_purchase: boolean;
  created_at: string;
  is_post: boolean;
  post_slug?: string;
  post_title?: string;
  cluster_id?: string;
  product_name?: string;
}

interface MeData {
  account_id: string;
  handle: string;
  created_at: string;
}

function fmtDate(iso: string): string {
  const d = new Date(iso);
  return Number.isNaN(d.getTime())
    ? ""
    : d.toLocaleDateString("en-IN", { year: "numeric", month: "short", day: "numeric" });
}

export default function AccountPage() {
  const { account, isLoading, logout, openAuth } = useAuth();

  if (isLoading) {
    return <main className="max-w-[760px] mx-auto px-8 py-20 text-cream2">Loading…</main>;
  }

  if (!account) {
    return (
      <main className="max-w-[760px] mx-auto px-8 py-20 text-center">
        <h1 className="font-display font-bold text-cream text-[2rem] mb-4">Your Account</h1>
        <p className="text-cream2 mb-6">Sign in or create a pseudonymous handle to view your account.</p>
        <button
          onClick={openAuth}
          className="px-5 py-2.5 rounded-[3px] font-semibold text-[0.85rem] uppercase tracking-[0.05em] cursor-pointer"
          style={{ background: "var(--gold)", color: "var(--bg)" }}
        >
          Join / Sign in
        </button>
      </main>
    );
  }

  return <AccountInner handle={account.handle} onLogout={logout} />;
}

function AccountInner({ handle, onLogout }: { handle: string; onLogout: () => void }) {
  const { data: me } = useFetch<MeData>("/api/auth/me");
  const { data: commentsData, refetch } = useFetch<{ comments: MyComment[] }>("/api/auth/my-comments");
  const comments = commentsData?.comments ?? [];

  const [token, setToken] = useState("");
  const [claimMsg, setClaimMsg] = useState<string | null>(null);
  const [claiming, setClaiming] = useState(false);

  async function claim(e: React.FormEvent) {
    e.preventDefault();
    setClaimMsg(null);
    const t = token.trim();
    if (!t) return;
    setClaiming(true);
    try {
      await apiFetch("/api/auth/claim-token", {
        method: "POST",
        body: JSON.stringify({ purchase_token: t }),
      });
      setClaimMsg("✓ Token claimed. Your reviews for that product are now verified.");
      setToken("");
      refetch();
    } catch (err) {
      setClaimMsg(err instanceof ApiError ? err.message : "Could not claim token.");
    } finally {
      setClaiming(false);
    }
  }

  return (
    <main className="max-w-[760px] mx-auto px-8 py-16">
      <div className="flex items-center justify-between flex-wrap gap-3 mb-8">
        <div>
          <h1 className="font-display font-bold text-cream text-[2rem] leading-tight">@{handle}</h1>
          {me && <p className="text-cream2 text-[0.8rem]">Joined {fmtDate(me.created_at)} · pseudonymous, no PII stored</p>}
        </div>
        <button
          onClick={onLogout}
          className="px-4 py-2 rounded-[3px] text-[0.78rem] text-cream2 cursor-pointer"
          style={{ border: "1px solid rgba(58,122,47,0.3)" }}
        >
          Log out
        </button>
      </div>

      {/* Claim a purchase token */}
      <section
        className="rounded-[5px] p-5 mb-10"
        style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.25)" }}
      >
        <h2 className="font-display font-bold text-cream text-[1.2rem] mb-1">Claim a purchase token</h2>
        <p className="text-cream2 text-[0.82rem] mb-3 leading-relaxed">
          Bought through a Dr Toke link before signing in? Paste the token to earn a
          Verified Purchase badge on your reviews. Tokens collected on this device are
          claimed automatically when you log in.
        </p>
        <form onSubmit={claim} className="flex gap-2 flex-wrap">
          <input
            type="text"
            value={token}
            onChange={(e) => setToken(e.target.value)}
            placeholder="purchase token"
            className="flex-1 min-w-[200px] px-3 py-2 rounded-[3px] text-cream text-[0.85rem] outline-none"
            style={{ background: "var(--bg)", border: "1px solid rgba(58,122,47,0.3)" }}
          />
          <button
            type="submit"
            disabled={claiming}
            className="px-4 py-2 rounded-[3px] font-semibold text-[0.78rem] uppercase tracking-[0.05em] cursor-pointer disabled:opacity-50"
            style={{ background: "var(--gold)", color: "var(--bg)" }}
          >
            {claiming ? "Claiming…" : "Claim"}
          </button>
        </form>
        {claimMsg && <p className="text-[0.8rem] mt-2 text-cream2">{claimMsg}</p>}
      </section>

      {/* My comments */}
      <section>
        <h2 className="font-display font-bold text-cream text-[1.3rem] mb-4">
          Your contributions <span className="text-cream2 text-[0.95rem] font-normal">({comments.length})</span>
        </h2>
        {comments.length === 0 ? (
          <p className="text-cream2 opacity-70 text-[0.9rem]">
            Nothing yet. Review a{" "}
            <Link href="/products" className="text-gold hover:underline">
              product
            </Link>{" "}
            or join a{" "}
            <Link href="/forum" className="text-gold hover:underline">
              forum discussion
            </Link>
            .
          </p>
        ) : (
          <ul className="flex flex-col gap-3">
            {comments.map((c) => (
              <li
                key={c.id}
                className="rounded-[5px] p-4"
                style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.2)" }}
              >
                <div className="flex items-center gap-2 mb-1 flex-wrap text-[0.75rem]">
                  {c.is_post ? (
                    <Link href={`/forum/post?slug=${encodeURIComponent(c.post_slug ?? "")}`} className="text-gold hover:underline">
                      {c.post_title || "Forum post"}
                    </Link>
                  ) : (
                    <Link href={`/product?id=${encodeURIComponent(c.cluster_id ?? "")}`} className="text-gold hover:underline">
                      {c.product_name || "Product"}
                    </Link>
                  )}
                  {c.rating ? <span className="text-gold">{"★".repeat(c.rating)}</span> : null}
                  {c.verified_purchase && <span className="text-green2 text-[0.65rem]">✓ Verified</span>}
                  <span className="text-cream2 ml-auto">{fmtDate(c.created_at)}</span>
                </div>
                <p className="text-cream text-[0.88rem] leading-relaxed whitespace-pre-wrap">{c.body}</p>
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}
