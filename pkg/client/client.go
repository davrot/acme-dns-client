package client

import "github.com/cpu/goacmedns"

type AcmednsClient struct {
	Config  *Config
	Storage goacmedns.Storage
}

type Config struct {
	Verbose   bool
	Debug     bool
	Domain    string
	Server    string
	DNSServer string
	// smbind credentials and subdomain used for the acme-dns-smbind
	// permission check. These are sent with every update as X-Api-User /
	// X-Api-Key and must be a smbind account allowed to modify the zone of
	// the updated subdomain.
	SmbindUser string
	SmbindPass string
	Subdomain  string
	// AcmeDnsDomain is the acme-dns server's own domain (the zone it serves,
	// e.g. the smbind zone). The account's FullDomain is
	// <subdomain>.<acme-dns-domain> and the CNAME must point there.
	AcmeDnsDomain string
}

func NewAcmednsConfig() *Config {
	return &Config{
		Verbose: false,
		Debug:   false,
		Domain:  "",
		Server:  "",
	}
}

func NewAcmednsClient(storagepath string) *AcmednsClient {
	return &AcmednsClient{
		Config:  NewAcmednsConfig(),
		Storage: goacmedns.NewFileStorage(storagepath, 0600),
	}
}

func (c *AcmednsClient) Debug(input string) {
	if c.Config.Debug {
		PrintDebug(input, 0)
	}
}

func (c *AcmednsClient) Verbose(input string) {
	if c.Config.Verbose || c.Config.Debug {
		PrintDebug(input, 0)
	}
}
