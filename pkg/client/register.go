package client

import (
	"fmt"

	"github.com/cpu/goacmedns"
)

var (
	CNAME_INFO = `
To finalize the setup, you need to create a CNAME record pointing from _acme-challenge.%s
to the acme-dns domain %s

A correctly set up CNAME record should look like the following:

_acme-challenge.%s.     IN      CNAME   %s.

`
	CHECK_INFO = `
After setting up the CNAME record to your main DNS zone, you can use acme-dns-client to check the configuration.
This can be done by issuing command:
  acme-dns-client check -d %s

`
	CAA_INFO = `
A CAA record allows you to control additional certificate issuance safeguards. The currently supported
version allows the domain owner to control which certificate authorities are allowed to issue certificates for the domain in question.
The certificate authorities MUST check and respect the CAA records in the validation process.

There's also a standard (RFC 8657) that extends the CAA record to limit the issuance of certificates to a specific validation
method and/or to a specific ACME account. While they can be tested using staging environment of Let's Encrypt for example,
they're not enabled in the production yet. It is still be worthwhile to configure them so you'll be protected when the feature gets enabled.
`
)

// Register sets up the local acme-dns account for the domain. It reports
// success so scripted callers can act on a non-zero exit code.
//
// Unlike stock acme-dns, the acme-dns-smbind server does not issue
// credentials: the account's username/password ARE the smbind
// credentials, and the server checks on every update that smbind allows
// this account to modify the zone of the updated subdomain. The smbind
// user, password and subdomain therefore come from the operator (flags or
// interactive prompts), not from the server.
func (c *AcmednsClient) Register() bool {
	cstate := c.ConfigurationState(c.Config.Domain)

	smbindUser := c.Config.SmbindUser
	smbindPass := c.Config.SmbindPass
	subdomain := c.Config.Subdomain

	if cstate.HasAcmednsAccount() {
		// Pre-fill from the stored account so re-running the command
		// confirms/updates the existing credentials.
		if smbindUser == "" {
			smbindUser = cstate.Account.Username
		}
		if smbindPass == "" {
			smbindPass = cstate.Account.Password
		}
		if subdomain == "" {
			subdomain = cstate.Account.SubDomain
		}
	}

	if smbindUser == "" {
		smbindUser = TextPrompt("smbind username", "")
	}
	if smbindPass == "" {
		smbindPass = TextPrompt("smbind password", "")
	}
	if subdomain == "" {
		subdomain = TextPrompt("acme-dns subdomain (label under the acme-dns domain)", "")
	}
	if smbindUser == "" || smbindPass == "" || subdomain == "" {
		PrintError("smbind username, smbind password and subdomain are all required", 0)
		return false
	}

	acmeDnsDomain := c.Config.AcmeDnsDomain
	if acmeDnsDomain == "" {
		// University of Bremen default: the dedicated acme-dns smbind zone.
		// Other deployments must pass -acme-dns-domain explicitly.
		acmeDnsDomain = "acme.uni-bremen.de"
	}

	cstate.Account = goacmedns.Account{
		FullDomain: subdomain + "." + acmeDnsDomain,
		SubDomain:  subdomain,
		Username:   smbindUser,
		Password:   smbindPass,
		ServerURL:  c.Config.Server,
	}

	c.Debug("Adding the smbind acme-dns account to storage state")
	if err := c.Storage.Put(c.Config.Domain, cstate.Account); err != nil {
		PrintError(fmt.Sprintf("%s", err), 0)
		return false
	}

	c.Debug("Saving the acme-dns account storage to disk")
	if err := c.Storage.Save(); err != nil {
		PrintError(fmt.Sprintf("%s", err), 0)
		return false
	}
	PrintSuccess(fmt.Sprintf("acme-dns account for domain %s saved (smbind user %s, subdomain %s)\n",
		c.Config.Domain, smbindUser, subdomain), 0)

	if cstate.CorrectCNAME() {
		PrintSuccess("CNAME record seems to already be set up correctly, you are good to go", 0)
	} else {
		// Ask if user wants acme-dns-client to monitor CNAME change
		if YesNoPrompt("Do you want acme-dns-client to monitor the CNAME record change?", true) {
			c.CNAMESetupWizard(c.Config.Domain)
		} else {
			// if not, print post-check instruction
			c.PrintRegistrationInfo(c.Config.Domain, cstate.Account)
			fmt.Printf(CHECK_INFO, c.Config.Domain)
		}
	}

	if cstate.HasCAA() {
		c.Verbose("CAA record for the domain exists")
		if cstate.HasAccountURI() {
			c.Verbose("CAA accounturi for the domain exists")
		} else {
			fmt.Print(CAA_INFO)
			if YesNoPrompt("Do you wish to set up a CAA record with accounturi now?", false) {
				c.CAASetupWizard(c.Config.Domain)
			}
		}
	} else {
		fmt.Print(CAA_INFO)
		if YesNoPrompt("Do you wish to set up a CAA record now?", false) {
			c.CAASetupWizard(c.Config.Domain)
		}
	}
	return true
}

func (c *AcmednsClient) PrintRegistrationInfo(domain string, account goacmedns.Account) {
	fmt.Printf("Domain:         %s\n", account.FullDomain)
	c.Verbose(fmt.Sprintf("smbind user: %s\n", account.Username))
	fmt.Printf(CNAME_INFO, domain, account.FullDomain, domain, account.FullDomain)
}
