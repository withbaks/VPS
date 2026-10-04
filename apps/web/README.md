# Cloud with Baks dashboard

Next.js + TypeScript + Tailwind + shadcn/ui ops console for Cloud with Baks.

Avni shell contract: inset cream canvas, white content card, Geist, light/dark, sidebar, and ⌘K.

```bash
npm install
npm run dev
```

Runs on [http://127.0.0.1:43121](http://127.0.0.1:43121) and expects the control plane at `NEXT_PUBLIC_BAKS_API_URL` (default `http://127.0.0.1:43122`).

## Routes

| Path | Section |
|---|---|
| `/` | Overview |
| `/apps` | Apps + deploy status |
| `/logs` | Logs and rollback |
| `/metrics` | Basic metrics |
| `/scale` | Horizontal scale |
| `/rollouts` | Rollout activity |
| `/github` | GitHub connect |
| `/previews` | Preview deploys |
| `/policy` | Deploy policy |
| `/addons` | Managed addons |
| `/secrets` | Encrypted secrets |
| `/models` | Model hosting |
| `/teams` | Teams and members |
