import { Suspense, lazy, useEffect, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { HtmlContent } from "@/components/HtmlContent";
import { profileQuery } from "@/lib/api";

const techIconModule = import("@/screens/Home/TechIcon").then(
  ({ TechIcon }) => ({ default: TechIcon }),
);

const TechIcon = lazy(() => techIconModule);

const ICON_SIZE = "size-8 md:size-9";

const Fallback = () => (
  <div className="article-body md:text-lg">
    <h2>
      Hi! I'm{" "}
      <a href="https://www.linkedin.com/in/mieszko-czubinski/">
        Mieszko Czubiński
      </a>
    </h2>
    <p>
      I'm a Systems Engineering student at the{" "}
      <a href="https://pwr.edu.pl/en/">
        University of Science and Technology in Wrocław
      </a>
      , co-president, Project Manager and developer at the Academic Circle{" "}
      <a href="https://wmsdev.pl/">WMS_DEV</a>, and a regular attendee of
      Hackathons.
    </p>
  </div>
);

export const Home = () => {
  const { data: sections, isError } = useQuery(profileQuery);
  const showFallback = isError || sections?.length === 0;
  const scrollRef = useRef<HTMLDivElement>(null);
  const endRef = useRef<HTMLDivElement>(null);
  const [scrolledToEnd, setScrolledToEnd] = useState(true);

  useEffect(() => {
    const root = scrollRef.current;
    const end = endRef.current;
    if (!root || !end) return;
    const observer = new IntersectionObserver(
      ([entry]) => setScrolledToEnd(entry.isIntersecting),
      { root },
    );
    observer.observe(end);
    return () => observer.disconnect();
  }, []);

  return (
    <section className="flex h-full flex-col md:pb-(--footer-height)">
      <div
        ref={scrollRef}
        className="min-h-0 flex-1 [scrollbar-width:none] overflow-y-auto"
      >
        <div className="mx-auto flex min-h-full max-w-3xl flex-col items-start justify-center gap-6 px-6 py-8 text-left md:px-12">
          <h1 className="sr-only">Mieszko Czubiński</h1>
          {showFallback && <Fallback />}
          {sections?.map((section) => (
            <section
              key={section.title}
              className="flex w-full flex-col items-start gap-3"
            >
              <HtmlContent html={section.html} className="md:text-lg" />
              {section.icons.length > 0 && (
                <ul className="flex flex-wrap gap-3">
                  {section.icons.map((icon) => (
                    <li key={icon.id || icon.name}>
                      <Suspense
                        fallback={<span className={`block ${ICON_SIZE}`} />}
                      >
                        <TechIcon icon={icon} className={ICON_SIZE} />
                      </Suspense>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          ))}
        </div>
        <div ref={endRef} aria-hidden className="h-px" />
      </div>
      <div
        aria-hidden
        className={`mx-auto w-full max-w-3xl px-6 transition-opacity duration-(--duration-fade) md:px-12 ${scrolledToEnd ? "opacity-0" : ""}`}
      >
        <div className="border-b" />
      </div>
    </section>
  );
};
