import { useRef } from "react";
import { ChevronLeft } from "lucide-react";
import { QueryBoundary } from "@/components/QueryBoundary";
import { BlogPost } from "@/screens/Blog/BlogPost";
import { BlogGrid } from "@/screens/Blog/BlogGrid";
import { useBlogRoute } from "@/screens/Blog/useBlogRoute";

export const Blog = () => {
  const scrollRef = useRef<HTMLDivElement>(null);
  const { slug, linkTo } = useBlogRoute(() =>
    scrollRef.current?.scrollTo({ top: 0 }),
  );

  return (
    <section aria-labelledby="blog-heading" className="h-full">
      <h2 id="blog-heading" className="sr-only">
        Blog
      </h2>
      {slug ? (
        <div ref={scrollRef} className="h-full overflow-y-auto">
          <div className="mx-auto flex max-w-prose flex-col gap-8 px-6 py-12">
            <a
              {...linkTo(null)}
              className="inline-flex items-center gap-1 self-start underline-offset-4 hover:underline"
            >
              <ChevronLeft aria-hidden className="size-5" />
              All posts
            </a>
            <QueryBoundary
              key={slug}
              loading={<p>Loading…</p>}
              error="Couldn't load this post."
            >
              <BlogPost slug={slug} />
            </QueryBoundary>
          </div>
        </div>
      ) : (
        <div className="flex h-full flex-col items-center justify-center gap-8 max-md:py-12">
          <QueryBoundary
            loading={<p>Loading posts…</p>}
            error="Couldn't load the posts."
          >
            <BlogGrid linkTo={linkTo} />
          </QueryBoundary>
        </div>
      )}
    </section>
  );
};
