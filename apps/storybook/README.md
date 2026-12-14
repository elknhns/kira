# Storybook (deploy)

Folder ini hanya konfigurasi deploy untuk project Vercel terpisah `kira-storybook` (Root Directory:
`apps/storybook`). Story dan konfigurasi Storybook ada di `apps/web` (`.storybook/`, `*.stories.tsx`);
build-nya ditulis ke `apps/storybook/dist`. Deploy dilewati bila `apps/web`, folder ini, dan lockfile tidak berubah.
