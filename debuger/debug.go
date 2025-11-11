package debuger

import (
	"fmt"
	"simulator/machine"
)

var prevState machine.Machine
var currentState machine.Machine

func ShowRegisters(m *machine.Machine) {
	fmt.Println("A: ", m.A, " X: ", m.X)
	fmt.Println("L: ", m.L, " B: ", m.B)
	fmt.Println("S: ", m.S, " T: ", m.T)
	fmt.Println("F: ", m.F, " PC: ", m.PC)
	fmt.Println("SW: ", m.SW)
}
func ShowMemory(m *machine.Machine, addr int32, len int) error {
	byteNum := 0
	fmt.Println()
	for i := range len {

		currentAddr := addr + int32(i)
		b, err := m.GetByte(currentAddr)
		if err != nil {
			return err
		}
		fmt.Printf("%x:%x ", currentAddr, b)

		byteNum = (byteNum + 1) % 16
		if byteNum == 0 {
			fmt.Println()
		}
	}
	return nil
}
