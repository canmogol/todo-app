interface ImportMetaEnv {
  /** Base URL of the backend, set at build time (`VITE_API_URL=https://api.example.invalid npm run build`). */
  readonly VITE_API_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
