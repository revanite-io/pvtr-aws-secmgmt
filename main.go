package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/revanite-io/pvtr-aws-secmgmt/data"
	"github.com/revanite-io/pvtr-aws-secmgmt/evaluation_plans"

	"github.com/gemaraproj/go-gemara"

	"github.com/privateerproj/privateer-sdk/command"
	"github.com/privateerproj/privateer-sdk/config"
	"github.com/privateerproj/privateer-sdk/pluginkit"
	"github.com/privateerproj/privateer-sdk/shared"
)

var (
	// Version is to be replaced at build time by the associated tag
	Version = "0.0.0"
	// VersionPostfix is a marker for the version such as "dev", "beta", "rc", etc.
	VersionPostfix = "dev"
	// GitCommitHash is the commit at build time
	GitCommitHash = ""
	// BuiltAt is the actual build datetime
	BuiltAt = ""

	PluginName = "pvtr-aws-secmgmt"
	// RequiredVars are config vars the loader cannot run without. The SDK
	// refuses to run when one is missing, so steps never see a partial payload.
	RequiredVars = []string{}

	//go:embed data/catalogs
	files   embed.FS
	dataDir = filepath.Join("data", "catalogs")
)

func main() {
	Version = fullVersion(Version, VersionPostfix)

	if err := run(os.Args[1:]); err != nil {
		os.Exit(shared.InternalError)
	}
}

// run builds the orchestrator and plugin command, then executes the command
// with args. It holds everything main does except exiting, so tests can call
// it. It prints orchestrator errors itself; cobra already prints command errors.
func run(args []string) error {
	orchestrator, err := newOrchestrator(dataDir, files)
	if err != nil {
		fmt.Printf("Error building orchestrator: %v\n", err)
		return err
	}

	runCmd := command.NewPluginCommands(
		PluginName,
		Version,
		GitCommitHash,
		BuiltAt,
		orchestrator,
	)
	runCmd.SetArgs(args)

	return runCmd.Execute()
}

// fullVersion appends the postfix to the version, if there is one.
func fullVersion(version, postfix string) string {
	if postfix == "" {
		return version
	}
	return fmt.Sprintf("%s-%s", version, postfix)
}

// newOrchestrator wires the loader, target builder, reference catalogs and
// evaluation suites. It takes the catalog location so tests can point it at a
// directory that does not exist.
func newOrchestrator(catalogDir string, catalogFS fs.FS) (*pluginkit.EvaluationOrchestrator, error) {
	orchestrator := &pluginkit.EvaluationOrchestrator{
		PluginName:    PluginName,
		PluginVersion: Version,
		PluginUri:     "github.com/revanite-io/pvtr-aws-secmgmt",
		// Publisher and License are inert at run time and required only to publish
		// to grc.store: Publisher is your grc.store namespace, License an SPDX expression.
		Publisher: "revanite-io",
		License:   "Apache-2.0",
	}
	orchestrator.AddLoader(data.Loader)

	orchestrator.AddTargetBuilder(buildTarget)

	if err := orchestrator.AddReferenceCatalogs(catalogDir, catalogFS); err != nil {
		return nil, fmt.Errorf("loading catalog: %w", err)
	}

	orchestrator.AddRequiredVars(RequiredVars)

	// Typed registration: the SDK asserts the payload type once and keeps each
	// step's function name in the results, so steps need no payload guard.
	if err := pluginkit.AddEvaluationSuiteTyped(orchestrator, "CCC.SecMgmt.Controls", nil, evaluation_plans.Suite_CCC_SecMgmt_Controls); err != nil {
		return nil, fmt.Errorf("adding evaluation suite: %w", err)
	}

	return orchestrator, nil
}

// buildTarget identifies what was evaluated in the log's target field, e.g.
// from c.Vars. Any field left empty falls back to the service name.
func buildTarget(c *config.Config) gemara.Resource {
	return gemara.Resource{}
}
