import { Background } from "@/components/Background";
import { Footer } from "@/components/Footer";
import { Header } from "@/components/Header";
import { Home } from "@/screens/Home/Home";

export const App = () => (
  <div className="h-dvh">
    <Background />
    <main className="relative flex h-full flex-col">
      <div className="flex h-full w-full shrink-0 flex-col">
        <Header title="Home" />
        <div className="min-h-0 flex-1">
          <Home />
        </div>
        <Footer className="md:hidden" />
      </div>
    </main>
    <Footer className="pointer-events-none fixed inset-x-0 bottom-0 max-md:hidden [&>*]:pointer-events-auto" />
  </div>
);
