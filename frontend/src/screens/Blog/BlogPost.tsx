import { useSuspenseQuery } from "@tanstack/react-query";
import { HtmlContent } from "@/components/HtmlContent";
import { blogPostQuery } from "@/lib/api";
import { formatDate } from "@/utils/formatDate";

export const BlogPost = ({ slug }: { slug: string }) => {
  const { data: post } = useSuspenseQuery(blogPostQuery(slug));

  return (
    <article>
      <title>{`${post.title} · Mieszko Czubiński`}</title>
      <h3 className="text-4xl font-semibold">{post.title}</h3>
      <time dateTime={post.date} className="mt-2 block text-sm">
        {formatDate(post.date)}
      </time>
      <HtmlContent html={post.html} className="mt-8" />
    </article>
  );
};
