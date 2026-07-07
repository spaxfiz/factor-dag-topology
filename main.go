package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 4 || os.Args[1] != "eval" {
		fmt.Fprintln(os.Stderr, "usage: factorkit eval <factors.json> <inputs.json>")
		os.Exit(2)
	}

	raw, err := readJSONStringMap(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "read factors:", err)
		os.Exit(1)
	}

	inputs, err := readJSONAnyMap(os.Args[3])
	if err != nil {
		fmt.Fprintln(os.Stderr, "read inputs:", err)
		os.Exit(1)
	}

	eng, err := NewEngine(raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	results, err := eng.Eval(inputs)
	if err != nil {
		var ce *CycleError
		if errors.As(err, &ce) {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	out, err := json.Marshal(results)
	if err != nil {
		fmt.Fprintln(os.Stderr, "encode results:", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}

func readJSONStringMap(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	return m, json.Unmarshal(b, &m)
}

func readJSONAnyMap(path string) (map[string]interface{}, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]interface{}{}
	return m, json.Unmarshal(b, &m)
}
