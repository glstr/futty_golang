/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_GOOGLE_CLIENT_ID?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

type GoogleCredentialResponse = { credential: string }

type GoogleAccountsId = {
  initialize(options: { client_id: string; callback: (resp: GoogleCredentialResponse) => void }): void
  renderButton(parent: HTMLElement, options: Record<string, string | number>): void
}

interface Window {
  google?: { accounts: { id: GoogleAccountsId } }
}
