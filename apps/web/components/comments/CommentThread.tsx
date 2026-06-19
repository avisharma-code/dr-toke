"use client";

import { useCallback, useEffect, useState } from "react";
import { apiFetch, ApiError } from "@/lib/api";
import { useAuth } from "@/components/auth/useAuth";
import { VerifiedBadge } from "./VerifiedBadge";

export interface Comment {
  id: string;
  handle: string;
  body: string;
  verified_purchase: boolean;
  rating: number | null;
  created_at: string;
  is_own: boolean;
}

interface CommentList {
  comments: Comment[];
  total: number;
  page: number;
  per_page: number;
}

interface CommentThreadProps {
  targetType: "post" | "product";
  targetId: string; // post slug or product cluster id
}

function basePath(type: "post" | "product", id: string): string {
  return type === "post"
    ? `/api/forum/posts/${encodeURIComponent(id)}/comments`
    : `/api/products/${encodeURIComponent(id)}/comments`;
}

function timeAgo(iso: string): string {
  const then = new Date(iso).getTime();
  if (Number.isNaN(then)) return "";
  const diff = Date.now() - then;
  const rtf = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
  const mins = Math.round(diff / 60000);
  if (Math.abs(mins) < 60) return rtf.format(-mins, "minute");
  const hours = Math.round(mins / 60);
  if (Math.abs(hours) < 24) return rtf.format(-hours, "hour");
  const days = Math.round(hours / 24);
  return rtf.format(-days, "day");
}

