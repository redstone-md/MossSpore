package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/moss/mossspore/internal/spore"
	"github.com/moss/mossspore/internal/version"
)

func main() {
	var (
		configPath = flag.String("config", "", "path to config file")
		meshID     = flag.String("mesh-id", "", "mesh network identifier (overrides config)")
		listenPort = flag.Int("listen-port", 0, "listen port (0 = OS-assigned, overrides config)")
		verbose    = flag.Bool("v", false, "verbose logging")
		showVer    = flag.Bool("version", false, "print version and exit")
		relayIDOf  = flag.String("relay-id", "", "print the relay id of this identity file and exit")
	)
	flag.Parse()

	if *showVer {
		fmt.Println(version.Info())
		os.Exit(0)
	}

	// The relay id a fast relay certificate is issued for. It reads the
	// identity without starting the node, which would create one.
	if flagSet("relay-id") {
		id, err := spore.RelayID(*relayIDOf)
		if err != nil {
			log.Fatalf("relay id: %v", err)
		}
		fmt.Println(id)
		os.Exit(0)
	}

	cfg := resolveConfig(*configPath, *meshID, *listenPort, *verbose)

	if cfg.Verbose {
		log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	} else {
		log.SetFlags(log.Ldate | log.Ltime)
	}

	log.Printf("starting %s", version.Info())

	sp, err := spore.New(cfg)
	if err != nil {
		log.Fatalf("fatal: %v", err)
	}

	if err := sp.Start(); err != nil {
		log.Fatalf("fatal: %v", err)
	}

	sp.WaitSignal()
}

// resolveConfig layers the config file, MOSSSPORE_* environment variables
// and CLI flags, each over the one before.
func resolveConfig(configPath, meshID string, listenPort int, verbose bool) spore.Config {
	cfg := spore.DefaultConfig()

	if configPath != "" {
		raw, err := os.ReadFile(configPath)
		if err != nil {
			log.Fatalf("cannot read config %s: %v", configPath, err)
		}
		if err := json.Unmarshal(raw, &cfg); err != nil {
			log.Fatalf("cannot parse config %s: %v", configPath, err)
		}
		log.Printf("loaded config from %s", configPath)
	}

	if err := cfg.ApplyEnv(); err != nil {
		log.Fatalf("invalid environment: %v", err)
	}
	cfg.Normalize()

	if meshID != "" {
		cfg.MeshID = meshID
	}
	if flagSet("listen-port") {
		cfg.ListenPort = listenPort
	}
	cfg.Verbose = cfg.Verbose || verbose

	if err := validateConfig(cfg); err != nil {
		log.Fatalf("invalid config: %v", err)
	}

	return cfg
}

func validateConfig(cfg spore.Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if cfg.IdentityPath != "" {
		dir := filepath.Dir(cfg.IdentityPath)
		if err := os.MkdirAll(dir, 0700); err != nil {
			return fmt.Errorf("cannot create identity directory %s: %w", dir, err)
		}
	}
	return nil
}

// flagSet reports whether name was given on the command line, even as empty.
func flagSet(name string) bool {
	set := false
	flag.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	return set
}
