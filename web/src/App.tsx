import "@/App.scss";

import type { FC } from "react";

import PageBoundary from "@/components/PageBoundary";
import HeroPage from "@/features/heroes/HeroPage";

const App: FC = () => (
  <main className={"app"}>
    <h1>owstats</h1>
    <PageBoundary>
      <HeroPage />
    </PageBoundary>
  </main>
);

export default App;
