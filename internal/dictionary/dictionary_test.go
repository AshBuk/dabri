// Copyright (c) 2025 Asher Buk
// SPDX-License-Identifier: MIT

package dictionary

import "testing"

func TestApply(t *testing.T) {
	entries := map[string][]string{
		"Acme, Inc.": {"acme inc"},
		"Asher":      nil,
		"C++":        {"c plus plus", "c++", "си++"},
		"[INFO]":     {"info tag"},
		"CI/CD":      nil,
		"--help":     nil,
		"Dabri":      {"dabry", "дабри"},
		"$HOME":      {"home variable", "home"},
		"Node.js":    nil,
		"Pipe":       nil,
		"PipeWire":   nil,
		"Kubernetes": {"кубернетес", "קוברנטיס", "कुबेरनेट्स", "κουμπερνέτες"},
		"Müller":     {"mueller"},
		"Café Noé":   {"cafe noe"},
		"Wi-Fi":      {"why fi"},
	}
	for in, want := range map[string]string{
		"pipe wire, Pipewire and pipe-wire.": "PipeWire, PipeWire and PipeWire.",
		"the pipe. Wire it":                  "the Pipe. Wire it",
		"pipe wires":                         "Pipe wires",
		"Открой дабри, Дабри!":               "Открой Dabri, Dabri!",
		"наддабри кубернетеса":               "наддабри кубернетеса",
		"Frag Mueller, MÜLLER oder Müllers.": "Frag Müller, Müller oder Müllers.",
		"au cafe noe, café noé":              "au Café Noé, Café Noé",
		"בדוק את קוברנטיס.":                  "בדוק את Kubernetes.",
		"मैं कुबेरनेट्स चलाता हूँ":           "मैं Kubernetes चलाता हूँ",
		"Το Κουμπερνέτες τρέχει":             "Το Kubernetes τρέχει",
		"Dabry's dabri dabri":                "Dabri's Dabri Dabri",
		"as her phone":                       "as her phone",
		"Wifi, wi fi or why fi":              "Wi-Fi, Wi-Fi or Wi-Fi",
		"c plus plus or plan c":              "C++ or plan c",
		"node.js node js":                    "Node.js Node.js",
		"home variable, $HOME or home":       "$HOME, $HOME or $HOME",
		"c++ or c, си++":                     "C++ or c, C++",
		"pipe/wire pipe_wire pipe  wire":     "Pipe/wire Pipe_wire Pipe  wire",
		"wi\u2011fi wi\u2010fi wi\u00a0fi":   "Wi-Fi Wi-Fi Wi-Fi",
		"info tag: ci cd, ci/cd":             "[INFO]: CI/CD, CI/CD",
		"acme inc. or acme inc, acme inc...": "Acme, Inc. or Acme, Inc., Acme, Inc...",
		"use node. Js help":                  "use node. Js help",
		"":                                   "",
	} {
		got := Apply(entries, in)
		if got != want {
			t.Errorf("Apply(%q) = %q, want %q", in, got, want)
		}
		if again := Apply(entries, got); again != got {
			t.Errorf("Apply(%q) = %q, want it unchanged", got, again)
		}
	}
	if got := Apply(nil, "as is"); got != "as is" {
		t.Errorf("Apply(nil) = %q, want the text unchanged", got)
	}
}
