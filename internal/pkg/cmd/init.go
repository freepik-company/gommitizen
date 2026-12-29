package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"github.com/freepik-company/gommitizen/internal/app/gommitizen/config"
	"github.com/freepik-company/gommitizen/internal/app/gommitizen/git"
)

const (
	initBumpFlagName = "bump-changelog"
)

func initCmd() *cobra.Command {
	var alias string
	var updateChangelogOnBump bool
	var force bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Start a repository to use gommitizen",
		Long: `Initialize the repository to use gommitizen. It will create a file with the version of the project and 
the first commit of the project.`,
		Example: "# To initialize the versioning of a project, run: \n" +
			"gommitizen init -d <directory> -p <prefix>`\n" +
			"# This will create a .version.json file in the given directory with the version 0.0.0.",
		RunE: func(cmd *cobra.Command, args []string) error {
			dirPath := cmd.Root().Flag(rootDirPathFlagName).Value.String()
			return initRun(dirPath, alias, updateChangelogOnBump, force)
		},
	}

	cmd.Flags().StringVarP(&alias, "alias", "a", "", "set a alias for the version file")
	cmd.Flags().BoolVar(&updateChangelogOnBump, initBumpFlagName, false, "update changelog on bump")

	cmd.Flags().BoolVar(&force, "force", false, "overwrite an existing .version.json")
	return cmd
}

func initRun(dirPath, alias string, updateChangelogOnBump, force bool) error {
	commit, err := git.GetFirstCommit()
	if err != nil {
		return fmt.Errorf("first commit: %w", err)
	}

	config := config.NewConfigVersion(dirPath, "0.0.0", commit, alias)
	config.UpdateChangelogOnBump = updateChangelogOnBump

	if force {
		err = config.Save()
	} else {
		err = config.SaveNew()
	}
	if errors.Is(err, os.ErrExist) && !force {
		return fmt.Errorf("%s already exists; use --force to overwrite", config.GetFilePath())
	}
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	slog.Info(fmt.Sprintf("Initializing gommitizen in %s", config.GetFilePath()))
	return nil
}
