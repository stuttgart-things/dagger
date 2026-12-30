package main

import "strings"

// splitValues splits comma-separated key=value pairs.
func splitValues(values string) []string {
	var result []string
	for _, pair := range strings.Split(values, ",") {
		pair = strings.TrimSpace(pair)
		if pair != "" {
			result = append(result, pair)
		}
	}
	return result
}

// stateValuesArgs turns comma-separated key=value pairs into helmfile arguments.
func stateValuesArgs(stateValues string) []string {
	var args []string
	for _, pair := range splitValues(stateValues) {
		args = append(args, "--state-values-set", pair)
	}
	return args
}
