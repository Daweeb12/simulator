package machine

import (
	"fmt"
	//"time"
	"unsafe"
)

var MAX_ADDRESS int32 = 2<<15 - 1
var Memory []byte = make([]byte, MAX_ADDRESS)

type Machine struct {
	A  int32
	X  int32
	L  int32
	B  int32
	S  int32
	T  int32
	F  float64
	PC int32
	SW int32
}

func NewMachine() *Machine {
	return &Machine{A: 0, X: 0, L: 0, B: 0, S: 0, T: 0, F: 0, PC: 0, SW: 0}
}

type Timer struct {
	Speed int // speed in khz
}

func newTimer(kHz int) *Timer {
	return &Timer{Speed: kHz}
}
func (machine *Machine) GetRegister(reg int32) (int32, error) {
	switch reg {
	case 0:
		return machine.A, nil
	case 1:
		return machine.X, nil
	case 2:
		return machine.L, nil
	case 3:
		return machine.B, nil
	case 4:
		return machine.S, nil
	case 5:
		return machine.T, nil
	case 8:
		return machine.PC, nil
	case 9:
		return machine.SW, nil
	default:
		return -1, fmt.Errorf("no register found")
	}

}

func (machine *Machine) SetRegister(val int32, reg int32) error {
	switch reg {
	case 0:
		machine.A = val
		return nil
	case 1:
		machine.X = val
		return nil
	case 2:
		machine.L = val
		return nil
	case 3:
		machine.B = val
		return nil
	case 4:
		machine.S = val
		return nil
	case 5:
		machine.T = val
		return nil
	case 8:
		machine.PC = val
		return nil
	case 9:
		machine.SW = val
		return nil
	default:
		return fmt.Errorf("no register found")
	}
}

func outOfRange(addr int32) bool {
	return addr > MAX_ADDRESS || addr < 0
}
func (m *Machine) GetByte(addr int32) (byte, error) {
	if outOfRange(addr) {
		return 0x0, fmt.Errorf("addr out of range")
	}
	return Memory[addr], nil
}

func (m *Machine) SetByte(val byte, addr int32) error {
	if outOfRange(addr) {
		return fmt.Errorf("addr out of range")
	}
	Memory[addr] = val
	return nil
}
func (m *Machine) float64Bits(val float64) uint64 {
	return *(*uint64)(unsafe.Pointer(&val))
}
func (m *Machine) bitsFloat64(val uint64) float64 {
	return *(*float64)(unsafe.Pointer(&val))
}
func (m *Machine) GetFloat(addr int32) (float64, error) {
	var val uint64 = 0
	for i := range 6 {
		val <<= 1
		b, err := m.GetByte(addr + int32(i))
		if err != nil {
			return 0.0, err
		}
		val = val | uint64(b)
	}
	valFloat := m.bitsFloat64(val)
	return valFloat, nil

}

func (m *Machine) setFloat(val float64, addr int32) error {
	var b uint64 = 0xff << 5
	valBits := m.float64Bits(val)
	for i := 5; i >= 0; i-- {
		newByte := b & valBits
		if err := m.SetByte(byte(newByte>>i), addr); err != nil {
			return err
		}
		b >>= 2
	}
	return nil
}

func (m *Machine) Fetch() (byte, error) {
	opcode, err := m.GetByte(m.PC)
	if err != nil {
		return 0x0, err
	}
	m.PC++
	return opcode, nil
}

func (m *Machine) Excecute()    {}
func (m *Machine) ExecF1()      {}
func (m *Machine) ExecF2()      {}
func (m *Machine) ExecSICF3F4() {}
func (m *Machine) Start()       {}
func (m *Machine) Stop()        {}
func (m *Machine) SetWord(val int32, addr int32) error {
	if val >= 1<<23 || val < -(1<<23) {
		return fmt.Errorf("invalid value for word")
	}
	for i := addr + 2; i >= addr; i-- {
		b := val & 0xff
		if err := m.SetByte(byte(b), i); err != nil {
			return err
		}
		val >>= 8
	}
	return nil
}
func (m *Machine) GetWord(addr int32) (int32, error) {
	if err := outOfRange(addr); err == true {
		return 0, fmt.Errorf("address is out of range")
	}
	if err := outOfRange(addr + 2); err == true {
		return 0, fmt.Errorf("address is out of range")
	}
	var word int32 = 0
	for i := addr; i < addr+3; i++ {
		word <<= 8
		b, err := m.GetByte(int32(i))
		if err != nil {
			return 0, err
		}
		word += int32(b)
	}
	return word, nil
}
