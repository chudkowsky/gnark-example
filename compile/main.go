package main

import (
	"bytes"
	"example/circuit"
	"fmt"
	"os"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
)

func main() {
	var myCircuit circuit.MyFirstCircuit

	compiled, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &myCircuit)
	if err != nil {
		fmt.Println("Error compiling circuit:", err)
	}

	var buf bytes.Buffer

	if _, err := compiled.WriteTo(&buf); err != nil {
		fmt.Println("Error writing compiled circuit to buffer:", err)
	}

	if err := os.WriteFile("circuit.r1cs", buf.Bytes(), 0o644); err != nil {
		fmt.Println("Error writing circuit to file:", err)
	}
}
