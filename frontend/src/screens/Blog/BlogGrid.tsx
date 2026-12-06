import {
  useDeferredValue,
  useEffect,
  useRef,
  useState,
  useSyncExternalStore,
  type CSSProperties,
} from "react";
import {
  infiniteQueryOptions,
  useSuspenseInfiniteQuery,
} from "@tanstack/react-query";
import { Pager } from "@/components/Pager";
import { RetryAlert } from "@/components/RetryAlert";
import { getBlogPosts, type BlogSummary } from "@/lib/api";
import { BlogHexagon } from "@/screens/Blog/BlogHexagon";
import {
  columnHeights,
  COLUMN_STEP_RATIO,
  gridView,
  hexagonPoints,
  honeycomb,
  OUTLINE_WIDTH,
  ROWS,
  type Box,
  type Cell,
} from "@/screens/Blog/hexagon";
import type { BlogLink } from "@/screens/Blog/useBlogRoute";
import { useMediaQuery } from "@/hooks/useMediaQuery";

const DESKTOP = "(width >= 48rem)";
const REDUCED_MOTION = "(prefers-reduced-motion: reduce)";
const PHONE_COLUMNS = 2;

const apiPageSize = (page: number, perPage: number) =>
  page === 1 ? perPage + ROWS : perPage;

const blogPostsQuery = (perPage: number) =>
  infiniteQueryOptions({
    queryKey: ["blog", "pages", perPage],
    queryFn: ({ pageParam }) =>
      getBlogPosts(pageParam, apiPageSize(pageParam, perPage)),
    initialPageParam: 1,
    getNextPageParam: (last, all, lastPage) => {
      const loaded = all.reduce((sum, page) => sum + page.posts.length, 0);
      return last.posts.length > 0 && loaded < last.total
        ? lastPage + 1
        : undefined;
    },
  });

const subscribeToResize = (onChange: () => void) => {
  window.addEventListener("resize", onChange);
  return () => window.removeEventListener("resize", onChange);
};

const lengthToken = (name: string) =>
  Number.parseFloat(
    getComputedStyle(document.documentElement).getPropertyValue(name),
  );

const fitColumns = () => {
  const width =
    document.documentElement.clientWidth - lengthToken("--blog-strip-inset");
  const step = lengthToken("--blog-cell-width") * COLUMN_STEP_RATIO;
  return Math.max(2, 2 * Math.floor(width / (step * 2)));
};

const GridPage = ({
  posts,
  pending,
  current,
  failed,
  onRetry,
  grid,
  box,
  linkTo,
}: {
  posts: readonly BlogSummary[];
  pending: number;
  current: boolean;
  failed: boolean;
  onRetry: () => void;
  grid: readonly Cell[];
  box: Box;
  linkTo: (slug: string) => BlogLink;
}) => (
  <div
    inert={!current}
    className="relative w-[calc(var(--blog-columns)*var(--blog-column-step)*var(--grid-scale))] shrink-0 snap-start snap-always"
  >
    <svg
      viewBox={`${box.x} ${box.y} ${box.width} ${box.height}`}
      className="w-full overflow-visible"
    >
      {posts.map((post, index) => (
        <BlogHexagon
          key={post.slug}
          post={post}
          x={grid[index].x}
          y={grid[index].y}
          link={linkTo(post.slug)}
        />
      ))}
      <g
        aria-hidden
        className="fill-(--color-hexagon) stroke-(--color-post-ink) motion-safe:animate-pulse"
      >
        {grid.slice(posts.length, posts.length + pending).map((cell, index) => (
          <polygon
            key={index}
            points={hexagonPoints()}
            transform={`translate(${cell.x} ${cell.y})`}
            strokeWidth={OUTLINE_WIDTH}
          />
        ))}
      </g>
    </svg>
    {failed && (
      <RetryAlert
        message="Couldn't load this page."
        onRetry={onRetry}
        className="absolute inset-0 justify-center text-lg"
      />
    )}
  </div>
);

