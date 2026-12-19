# acme-dns-client

A client software for [acme-dns](https://github.com/joohoi/acme-dns) with emphasis on usability and guidance through
setup and additional security safeguard mechanisms. It is designed for usage with existing ACME clients with minimal
configuration.

## Installation

This fork of [acme-dns-client](https://github.com/acme-dns/acme-dns-client) only works with the
[acme-dns-smbind](https://github.com/davrot/acme-dns-smbind) server: it uses your smbind
credentials as the API credentials and does not speak the upstream registration protocol.
There are no prebuilt binaries, build it from source (a Go toolchain is required, the module
targets Go 1.15 but any recent version works):

```
git clone https://github.com/davrot/acme-dns-client
cd acme-dns-client
go build
sudo mv acme-dns-client /usr/local/bin
```

It is designed to run on the same machine as Certbot, since it reads Certbot's configuration
and acts as its authentication hook.

## Features

- acme-dns account setup with **smbind credentials** (the server performs a smbind zone-permission check on every update; it issues no credentials of its own)
- Guided CNAME record creation
- Guided CAA record creation
- Modular ACME client support for CAA record creation guidance (for ACME-CAA accounturi)
- Configuration checks to ensure operation (CNAME record, account existence)
- Interactive setup

## Example usage with Certbot

### 1. Create a new ACME account

```
# sudo certbot register
```

This creates a new ACME account that is used internally by Certbot. In case you are not planning to set up
CAA record, this step can be omitted.

### 2. Create a new acme-dns account for your domain and set it up

```
# sudo acme-dns-client register -d your.domain.example.org \
    -s http://acme-dns.your.org:8443 \
    -acme-dns-domain acme-dns.your.org \
    -smbind-user your.smbind.user -smbind-pass your-smbind-password \
    -subdomain a097455b
```

This saves an acme-dns account locally for `your.domain.example.org` using your **smbind** user, password and the
acme-dns subdomain. There is no registration call to the server: the acme-dns-smbind server checks on every update
that your smbind account is allowed to modify the zone of the updated subdomain, and declines the update otherwise.
Any of `-smbind-user`, `-smbind-pass`, `-subdomain` that are not given will be prompted for interactively.

For scripted setups, add `-no-prompt`: every prompt is answered "no" without reading stdin, so the CNAME record to
create is printed and the command exits instead of waiting for it. `register` exits non-zero if the account can't
be saved.

The only DNS records this flow needs are a single `_acme-challenge` **CNAME** in your zone (pointing to the
subdomain on the acme-dns domain) and the **TXT** record the acme-dns server answers for that subdomain. The server
stores nothing else, so there is no way to abuse it for anything beyond the ACME challenge.

After account creation, the user is guided through proper CNAME record creation for the main DNS zone for domain
`your.domain.example.org`.

Optionally the same will be done for CAA record creation. `acme-dns-client` will attempt to read the account URL from
active Certbot configuration (created in step 1)

`acme-dns-client` will monitor the DNS record changes to ensure they are set up correctly.

### 3. Run Certbot to obtain a new certificate

```
# sudo certbot certonly --manual --preferred-challenges dns \
    --manual-auth-hook 'acme-dns-client' \
    --manual-reauth-hook 'acme-dns-client' -d your.domain.example.org 
```

This runs Certbot and instructs it to obtain a new certificate for domain `your.domain.example.org` by using a DNS 
challenge and `acme-dns-client` as the authenticator. The bare `acme-dns-client` command reads the validation token 
from Certbot's environment (`ACME_VALIDATION`/`DOMAIN`) and pushes it to the acme-dns server, so it works as both 
auth and reauth hook. The `--manual-reauth-hook` is required for unattended renewals: without it `certbot renew`
would stop and ask for manual confirmation.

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
  Create an acme-dns account for domain example.org using smbind credentials:
    acme-dns-client register -d example.org -acme-dns-domain acme.example.org \
        -smbind-user jane.doe -smbind-pass secret -subdomain a097455b

  (omitted -smbind-user / -smbind-pass / -subdomain will be prompted for)

  Check the configuration of example.org and the corresponding acme-dns account:
    acme-dns-client check -d example.org

  Check the configuration of all the domains and acme-dns accounts registered on this machine:
    acme-dns-client check

  Print help for a "register" command:
    acme-dns-client register --help

```
