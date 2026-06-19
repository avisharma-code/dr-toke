"use client";

import Link from "next/link";
import { useFetch } from "@/lib/useFetch";

interface ForumPostSummary {
  id: string;
  slug: string;
  title: string;
  author_note: string | null;
  meta_desc: string | null;
  tags: string[];
  created_at: string;
  comment_count: number;
}

function fmtDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return d.toLocaleDateString("en-IN", { year: "numeric", month: "short", day: "numeric" });
}

export default function ForumPage() {
  const { data, loading, error } = useFetch<{ posts: ForumPostSummary[] }>("/api/forum/posts");
  const posts = data?.posts ?? [];

  return (
    <main className="max-w-[900px] mx-auto px-8 py-20">
      <p className="text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
        The Commons
      </p>
      <h1
        className="font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
        style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
      >
        Forum &amp; Editorial
      </h1>
      <p className="text-cream2 text-base max-w-[600px] leading-[1.7] mb-10">
        Long-form pieces from the Dr Toke team — harm reduction, law, product
        science — open for community discussion. Pseudonymous, no PII.
      </p>

      {error ? (
        <p className="text-cream2 py-12 text-center">
          Could not load the forum. The data service may be offline.
        </p>
      ) : loading ? (
        <div className="flex flex-col gap-4">
          {Array.from({ length: 3 }).map((_, i) => (
            <div key={i} className="h-28 rounded-[5px] animate-pulse" style={{ background: "var(--bg2)" }} />
          ))}
        </div>
      ) : posts.length === 0 ? (
        <p className="text-cream2 py-12 text-center opacity-70">No posts published yet. Check back soon.</p>
      ) : (
        <div className="flex flex-col gap-4">
          {posts.map((post, i) => (
            <Link
              key={post.id}
              href={`/forum/post?slug=${encodeURIComponent(post.slug)}`}
              className={`card-hover reveal reveal-delay-${Math.min(i + 1, 5)} rounded-[5px] p-5 block`}
              style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.25)" }}
            >
              <div className="flex items-center gap-2 mb-2 flex-wrap">
                {post.tags.map((t) => (
                  <span
                    key={t}
                    className="text-[0.58rem] uppercase tracking-[0.06em] px-2 py-[2px] rounded-[2px] text-gold"
                    style={{ background: "rgba(200,168,75,0.1)", border: "1px solid rgba(200,168,75,0.3)" }}
                  >
                    {t}
                  </span>
                ))}
              </div>
              <h2 className="font-display font-bold text-cream text-[1.3rem] leading-tight mb-1">{post.title}</h2>
              {post.meta_desc && <p className="text-cream2 text-[0.88rem] leading-relaxed mb-2">{post.meta_desc}</p>}
              <p className="text-[0.72rem] text-cream2 opacity-70">
                {post.author_note ?? "Dr Toke"} · {fmtDate(post.created_at)} · {post.comment_count} comment
                {post.comment_count === 1 ? "" : "s"}
              </p>
            </Link>
          ))}
        </div>
      )}
    </main>
  );
}
