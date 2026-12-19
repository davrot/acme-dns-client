package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/acme-dns/acme-dns-client/pkg/client"
)

const (
	VERSION = "0.3"
)

// storagepath is the location of the client storage file. It can be
// overridden with the ACME_DNS_STORAGE environment variable (useful for
// testing and for running without access to /etc).
var storagepath = func() string {
	if p := os.Getenv("ACME_DNS_STORAGE"); p != "" {
		return p
	}
	return "/etc/acmedns/clientstorage.json"
}()

func main() {
	conf := client.NewAcmednsConfig()
	flag.Usage = UsageGeneric

	checkFlags := flag.NewFlagSet("check", flag.ExitOnError)
	checkFlags.BoolVar(&conf.Verbose, "v", false, "Verbose output")
	checkFlags.BoolVar(&conf.Debug, "vv", false, "Very verbose (DEBUG) output")
	checkFlags.StringVar(&conf.DNSServer, "ns", "1.1.1.1:53", "Fallback DNS server and port to use for lookups")
	checkFlags.StringVar(&conf.Domain, "d", "", "Target domain name")

	checkFlags.Usage = FSUsage(checkFlags)

	registerFlags := flag.NewFlagSet("register", flag.ExitOnError)
	registerFlags.BoolVar(&conf.Verbose, "v", false, "Verbose output")
	registerFlags.BoolVar(&conf.Debug, "vv", false, "Very verbose (DEBUG) output")
	registerFlags.StringVar(&conf.DNSServer, "ns", "1.1.1.1:53", "Fallback DNS server and port to use for lookups")
	registerFlags.StringVar(&conf.Domain, "d", "", "Target domain name")
	registerFlags.StringVar(&conf.Server, "s",
		"https://acme.uni-bremen.de", "Acme-dns server instance to use (university default)")
	registerFlags.StringVar(&conf.SmbindUser, "smbind-user", "",
		"smbind username used for the acme-dns-smbind permission check (prompted if empty)")
	registerFlags.StringVar(&conf.SmbindPass, "smbind-pass", "",
		"smbind password used for the acme-dns-smbind permission check (prompted if empty)")
	registerFlags.StringVar(&conf.Subdomain, "subdomain", "",
		"acme-dns subdomain label under the acme-dns domain (prompted if empty)")
	registerFlags.StringVar(&conf.AcmeDnsDomain, "acme-dns-domain", "",
		"the acme-dns server's domain/zone (e.g. the smbind zone). Defaults to acme.uni-bremen.de (university)")
	registerFlags.BoolVar(&client.NoPrompt, "no-prompt", false,
		"answer no to every prompt without reading stdin, for use from scripts")

	registerFlags.Usage = FSUsage(registerFlags)

	listFlags := flag.NewFlagSet("list", flag.ExitOnError)
	listFlags.BoolVar(&conf.Verbose, "v", false, "Verbose output")
	listFlags.BoolVar(&conf.Debug, "vv", false, "Very verbose (DEBUG) output")
	listFlags.StringVar(&conf.DNSServer, "ns", "1.1.1.1:53", "Fallback DNS server and port to use for lookups")

	listFlags.Usage = FSUsage(listFlags)

	// Server flag for validation
	flag.StringVar(&conf.Server, "s",
		"https://acme.uni-bremen.de", "Acme-dns server instance to use (university default)")

	err := preflight()
	if err != nil {
		fmt.Printf("Error while starting up: %s\n", err)
		os.Exit(1)
	}
	// Preflight should have ensured that we have the storagepath structure created
	adnsClient := client.NewAcmednsClient(storagepath)
	adnsClient.Config = conf

	if len(os.Args) < 2 {
		flag.Parse()
		if !adnsClient.Validation() {
			UsageGeneric()
			os.Exit(1)
		}
		// Successfully validated
		os.Exit(0)
	}

	switch os.Args[1] {
	case "check":
		checkFlags.Parse(os.Args[2:])
		// Remove *. as the wildcard CNAME path is the same as the main domains
		conf.Domain = strings.Replace(conf.Domain, "*.", "", -1)
		adnsClient.CheckAndPrint()
	case "register":
		registerFlags.Parse(os.Args[2:])
		// Remove *. as the wildcard CNAME path is the same as the main domains
		conf.Domain = strings.Replace(conf.Domain, "*.", "", -1)
		if !adnsClient.Register() {
			os.Exit(1)
		}
	case "list":
		listFlags.Parse(os.Args[2:])
		adnsClient.List()
	default:
		// This handles --help, -h etc and if found, exits.
		flag.Parse()
		// We reach this only if no --help etc. was found
		if !adnsClient.Validation() {
			UsageGeneric()
			os.Exit(1)
		}
	}
}

func preflight() error {
	var err error
	if _, err = os.Stat(filepath.Dir(storagepath)); os.IsNotExist(err) {
		err = os.Mkdir(filepath.Dir(storagepath), 0700)
	}
	return err
}
