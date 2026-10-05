# Cloud with Baks dashboard

Next.js + TypeScript + Tailwind + shadcn/ui ops console for Cloud with Baks.

Design contract: Avni inset shell (cream canvas `#f5f1ec`, white content plane, hairline borders, no drop shadows, light only). Product teal for links and focus; warm sand for active nav; Avni indigo reserved for Models / AI. Geist sans. Radii 4 / 8 / 12 / 16.

```bash
npm install
npm run dev
```

Runs on [http://127.0.0.1:43121](http://127.0.0.1:43121) and expects the control plane at `NEXT_PUBLIC_BAKS_API_URL` (default `http://127.0.0.1:43122`).

## Routes

| Path | Section |
|---|---|
| `/` | Dashboard |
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

## Accessibility

- Skip link to `#main-content` in the app shell (visible on focus)
- Breadcrumbs mark the current page with `aria-current="page"`
- Form fields use visible labels or `aria-label` / `htmlFor`
- Status and errors use `aria-live` (`polite` for action feedback, `assertive` / `role="alert"` for hard failures)
- Command palette and deploy wizard expose labelled dialog titles for screen readers
