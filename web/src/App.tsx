import type { FC } from "react";

import ServerStatus from "@/features/health/ServerStatus";

const App: FC = () => (
  <main>
    <h1>owstats</h1>
    <ServerStatus />
  </main>
);

export default App;
