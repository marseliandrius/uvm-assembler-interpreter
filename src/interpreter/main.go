package main

import (
	"encoding/xml"
	"flag"
	"fmt"
	"os"
)

const (
	loadOpcode    = 0
	readOpcode    = 1
	notOpcode     = 2
	writeOpcode   = 4
	registerCount = 1 << 7
	memorySize    = 1 << 15
	shortSize     = 3
	longSize      = 4
)

type command struct {
	A uint32
	B uint32
	C uint32
}

type cell struct {
	Address int   `xml:"address,attr"`
	Value   int32 `xml:",chardata"`
}

type memoryDump struct {
	XMLName xml.Name `xml:"memory"`
	Cells   []cell   `xml:"cell"`
}

func mask(n uint) uint32 {
	return (1 << n) - 1
}

func decode(memory []int32, pc int) (command, int) {
	value := uint32(memory[pc]) | uint32(memory[pc+1])<<8 | uint32(memory[pc+2])<<16
	cmd := command{A: value & mask(4)}
	if cmd.A == loadOpcode {
		value |= uint32(memory[pc+3]) << 24
		cmd.B = (value >> 4) & mask(15)
		cmd.C = (value >> 19) & mask(7)
		return cmd, longSize
	}
	cmd.B = (value >> 4) & mask(7)
	cmd.C = (value >> 11) & mask(7)
	return cmd, shortSize
}

func execute(memory []int32, length int) error {
	var registers [registerCount]int32
	for pc := 0; pc < length; {
		cmd, size := decode(memory, pc)
		switch cmd.A {
		case loadOpcode:
			registers[cmd.C] = int32(cmd.B)
		case readOpcode:
			registers[cmd.B] = memory[registers[cmd.C]]
		case writeOpcode:
			memory[registers[cmd.B]] = registers[cmd.C]
		case notOpcode:
			registers[cmd.B] = ^registers[cmd.C]
		default:
			return fmt.Errorf("unsupported opcode: %d", cmd.A)
		}
		pc += size
	}
	return nil
}

func dumpMemory(memory []int32, start, end int, output string) error {
	var dump memoryDump
	for i := start; i <= end; i++ {
		dump.Cells = append(dump.Cells, cell{Address: i, Value: memory[i]})
	}
	data, err := xml.MarshalIndent(dump, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(output, data, 0644)
}

func run() error {
	input := flag.String("input", "", "path to the binary program")
	output := flag.String("output", "", "path to the XML memory dump")
	start := flag.Int("start", 0, "first memory address")
	end := flag.Int("end", 0, "last memory address")
	flag.Parse()
	if *input == "" || *output == "" {
		return fmt.Errorf("specify -input and -output")
	}
	if *start < 0 || *end < *start || *end >= memorySize {
		return fmt.Errorf("invalid memory range")
	}
	data, err := os.ReadFile(*input)
	if err != nil {
		return err
	}
	memory := make([]int32, memorySize)
	for i, b := range data {
		memory[i] = int32(b)
	}
	if err := execute(memory, len(data)); err != nil {
		return err
	}
	return dumpMemory(memory, *start, *end, *output)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
