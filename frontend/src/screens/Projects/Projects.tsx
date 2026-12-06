import { QueryBoundary } from "@/components/QueryBoundary";
import { ProjectStack } from "@/screens/Projects/ProjectStack";

export const Projects = () => (
  <section
    aria-labelledby="projects-heading"
    className="flex h-full flex-col items-center justify-center gap-8 max-md:py-12"
  >
    <h2 id="projects-heading" className="sr-only">
      Projects
    </h2>
    <QueryBoundary
      loading={<p>Loading projects…</p>}
      error="Couldn't load the projects."
    >
      <ProjectStack />
    </QueryBoundary>
  </section>
);
