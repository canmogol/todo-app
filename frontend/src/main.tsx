import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App.tsx";
import { apiBaseUrl } from "./config.ts";
import "./index.css";

const root = document.getElementById("root");
if (root === null) {
  throw new Error("index.html has no #root element");
}
createRoot(root).render(
  <StrictMode>
    <App apiUrl={apiBaseUrl(import.meta.env.VITE_API_URL)} />
  </StrictMode>,
);
