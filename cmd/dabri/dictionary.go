// Copyright (c) 2025 Asher Buk
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

// addDictionaryCommand registers the "dictionary" command tree (IPC → daemon)
func addDictionaryCommand(root *cobra.Command) {
	dictionaryCmd := &cobra.Command{
		Use:   "dictionary",
		Short: "Manage spellings of words the model gets wrong (add/list/remove)",
	}
	addCmd := &cobra.Command{
		Use:     "add <correct word> [misheard as...]",
		Short:   "Add a correct word and how the model mishears it",
		Example: "  dabri dictionary add Wi-Fi \"why fi\"    # writes Wi-Fi when the model hears \"why fi\"",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIPCCommand(cmd, "add-to-dictionary", map[string]string{
				"word":         args[0],
				"misspellings": strings.Join(args[1:], ","),
			})
		},
		SilenceUsage: true,
	}
	addCLIFlags(addCmd)
	removeCmd := &cobra.Command{
		Use:   "remove <word>",
		Short: "Remove a word with all its misspellings",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIPCCommand(cmd, "remove-from-dictionary", map[string]string{"word": args[0]})
		},
		SilenceUsage: true,
	}
	addCLIFlags(removeCmd)

	dictionaryCmd.AddCommand(addCmd, newIPCCommand("list", "List the dictionary", "dictionary"), removeCmd)
	root.AddCommand(dictionaryCmd)
}

// printDictionary prints one word per line with its misspellings
func printDictionary(dictionary map[string]any) {
	if len(dictionary) == 0 {
		fmt.Println("The dictionary is empty.")
	}
	for _, word := range slices.Sorted(maps.Keys(dictionary)) {
		line, sep := word, ": "
		misspellings, _ := dictionary[word].([]any)
		for _, m := range misspellings {
			line += sep + fmt.Sprint(m)
			sep = ", "
		}
		fmt.Println(line)
	}
}
