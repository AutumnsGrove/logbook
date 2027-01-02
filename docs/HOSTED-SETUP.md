# Setting up the hosted copy

The checklist for Autumn: everything that needs the Cloudflare account, for the copy in
`docs/HOSTED.md`. No agent has run these. The commands are `cf` 1.4 (`npm install -g cf`), checked
with `--help` and `--dry-run` only.

Nothing here goes in the repo. The names, ids and hostname live in this repository's Actions secrets.
Each later slice adds its own steps below, in the order to do them.

## 1. Sign in and find your ids
    cf auth login
    cf accounts list                      # the account id
    cf zones list --name example.test     # your zone's id

Replace `example.test` with your zone, here and below.

## 2. Create the database
    cf d1 create --name <database name>

Keep the `uuid` it prints. The tables are created by the deploy, from `worker/migrations/`.

## 3. Make the deploy token
Look up the three permission group ids:

    cf accounts tokens permission-groups list --name "Workers%20Scripts%20Write"
    cf accounts tokens permission-groups list --name "D1%20Write"
    cf accounts tokens permission-groups list --name "Workers%20Routes%20Write"

Then make a token scoped to your account and the one zone:

    cf accounts tokens create --name logbook-hosted-deploy --policies '[
      {"effect":"allow","permission_groups":[{"id":"<scripts id>"},{"id":"<d1 id>"}],
       "resources":{"com.cloudflare.api.account.<account id>":"*"}},
      {"effect":"allow","permission_groups":[{"id":"<routes id>"}],
       "resources":{"com.cloudflare.api.account.zone.<zone id>":"*"}}
    ]'

It prints the token value once. This set of permissions has not been tried: if the deploy reports a
permission error, add the group it names to the token.

## 4. Give GitHub the values
Each command asks for the value, so nothing lands in your shell history.

    gh secret set CLOUDFLARE_ACCOUNT_ID
    gh secret set LOGBOOK_WORKER_NAME     # a name you choose for the Worker
    gh secret set LOGBOOK_D1_NAME         # the database name from step 2
    gh secret set LOGBOOK_D1_ID           # its uuid
    gh secret set LOGBOOK_HOSTNAME        # such as logbook.example.test
    gh secret set CLOUDFLARE_API_TOKEN    # last: this one turns deploys on

## 5. Deploy
    gh workflow run worker-deploy.yml
    gh run watch

The same workflow runs on every merge to `main`. It applies new migrations, deploys the Worker and
attaches the hostname. `cf` has no command for a Worker's custom domain, so the deploy does it from
`LOGBOOK_HOSTNAME`. The hostname must not already have a CNAME record. Its certificate appears in
public Certificate Transparency logs, so treat the name as findable, not secret.

Check it:

    curl -s https://<hostname>/healthz

That answers `{"status":"ok","version":"r..."}`.

## 6. Give it Matt's password
Do this after the first deploy, which creates the Worker. Matt picks the password with you and types
it into the script (twice, at least 12 characters, never shown). Only the hash leaves your machine.
It needs Node 22.18 or newer.

    cf workers secrets update LOGBOOK_PASSWORD_HASH --worker <worker name> --type secret_text \
      --text "$(node worker/scripts/hash-password.mjs)"

Then open `https://<hostname>` and sign in.

- **Error 1102 when signing in** means the password check went over the CPU limit. It takes more
  than the 10 ms a request gets on Workers Free, which Cloudflare tolerates now and then but does
  not promise. Workers Paid ($5 a month) settles it.
- **Changing the password:** run the command again. Browsers already signed in stay signed in.
- **Signing every browser out:** `cf d1 query <database uuid> --sql "DELETE FROM sessions"`.
- The Worker limits password tries itself. A Cloudflare rate-limiting rule on `POST /api/login` is
  an optional second layer.

## Try it on your own machine first
No account is needed:

    go run ./tools/task web
    cd worker
    pnpm run migrate:local
    cp .dev.vars.example .dev.vars        # then put a throwaway password's hash in it
    pnpm run dev                          # http://localhost:8787