const Pages = ({
  columns,
  desktop,
  linkTo,
}: {
  columns: number;
  desktop: boolean;
  linkTo: (slug: string) => BlogLink;
}) => {
  const scrollerRef = useRef<HTMLDivElement>(null);
  const [page, setPage] = useState(1);
  const reducedMotion = useMediaQuery(REDUCED_MOTION);
  const grid = honeycomb(columnHeights(columns, desktop));
  const perPage = grid.length;
  const {
    data,
    hasNextPage,
    isFetchingNextPage,
    isFetchNextPageError,
    fetchNextPage,
  } = useSuspenseInfiniteQuery(blogPostsQuery(perPage));
  const total = data.pages[0]?.total ?? 0;
  const pages = Math.max(1, Math.ceil(total / perPage));
  const posts = data.pages.flatMap((apiPage) => apiPage.posts);

  const loaded = data.pages.length;
  useEffect(() => {
    if (
      loaded < page &&
      hasNextPage &&
      !isFetchingNextPage &&
      !isFetchNextPageError
    )
      void fetchNextPage();
  }, [
    loaded,
    page,
    hasNextPage,
    isFetchingNextPage,
    isFetchNextPageError,
    fetchNextPage,
  ]);

  const { box, scale } = gridView(grid, columns, total);

  if (total === 0) return <p className="text-lg">No posts yet.</p>;

  const pageWidth = () =>
    scrollerRef.current?.firstElementChild?.clientWidth ?? 0;
  const onScroll = () => {
    const scroller = scrollerRef.current;
    const width = pageWidth();
    if (scroller && width > 0)
      setPage(Math.round(scroller.scrollLeft / width) + 1);
  };
  const turn = (next: number) =>
    scrollerRef.current?.scrollTo({
      left: (next - 1) * pageWidth(),
      behavior: reducedMotion ? "instant" : "smooth",
    });

  return (
    <div className="flex w-full flex-1 flex-col items-center justify-center gap-8">
      <div
        ref={scrollerRef}
        onScroll={onScroll}
        style={
          {
            "--grid-scale": scale,
            "--blog-columns": columns,
          } as CSSProperties
        }
        className={`flex w-full snap-x snap-mandatory [scrollbar-width:none] overflow-x-auto max-md:overscroll-x-contain ${
          pages > 1
            ? "scroll-pl-(--blog-strip-inset) pr-[calc(100%-var(--blog-strip-inset)-var(--blog-columns)*var(--blog-column-step))] pl-(--blog-strip-inset)"
            : "px-[calc((100%-var(--blog-columns)*var(--blog-column-step)*var(--grid-scale))/2)]"
        }`}
      >
        {Array.from({ length: pages }, (_, index) => {
          const number = index + 1;
          const near = Math.abs(number - page) <= 1;
          const first = index * perPage;
          const pagePosts = near ? posts.slice(first, first + perPage) : [];
          const missing = near
            ? Math.min(perPage, total - first) - pagePosts.length
            : 0;
          return (
            <GridPage
              key={number}
              posts={pagePosts}
              pending={isFetchNextPageError ? 0 : missing}
              current={number === page}
              failed={isFetchNextPageError && missing > 0}
              onRetry={() => void fetchNextPage()}
              grid={grid}
              box={box}
              linkTo={linkTo}
            />
          );
        })}
      </div>
      {pages > 1 && (
        <Pager
          label="Blog pages"
          noun="Page"
          current={page}
          count={pages}
          onStep={(step) => turn(page + step)}
        />
      )}
    </div>
  );
};

export const BlogGrid = ({
  linkTo,
}: {
  linkTo: (slug: string) => BlogLink;
}) => {
  const urgentDesktop = useMediaQuery(DESKTOP);
  const urgentColumns = useSyncExternalStore(subscribeToResize, () =>
    urgentDesktop ? fitColumns() : PHONE_COLUMNS,
  );
  const desktop = useDeferredValue(urgentDesktop);
  const columns = useDeferredValue(urgentColumns);

  return (
    <Pages
      key={`${desktop}-${columns}`}
      columns={columns}
      desktop={desktop}
      linkTo={linkTo}
    />
  );
};
