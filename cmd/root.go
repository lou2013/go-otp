package cmd

import (
	"go-otp/config"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

const version = "0.0.1"

var (
	logger *slog.Logger
)

var rootCMD = &cobra.Command{
	Use:     "project",
	Version: version,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if err := config.Load(); err != nil {
			slog.Error("Failed to Load config file", "Error", err)
			return err
		}
		setupLogger()
		return nil
	},
}

func init() {
	rootCMD.AddCommand(runCMD)
}

func Execute() {
	if err := rootCMD.Execute(); err != nil {
		logger.Error("failed to execute root cmd", "error", err)
		os.Exit(1)
	}
}

func setupLogger() {
	var level slog.Level
	if err := level.UnmarshalText([]byte(config.Env.Logger.Level)); err != nil {
		level = slog.LevelInfo
	}
	logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: config.Env.Logger.PrintCaller,
		Level:     level,
	}))
	slog.SetDefault(logger)
}
