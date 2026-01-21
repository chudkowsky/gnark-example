package main

import (
	"bytes"
	"example/circuit"
	"os"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/frontend"
)

func main() {
	assaigment := circuit.MyFirstCircuit{
		X: 5,
		Y: 5,
	}
	cs := groth16.NewCS(ecc.BN254)
	var buf bytes.Buffer
	bytes, _ := os.ReadFile("/home/mateusz/dev/gnark-example/compile/circuit.r1cs")
	buf.Write(bytes)
	cs.ReadFrom(&buf)

	witness, err := frontend.NewWitness(&assaigment, ecc.BN254.ScalarField())

	if err != nil {
		panic(err)
	}

	public_witness, err := witness.Public()
	pk, vk, err := groth16.Setup(cs)
	proof, err := groth16.Prove(cs, pk, witness)
	if err != nil {
		panic(err)
	}
	err = groth16.Verify(proof, vk, public_witness)
	if err != nil {
		panic("proof is not valid")
	}
	println("proof is valid")
}
