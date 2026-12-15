package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type sourceCommand struct {
	Op string `json:"op"`
	B  *int   `json:"b"`
	C  *int   `json:"c"`
}

type sourceProgram struct {
	Program []sourceCommand `json:"program"`
}

type command struct {
	A int
	B int
	C int
}

const (
	loadOpcode    = 0
	registerCount = 1 << 7
	constantLimit = 1 << 15
)

func validFields(cmd command, bLimit int) bool {
	return cmd.B >= 0 && cmd.B < bLimit &&
		cmd.C >= 0 && cmd.C < registerCount
}

func translate(source []sourceCommand) ([]command, error) {
	program := make([]command, 0, len(source))
	for i, item := range source {
		if item.B == nil || item.C == nil {
			return nil, fmt.Errorf("command %d: b and c are required", i+1)
		}
		cmd := command{B: *item.B, C: *item.C}
		bLimit := registerCount
		switch item.Op {
		case "load":
			cmd.A = loadOpcode
			bLimit = constantLimit
		case "read":
			cmd.A = 1
		case "write":
			cmd.A = 4
		case "not":
			cmd.A = 2
		default:
			return nil, fmt.Errorf("command %d: unknown operation %q", i+1, item.Op)
		}
		if !validFields(cmd, bLimit) {
			return nil, fmt.Errorf("command %d: b must be in 0..%d and c in 0..%d", i+1, bLimit-1, registerCount-1)
		}
		program = append(program, cmd)
	}
	return program, nil
}

func mask(n uint) uint32 {
	return (1 << n) - 1
}

func encode(cmd command) []byte {
	value := uint32(cmd.A)
	size := 3
	if cmd.A == loadOpcode {
		value |= (uint32(cmd.B) & mask(15)) << 4
		value |= (uint32(cmd.C) & mask(7)) << 19
		size = 4
	} else {
		value |= (uint32(cmd.B) & mask(7)) << 4
		value |= (uint32(cmd.C) & mask(7)) << 11
	}
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], value)
	return data[:size]
}

func printBytes(data []byte) {
	for i, b := range data {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("0x%02X", b)
	}
	fmt.Println()
}

func assemble(program []command, test bool) []byte {
	var result []byte
	for _, cmd := range program {
		data := encode(cmd)
		result = append(result, data...)
		if test {
			printBytes(data)
		}
	}
	return result
}

func run() error {
	input := flag.String("input", "", "path to the source JSON file")
	output := flag.String("output", "", "path to the binary output file")
	test := flag.Bool("test", false, "print machine code bytes")
	flag.Parse()
	if *input == "" || *output == "" {
		return fmt.Errorf("usage: go run ./src/assembler -input program.json -output program.bin [-test]")
	}

	data, err := os.ReadFile(*input)
	if err != nil {
		return err
	}
	var source sourceProgram
	if err := json.Unmarshal(data, &source); err != nil {
		return err
	}
	program, err := translate(source.Program)
	if err != nil {
		return err
	}
	result := assemble(program, *test)
	if err := os.WriteFile(*output, result, 0644); err != nil {
		return err
	}
	fmt.Printf("Размер двоичного файла: %d байт\n", len(result))
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
