// Copyright (c) 2025 Asher Buk
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/AshBuk/dabri/v2/config"
	"github.com/AshBuk/dabri/v2/internal/constants"
	"github.com/AshBuk/dabri/v2/stt/providers"
)

// addModelCommand registers the "model" command tree:
//
//	model        — show current active model
//	model list   — list all available models
//	model set    — switch to a different model (IPC → daemon)
//	model delete — delete a downloaded model (IPC → daemon)
func addModelCommand(root *cobra.Command) {
	modelCmd := &cobra.Command{
		Use:   "model",
		Short: "Manage speech models (list/set/delete)",
		Args:  cobra.NoArgs,
		// Bare "model" with no subcommand → show current model
		Run: func(cmd *cobra.Command, args []string) {
			printActiveModel()
		},
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List available models",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			printModelList()
		},
	}

	setCmd := &cobra.Command{
		Use:   "set <model-id>",
		Short: "Switch to a different model",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runModelMutation(cmd, "set-model", args[0])
		},
		SilenceUsage: true,
	}
	addCLIFlags(setCmd)

	deleteCmd := &cobra.Command{
		Use:   "delete <model-id>",
		Short: "Delete a downloaded model",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runModelMutation(cmd, "delete-model", args[0])
		},
		SilenceUsage: true,
	}
	addCLIFlags(deleteCmd)

	modelCmd.AddCommand(listCmd, setCmd, deleteCmd)
	root.AddCommand(modelCmd)
}

// runModelMutation validates the model ID, sends an IPC request to the daemon,
// and formats the response.
func runModelMutation(cmd *cobra.Command, ipcCommand, modelID string) error {
	if constants.ModelByID(modelID) == nil {
		return fmt.Errorf("unknown model: %s (use 'dabri model list' to see available models)", modelID)
	}
	return runIPCCommand(cmd, ipcCommand, map[string]string{"model": modelID})
}

func activeModelID() string {
	activeID := constants.DefaultModelID
	if path, err := config.ConfigFilePath(); err == nil {
		if cfg, err := config.LoadConfig(path); err == nil && cfg.General.Model != "" {
			activeID = cfg.General.Model
		}
	}
	return activeID
}

func printActiveModel() {
	activeID := activeModelID()
	if m := constants.ModelByID(activeID); m != nil {
		fmt.Printf("Active model: %s (%s)\n", m.ID, m.Name)
	} else {
		fmt.Printf("Active model: %s\n", activeID)
	}
}

func printModelList() {
	activeID := activeModelID()
	fmt.Println("Speech models:")
	fmt.Println()
	for _, m := range constants.Models {
		status := "  "
		if m.ID == activeID {
			status = "● "
		}
		downloaded := ""
		resolver := providers.NewModelPathResolver(nil, m.FileName)
		if isModelDownloaded(resolver) {
			downloaded = " [downloaded]"
		}
		fmt.Printf("  %s%-25s %s%s\n", status, m.ID, m.Name, downloaded)
	}
	fmt.Println("\nUsage: dabri model set <model-id>")
	fmt.Println("       dabri model delete <model-id>")
}

func isModelDownloaded(resolver *providers.ModelPathResolver) bool {
	path := resolver.GetBundledModelPath()
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Size() > 0
}