export function CommentThread({ targetType, targetId }: CommentThreadProps) {
  const { account, openAuth } = useAuth();
  const [comments, setComments] = useState<Comment[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [body, setBody] = useState("");
  const [rating, setRating] = useState<number>(0);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(
    async (p: number) => {
      setLoading(true);
      try {
        const data = await apiFetch<CommentList>(`${basePath(targetType, targetId)}?page=${p}&limit=20`);
        setTotal(data.total);
        setComments((prev) => (p === 1 ? data.comments : [...prev, ...data.comments]));
      } catch {
        // Leave existing comments; surface nothing noisy for a read failure.
      } finally {
        setLoading(false);
      }
    },
    [targetType, targetId],
  );

  useEffect(() => {
    setPage(1);
    void load(1);
  }, [load]);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    const trimmed = body.trim();
    if (trimmed.length < 10) {
      setError("Comment must be at least 10 characters.");
      return;
    }

    setSubmitting(true);
    try {
      const payload: { body: string; rating?: number } = { body: trimmed };
      if (targetType === "product" && rating > 0) payload.rating = rating;

      const created = await apiFetch<Comment>(basePath(targetType, targetId), {
        method: "POST",
        body: JSON.stringify(payload),
      });
      setComments((prev) => [created, ...prev]);
      setTotal((t) => t + 1);
      setBody("");
      setRating(0);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not post comment.");
    } finally {
      setSubmitting(false);
    }
  }

  async function remove(id: string) {
    // Optimistic removal.
    const snapshot = comments;
    setComments((prev) => prev.filter((c) => c.id !== id));
    setTotal((t) => Math.max(0, t - 1));
    try {
      await apiFetch(`/api/comments/${encodeURIComponent(id)}`, { method: "DELETE" });
    } catch {
      setComments(snapshot); // revert on failure
      setTotal((t) => t + 1);
    }
  }

  const canLoadMore = comments.length < total;

  return (
    <section className="mt-12">
      <h2 className="font-display font-bold text-cream text-[1.4rem] mb-5">
        Community {targetType === "product" ? "Reviews" : "Discussion"}{" "}
        <span className="text-cream2 text-[1rem] font-normal">({total})</span>
      </h2>

      {/* Composer */}
      {account ? (
        <form
          onSubmit={submit}
          className="mb-8 rounded-[5px] p-4"
          style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.28)" }}
        >
          {targetType === "product" && (
            <div className="flex items-center gap-1 mb-3" role="radiogroup" aria-label="Rating">
              {[1, 2, 3, 4, 5].map((n) => (
                <button
                  key={n}
                  type="button"
                  onClick={() => setRating(n === rating ? 0 : n)}
                  className="text-[1.3rem] leading-none cursor-pointer transition-transform duration-150 hover:scale-110"
                  style={{ color: n <= rating ? "var(--gold)" : "var(--cream2)" }}
                  aria-label={`${n} star${n > 1 ? "s" : ""}`}
                  aria-pressed={n <= rating}
                >
                  ★
                </button>
              ))}
              <span className="text-[0.72rem] text-cream2 ml-2">
                {rating > 0 ? `${rating}/5` : "Rate (optional)"}
              </span>
            </div>
          )}
          <textarea
            value={body}
            onChange={(e) => setBody(e.target.value)}
            placeholder={
              targetType === "product"
                ? "Share your experience with this product…"
                : "Add to the discussion…"
            }
            maxLength={1000}
            rows={3}
            className="w-full px-3 py-2 rounded-[3px] text-cream text-[0.9rem] outline-none resize-y"
            style={{ background: "var(--bg)", border: "1px solid rgba(58,122,47,0.3)" }}
          />
          <div className="flex justify-between items-center mt-2">
            <span className="text-[0.7rem] text-cream2">
              Posting as <span className="text-gold">@{account.handle}</span> · {body.length}/1000
            </span>
            {error && (
              <span className="text-[0.75rem]" style={{ color: "var(--red2)" }}>
                {error}
              </span>
            )}
            <button
              type="submit"
              disabled={submitting}
              className="px-4 py-1.5 rounded-[3px] font-semibold text-[0.78rem] tracking-[0.05em] uppercase cursor-pointer disabled:opacity-50"
              style={{ background: "var(--gold)", color: "var(--bg)" }}
            >
              {submitting ? "Posting…" : "Post"}
            </button>
          </div>
        </form>
      ) : (
        <button
          onClick={openAuth}
          className="mb-8 px-4 py-2.5 rounded-[3px] font-medium text-[0.82rem] cursor-pointer transition-transform duration-200 hover:-translate-y-[2px]"
          style={{ background: "transparent", border: "1px solid var(--gold)", color: "var(--gold)" }}
        >
          Join to {targetType === "product" ? "review" : "comment"} →
        </button>
      )}

      {/* List */}
      {comments.length === 0 && !loading ? (
        <p className="text-cream2 text-[0.9rem] opacity-70 py-6">
          No {targetType === "product" ? "reviews" : "comments"} yet. Be the first.
        </p>
      ) : (
        <ul className="flex flex-col gap-4">
          {comments.map((c) => (
            <li
              key={c.id}
              className="rounded-[5px] p-4"
              style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.2)" }}
            >
              <div className="flex items-center gap-2 mb-2 flex-wrap">
                <span
                  className="w-7 h-7 rounded-full flex items-center justify-center text-[0.8rem] font-bold"
                  style={{ background: "var(--green3)", color: "var(--cream)" }}
                  aria-hidden
                >
                  {c.handle.charAt(0).toUpperCase()}
                </span>
                <span className="text-gold text-[0.85rem] font-medium">@{c.handle}</span>
                {c.rating ? (
                  <span className="text-[0.8rem]" style={{ color: "var(--gold)" }}>
                    {"★".repeat(c.rating)}
                    <span style={{ color: "var(--cream2)" }}>{"★".repeat(5 - c.rating)}</span>
                  </span>
                ) : null}
                {c.verified_purchase && <VerifiedBadge />}
                <span className="text-cream2 text-[0.72rem] ml-auto">{timeAgo(c.created_at)}</span>
              </div>
              <p className="text-cream text-[0.9rem] leading-relaxed whitespace-pre-wrap">{c.body}</p>
              {c.is_own && (
                <button
                  onClick={() => remove(c.id)}
                  className="text-[0.72rem] text-cream2 hover:text-[var(--red2)] mt-2 cursor-pointer"
                >
                  Delete
                </button>
              )}
            </li>
          ))}
        </ul>
      )}

      {canLoadMore && (
        <button
          onClick={() => {
            const next = page + 1;
            setPage(next);
            void load(next);
          }}
          disabled={loading}
          className="mt-6 px-4 py-2 rounded-[3px] text-[0.8rem] text-cream2 cursor-pointer disabled:opacity-50"
          style={{ border: "1px solid rgba(58,122,47,0.3)" }}
        >
          {loading ? "Loading…" : "Load more"}
        </button>
      )}
    </section>
  );
}
