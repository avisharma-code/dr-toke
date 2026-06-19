"use client";

import { Suspense } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useFetch } from "@/lib/useFetch";
import { renderMarkdown } from "@/lib/markdown";
import { CommentThread } from "@/components/comments/CommentThread";

interface ForumPost {
  id: string;
  slug: string;
  title: string;
  body: string;
  author_note: string | null;
  tags: string[];
  created_at: string;
}

function fmtDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return d.toLocaleDateString("en-IN", { year: "numeric", month: "long", day: "numeric" });
}

function PostInner() {
  const slug = useSearchParams().get("slug");
  const { data, loading, error } = useFetch<{ post: ForumPost }>(
    slug ? `/api/forum/posts/${encodeURIComponent(slug)}` : null,
  );

  if (!slug) return <p className="text-cream2 py-20 text-center">No post specified.</p>;
  if (loading) {
    return (
      <div className="py-10">
        <div className="h-10 w-3/4 rounded animate-pulse mb-4" style={{ background: "var(--bg2)" }} />
        <div className="h-64 rounded animate-pulse" style={{ background: "var(--bg2)" }} />
      </div>
    );
  }
  if (error || !data) {
    return (
      <p className="text-cream2 py-20 text-center">
        Post not found.{" "}
        <Link href="/forum" className="text-gold hover:underline">
          Back to forum
        </Link>
      </p>
    );
  }

  const post = data.post;

  return (
    <>
      <Link href="/forum" className="text-[0.78rem] text-gold hover:underline">
        ← Back to forum
      </Link>

      <article className="mt-4">
        <div className="flex items-center gap-2 mb-3 flex-wrap">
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

        <h1 className="font-display font-bold text-cream leading-[1.12] mb-2" style={{ fontSize: "clamp(2rem, 4vw, 3rem)" }}>
          {post.title}
        </h1>
        <p className="text-[0.78rem] text-cream2 opacity-70 mb-8">
          {post.author_note ?? "Dr Toke"} · {fmtDate(post.created_at)}
        </p>

        {/* Safe: renderMarkdown escapes ALL input HTML first, then emits only its
            own markup (http/https links only). Body is admin-authored. */}
        <div className="prose-toke text-cream2" dangerouslySetInnerHTML={{ __html: renderMarkdown(post.body) }} />
      </article>

      <CommentThread targetType="post" targetId={post.slug} />
    </>
  );
}

export default function ForumPostPage() {
  return (
    <main className="max-w-[760px] mx-auto px-8 py-16">
      <Suspense fallback={<p className="text-cream2 py-20 text-center">Loading…</p>}>
        <PostInner />
      </Suspense>
    </main>
  );
}
