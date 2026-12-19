# acme-dns-client

Client for the [acme-dns-smbind](https://github.com/davrot/acme-dns-smbind) server: it uses
your **smbind credentials** as the API credentials (the server performs a smbind zone-permission
check **and a per-site CNAME check** on every update and issues no credentials of its own) and
acts as a Certbot auth/reauth hook for **dns-01** challenges.

This fork is tuned for the **University of Bremen** deployment: the acme-dns server at
**`acme.uni-bremen.de`** (smbind zone at [smbind.zfn.uni-bremen.de](https://smbind.zfn.uni-bremen.de/))
and **HARICA** as the certificate authority. If your acme-dns server or CA differs, override
the `-s` / `-acme-dns-domain` flags and see [For other institutions](#for-other-institutions).

> **Examples below:** all examples use the dedicated smbind zone **`acme.uni-bremen.de`** as the
> acme-dns domain. If a different zone name was chosen, substitute it throughout.

## When you need this (dns-01) vs plain http-01

- **http-01 (default, no acme-dns):** if your host can serve
  `http://<domain>/.well-known/acme-challenge/`, use plain certbot http-01 — no acme-dns
  needed at all. Full setup guide: [http-01 setup (no acme-dns)](#http-01-setup-no-acme-dns) below.
- **dns-01 (this client):** use it when http-01 is impossible — Docker hosts without port 80
  exposed, cloud VMs, firewalled or NATed systems, etc. Full setup guide:
  [dns-01 setup (via acme-dns)](#dns-01-setup-via-acme-dns) below.
- **No challenge at all:** if your domain already has an active **Domain Control Validation
  (DCV)** in [HARICA CertManager](https://cm.harica.gr/), HARICA reuses that validation and
  will not ask any ACME challenge — request the certificate directly, no setup needed.

## Installation

This client only works with the [acme-dns-smbind](https://github.com/davrot/acme-dns-smbind)
server; it does not speak the upstream registration protocol. There are no prebuilt binaries,
build it from source (requires Go 1.27 or newer — `make setup` finds or installs the
toolchain):

```
git clone https://github.com/davrot/acme-dns-client
cd acme-dns-client
make            # or: go build
sudo mv acme-dns-client /usr/local/bin
```

It is designed to run on the same machine as Certbot, since it reads Certbot's configuration
and acts as its authentication hook.

## http-01 setup (no acme-dns)

If your host can serve `http://<domain>/.well-known/acme-challenge/`, no acme-dns is needed
at all — plain certbot http-01 is enough. The following is the university's standard
Docker + nginx flow, rewritten from the mscneuro wiki
(<https://mscneuro.neuro.uni-bremen.de/index.php/AMCE_SSL>) so it survives the wiki.

The **Key ID**, **HMAC Key** and **Server URL** for all certbot commands below come from
[CertManager](https://cm.harica.gr/Acme) (Academic Login) — the same account as in
[Step 3](#step-3--get-the-certificate-certbot--harica).

### 1. Serve the challenge directory

Create the challenge directory on the host and let nginx serve it on port 80 — the ACME
location **must come before** the HTTPS redirect:

```nginx
server {
    listen 80 default_server;
    listen [::]:80 default_server;
    server_name _;
    # ACME challenge — must come before the redirect
    location /.well-known/acme-challenge/ {
        root /var/www/acme;
    }
    # Everything else redirects to HTTPS
    location / {
        return 301 https://$host$request_uri;
    }
}
```

Mount it into the nginx container (read-only is fine) and reload:

```yaml
volumes:
  - "./nginx.conf:/etc/nginx/nginx.conf:ro"
  - "/var/www/acme:/var/www/acme:ro"
```

```bash
cd /your/nginx/compose/dir
docker compose up -d nginx
```

If port 80 is firewalled, open it first, e.g. `sudo ufw-docker allow nginx 80/tcp`.

### 2. Issue the first certificate

```bash
sudo apt install -y certbot

sudo certbot certonly \
  --webroot --webroot-path /var/www/acme \
  --non-interactive --agree-tos \
  --email <your-email> \
  --eab-kid <Key ID> --eab-hmac-key <HMAC Key> \
  --server <Server URL> \
  --domain your.site.uni-bremen.de
```

Add further `--domain` flags for additional names — every one of them must be reachable
over HTTP for the challenge.

### 3. Deploy the new certificate

Replace the manually mounted key/cert in the compose file with the letsencrypt paths:

```yaml
volumes:
  - "./nginx.conf:/etc/nginx/nginx.conf:ro"
  # - "./key.pem:/certs/key.pem:ro"
  # - "./ca.pem:/certs/ca.pem:ro"
  - "/etc/letsencrypt/live/your.site.uni-bremen.de/fullchain.pem:/certs/ca.pem:ro"
  - "/etc/letsencrypt/live/your.site.uni-bremen.de/privkey.pem:/certs/key.pem:ro"
  - "/var/www/acme:/var/www/acme:ro"
```

```bash
docker compose up -d nginx
```

### 4. Automatic renewal

Deploy hook so a renewed certificate is picked up by the web server automatically:

```bash
cat > /etc/letsencrypt/renewal-hooks/deploy/reload-nginx.sh <<'EOF'
#!/bin/bash
docker restart nginx        # or: docker compose -f /your/compose/file restart nginx
EOF
chmod +x /etc/letsencrypt/renewal-hooks/deploy/reload-nginx.sh
```

Check that the certbot timer exists (`systemctl list-timers | grep certbot`), test renewal
with `sudo certbot renew --dry-run --server <Server URL>`, and force one when needed with
`sudo certbot renew --force-renewal`.

## dns-01 setup (via acme-dns)

Three steps: prepare the DNS records in smbind, register an acme-dns account with your
smbind credentials, then let Certbot issue the certificate.

### Step 1 — DNS records (one-time, per domain)

At the University of Bremen the CNAME record is created by the **central DNS team** —
regular smbind users may only add A records to their own zones. File a request with the
central team (contact via the [university DNS service page](https://www.uni-bremen.de/dezernat8/basisdienste/weitere-it-dienste/domain-name-service-dns))
and hand them this exact record for your domain:

1. **CNAME** — this is what points the challenge to the acme-dns server:

   ```
   _acme-challenge.your-site.uni-bremen.de.  CNAME  a097455b.acme.uni-bremen.de.
   ```

   `a097455b` is the **subdomain label** you will register in the next step — pick any unique
   label (e.g. derived from the hostname). The CNAME *name* must always be
   `_acme-challenge.your-site.uni-bremen.de.`; only the target changes per site.

   The CNAME target must be under the acme-dns domain that is **delegated to the acme-dns
   server** in the `uni-bremen.de` zone — a one-off operator step described in the
   [server README](https://github.com/davrot/acme-dns-smbind#dns-records-to-set-up).
   Until the delegation exists, the challenge TXT cannot be reached by the CA and the
   certificate request will time out.

   **Why one CNAME per site, not one for all sites?** Every issuance needs its own 43-char
   challenge token, and one DNS name can only hold one value — a shared redirect (e.g. a
   wildcard) would make two sites overwrite each other's challenge. The CNAME is created
   **once** per site and is reused by all future renewals of that site.

2. **CAA (optional)** — the central team can add this in the same request, to restrict your
   domain's certificates to HARICA:

   ```
   your-site.uni-bremen.de.  CAA  0 issue "harica.gr"
   ```

   (No CAA at all also works; a CAA naming a *different* CA would block HARICA.)

You do **not** need an A/AAAA/MX record on the acme-dns domain for this — the server answers
the challenge TXT itself, and your own zone serves nothing but the CNAME.

If the CNAME check in the next step behaves oddly (e.g. a local resolver caching stale
answers), re-check against the university's authoritative nameservers directly:

```
sudo acme-dns-client check -d your-site.uni-bremen.de -ns 134.102.20.20:53
```

### Step 2 — Register the acme-dns account

```
sudo acme-dns-client register -d your-site.uni-bremen.de \
    -smbind-user your.smbind.user -smbind-pass your-smbind-password \
    -subdomain a097455b
```

This saves an acme-dns account locally for `your-site.uni-bremen.de` (in
`/etc/acmedns/clientstorage.json`, mode 0600; override the location with the
`ACME_DNS_STORAGE` environment variable) using your **smbind** user, password and the
acme-dns subdomain. There is no registration call to the server: the acme-dns-smbind server
checks on every update that (1) your smbind account is allowed to modify the **zone containing
your site** and (2) your site's `_acme-challenge` record CNAMEs to the subdomain's label,
and declines the update otherwise. (Your smbind account therefore needs **modify** rights on
**your own site's zone** — the same rights you already have for its A records. You do **not**
need any rights on the `acme.uni-bremen.de` zone itself; see the
[server's permission model](https://github.com/davrot/acme-dns-smbind#permission-model).)

Any of `-smbind-user`, `-smbind-pass`, `-subdomain` that are not given will be prompted for
interactively. `-s` defaults to `https://acme.uni-bremen.de` and `-acme-dns-domain` defaults
to `-d`; only override them for other acme-dns deployments.

For scripted setups, add `-no-prompt`: every prompt is answered "no" without reading stdin, so
the CNAME record to create is printed and the command exits instead of waiting for it.
`register` exits non-zero if the account can't be saved.

The client checks the CNAME for you (and optionally guides you through the CAA record). It
monitors the DNS records until they are set up correctly.

### Step 3 — Get the certificate (Certbot + HARICA)

1. **Your HARICA ACME account:** log in to
   [CertManager](https://cm.harica.gr/Login) (Academic Login), open **ACME**, create your
   endpoint, and note from the **Details** tab:
   - the **Server URL** (`https://acme.harica.gr/<alias>/directory`),
   - the **Key ID** and **HMAC Key** (External Account Binding).

   Non-admin users: ask your enterprise admin to create the endpoint. HARICA guides:
   [ACME Instructions](https://www.harica.gr/en/guides/acme-instructions/),
   [Flexible ACME](https://www.harica.gr/en/guides/harica-flexible-acme/).

2. **Run Certbot** with the client as auth/reauth hook and the dns-01 challenge:

   ```
   sudo certbot certonly --manual --preferred-challenges dns-01 \
       --manual-auth-hook 'acme-dns-client' \
       --manual-reauth-hook 'acme-dns-client' \
       --eab-kid <Key ID> --eab-hmac-key <HMAC Key> \
       --server <Server URL from CertManager> \
       --email <your-email> --agree-tos --non-interactive \
       -d your-site.uni-bremen.de
   ```

   When Certbot reaches the DNS challenge, the hook runs `acme-dns-client`, which reads the
   43-character validation token from Certbot's environment (`CERTBOT_VALIDATION` /
   `CERTBOT_DOMAIN`) and pushes it to the acme-dns server. `--manual-reauth-hook` is required
   for unattended renewals: without it `certbot renew` would stop and ask for manual
   confirmation.

   The EAB flags (`--eab-kid` / `--eab-hmac-key`) are only needed for this **first**
   certificate — Certbot remembers the account (including the EAB) afterwards.

3. **Deploy the certificate** wherever your web server reads it (the university guide shows
   the Docker/nginx variant; add a `renewal-hooks/deploy` script that reloads your web server,
   e.g. `docker restart nginx`).

4. **Crontab and forget** — the certbot timer renews automatically; the hooks run
   unattended. Test with:

   ```
   sudo certbot renew --dry-run --server <Server URL from CertManager>
   ```

   Note there is no cleanup step: after each challenge the 43-character TXT remains on the
   acme-dns server until the next challenge overwrites it. This is by design — the value is a
   single-use challenge hash and the server stores nothing else.

## Features

- acme-dns account setup with **smbind credentials**
- Guided CNAME record creation
- Guided CAA record creation (HARICA: `issue "harica.gr"`)
- Configuration checks to ensure operation (CNAME record, account existence)
- Interactive setup, and `-no-prompt` for scripted setups

## Usage

```
acme-dns-client - v0.3

Usage:	acme-dns-client COMMAND [OPTIONS]

Commands:
  register		Register a new acme-dns account for a domain
  check			Check the configuration and settings of existing acme-dns accounts
  list			List all the existing acme-dns accounts and perform simple CNAME checks for them

Options:
  --help		Print this help text

To get help for specific command, use:
  acme-dns-client COMMAND --help

EXAMPLE USAGE:
  Create an acme-dns account for domain your-site.uni-bremen.de using your
  smbind credentials (university defaults: acme-dns at acme.uni-bremen.de):
    acme-dns-client register -d your-site.uni-bremen.de \
        -smbind-user your.smbind.user -smbind-pass secret -subdomain a097455b

  (omitted -smbind-user / -smbind-pass / -subdomain will be prompted for)

  Check the configuration of your-site.uni-bremen.de and the corresponding acme-dns account:
    acme-dns-client check -d your-site.uni-bremen.de

  Check the configuration of all the domains and acme-dns accounts registered on this machine:
    acme-dns-client check

  Print help for a "register" command:
    acme-dns-client register --help

```

## For other institutions

- **Different acme-dns server:** pass `-s https://your-acme-dns.example` (and
  `-acme-dns-domain your-acme-dns.example` if the zone differs from the target domain) to
  `register` — and put the same URL in the `--manual-auth-hook`/`--manual-reauth-hook`
  commands, e.g. `--manual-auth-hook 'acme-dns-client -s https://your-acme-dns.example'`.
- **Different CA:** the client is CA-agnostic — it only pushes the challenge TXT. Use your CA's
  Server URL / EAB values (or none) in the certbot command and set the CAA record to your CA's
  domain if you use CAA.
- **Different smbind:** the credentials you pass are sent to the acme-dns-smbind *server*,
  which checks them against its configured smbind instance — so any user/password valid for
  that instance's zone works.

## Upstream

This project is a fork of [acme-dns/acme-dns-client](https://github.com/acme-dns/acme-dns-client);
see upstream for the original design and issue tracker.

## License

acme-dns-client is released under the [MIT License](https://www.opensource.org/licenses/MIT).
