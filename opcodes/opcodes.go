package opcodes

import (
	"fmt"
	"simulator/machine"
)

var MAX_VAL int32 = 0xffffff

func InitOpcodesF1() map[byte]func(*machine.Machine) {
	return map[byte]func(*machine.Machine){
		0xc4: FIX,
		0xc0: FLOAT,
		0xf4: HIO,
		0xf8: TIO,
	}
}
func InitOpcodesF2() map[byte]func(*machine.Machine, int32, int32) {
	return map[byte]func(*machine.Machine, int32, int32){
		0xa0: COMPR,
		0x90: ADDR,
		0xb4: CLEAR,
		0x9c: DIVR,
		0x98: MULR,
		0xac: RMO,
		0xa4: SHIFTL,
		0xa8: SHIFTR,
		0x94: SUBR,
		0xb0: SVC,
		0xb8: TIXR,
	}

}
func InitOpcodesF3F4() map[byte]func(*machine.Machine, int32, int32) {
	return map[byte]func(*machine.Machine, int32, int32){
		0x18: ADD,
		0x58: ADDF,
		0x40: AND,
		0x28: COMP,
		0x88: COMPF,
		0x24: DIV,
		0x64: DIVF,
		0xc8: NORM,
		0xf0: SIO,
		0x3c: J,
		0x30: JEQ,
		0x34: JGT,
		0x38: JLT,
		0x48: JSUB,
		0x0:  LDA,
		0x68: LDB,
		0x50: LDCH,
		0x70: LDF,
		0x8:  LDL,
		0x6c: LDS,
		0x74: LDT,
		0x4:  LDX,
		0xd0: LPS,
		0x20: MUL,
		0x60: MULF,
		0x44: OR,
		0xd8: RD,
		0x4c: RSUB,
		0x1c: SUB,
		0x5c: SUBF,
		0xe0: TD,
		0x2c: TIX,
		0xdc: WD,
	}
}

func InitStoreInstructions() map[byte]func(*machine.Machine, int32, int32, byte) {
	return map[byte]func(*machine.Machine, int32, int32, byte){
		0xc:  ST,
		0x78: ST,
		0x54: ST,
		0x80: ST,
		0xd4: ST,
		0x14: ST,
		0x7c: ST,
		0xe8: ST,
		0x84: ST,
		0x10: ST,
	}
}

// 0x010001
// 0000 0001 0000 0000 0000 0001
// ____ __ni xbpe ____ ____ ____
func fetchOperand(m *machine.Machine, ni int32, targetAddr int32) (int32, error) {
	var operand int32
	switch ni {
	case 1:
		operand = targetAddr
	case 2:
		addr, err := m.GetWord(targetAddr)
		if err != nil {
			return 0, err
		}
		operand, err = m.GetWord(addr)
		if err != nil {
			return 0, err
		}
	case 3, 0:
		w, err := m.GetWord(targetAddr)
		if err != nil {
			return 0, err
		}
		operand = w
	default:
		return 0, fmt.Errorf("no such combination of n and i ")

	}
	return operand, nil
}
func fetchStoreAddr(m *machine.Machine, ni int32, targetAddr int32) (int32, error) {
	var addr int32
	var err error
	switch ni {
	case 2:
		addr, err = m.GetWord(targetAddr)
		if err != nil {
			return 0, err
		}
	case 3:
		addr = targetAddr
	default:
		return 0, fmt.Errorf("SIC")
	}
	return addr, nil

}

func FetchF3F4(byte byte, m *machine.Machine) (byte, int32, int32, error) {
	ni := int32(0x3 & byte)
	pc := m.PC
	opcode := 0xfc & byte
	byte, err := m.GetByte(m.PC)
	if err != nil {
		return 0, 0, 0, err
	}
	xbpe := byte >> 4
	b := (xbpe & 0x4) >> 2
	p := (xbpe & 0x2) >> 1
	m.PC++
	if xbpe&0x1 == 1 {
		//f4
		highAddr := 0xf & byte
		midAddr, err := m.GetByte(m.PC)
		if err != nil {
			return 0, 0, 0, err
		}
		m.PC++
		lowAddr, err := m.GetByte(m.PC)
		if err != nil {
			return 0, 0, 0, err
		}
		m.PC++
		addr := int32(highAddr)<<8 | int32(midAddr)<<4 | int32(lowAddr)
		var targetAddr int32 = 0
		if b == 0 && p == 0 {
			targetAddr = addr
		} else if b == 1 && p == 0 {
			targetAddr = m.B + addr
		} else if b == 0 && p == 1 {
			targetAddr = pc + addr
		} else {
			return 0, 0, 0, fmt.Errorf("no such instruction with p == 1 and b == 1")
		}
		if x := xbpe >> 3; x == 1 {
			targetAddr += m.X
		}
		return opcode, ni, addr, nil
	} else {
		//f3
		lowerDisp, err := m.GetByte(m.PC)
		if err != nil {
			return 0, 0, 0, err
		}
		m.PC++
		disp := int32(byte&0xf)<<8 + int32(lowerDisp)
		if disp < 0 || disp > 4095 {
			return 0, 0, 0, fmt.Errorf("error: !(0<=disp<=4095)")
		}
		var targetAddr int32 = 0
		if x := xbpe >> 3; x == 1 {
			targetAddr += m.X
		}

		if b == 0 && p == 1 {
			targetAddr = pc + disp
		} else if b == 1 && p == 0 {
			targetAddr = m.B + disp
		} else if b == 0 && p == 0 {
			targetAddr = disp
		} else {
			return 0, 0, 0, fmt.Errorf("no such instruction with p == 1 and b == 1")
		}
		return opcode, ni, targetAddr, nil
	}
}

func findR1R2(m *machine.Machine) (int32, int32, error) {
	b, err := m.GetByte(m.PC)
	if err != nil {
		return 0, 0, err
	}
	r1 := (0xf0 & b) >> 1
	r2 := 0xf & b
	m.PC++

	return int32(r1), int32(r2), nil
}
func getRegisterValues(r1 int32, r2 int32, m *machine.Machine) (int32, int32, error) {
	r1Val, err := m.GetRegister(r1)
	if err != nil {
		return 0, 0, err
	}
	r2Val, err := m.GetRegister(r2)
	if err != nil {
		return 0, 0, err
	}
	return r1Val, r2Val, nil

}
func ADDR(m *machine.Machine, r1 int32, r2 int32) {
	//f2
	valR1, valR2, err := getRegisterValues(r1, r2, m)
	if err != nil {
		fmt.Println(err)
		return
	}
	val := (valR1 + valR2) & MAX_VAL
	if err := m.SetRegister(val, r2); err != nil {
		fmt.Println(err)
		return
	}
}
func ADDF(m *machine.Machine, ni int32, ta int32) {}
func ADD(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.A += operand
}
func AND(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.A = m.A & operand
}
func CLEAR(m *machine.Machine, r int32, n int32) {
	if err := m.SetRegister(0, r); err != nil {
		fmt.Println(err)
		return
	}
}
func COMP(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	if m.A == operand {
		m.SW = 0x40
	} else if m.A < operand {
		m.SW = 0
	} else {
		m.SW = 0x80
	}
}
func COMPF(m *machine.Machine, ni int32, ta int32) {}
func COMPR(m *machine.Machine, r1 int32, r2 int32) {
	//f2
	valR1, valR2, err := getRegisterValues(r1, r2, m)
	if err != nil {
		fmt.Println(err)
		return
	}
	val := valR1 - valR2
	if val < 0 {
		m.SW = 0
	} else if val == 0 {
		m.SW = 0x40
	} else {
		m.SW = 0x80
	}

}
func DIV(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.A /= operand
}
func DIVF(m *machine.Machine, ni int32, ta int32) {
}
func DIVR(m *machine.Machine, r1 int32, r2 int32) {
	//f2
	valR1, valR2, err := getRegisterValues(r1, r2, m)
	if err != nil {
		fmt.Println(err)
		return
	}

	val := valR2 / valR1
	if err = m.SetRegister(val, r2); err != nil {
		fmt.Println(err)
		return
	}

}
func FIX(m *machine.Machine) {}
func FLOAT(m *machine.Machine) {
	//f1
}
func HIO(m *machine.Machine)                      {}
func J(m *machine.Machine, ni int32, ta int32)    {}
func JEQ(m *machine.Machine, ni int32, ta int32)  {}
func JGT(m *machine.Machine, ni int32, ta int32)  {}
func JLT(m *machine.Machine, ni int32, ta int32)  {}
func JSUB(m *machine.Machine, ni int32, ta int32) {}
func LDA(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.A = operand
}
func LDB(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.B = operand
}
func LDCH(m *machine.Machine, ni int32, ta int32) {}
func LDF(m *machine.Machine, ni int32, ta int32) {

}
func LDL(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.L = operand

}
func LDS(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.S = operand
}
func LDT(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.T = operand
}
func LDX(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.X = operand
}
func LPS(m *machine.Machine, ni int32, ta int32) {}
func MUL(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.A *= operand
}
func MULF(m *machine.Machine, ni int32, ta int32) {}
func MULR(m *machine.Machine, r1 int32, r2 int32) {
	//f2
	valR1, valR2, err := getRegisterValues(r1, r2, m)
	if err != nil {
		fmt.Println(err)
		return
	}
	val := (valR1 * valR2) & MAX_VAL
	if err = m.SetRegister(val, r2); err != nil {
		fmt.Println(err)
		return
	}

}
func NORM(m *machine.Machine, ni int32, ta int32) {}
func OR(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.A = operand | m.A
}
func RD(m *machine.Machine, ni int32, ta int32)   {}
func RSUB(m *machine.Machine, ni int32, ta int32) {}
func SHIFTL(m *machine.Machine, r int32, n int32) {
	valR, err := m.GetRegister(r)
	if err != nil {
		fmt.Println(err)
		return
	}
	val := valR << n
	if err = m.SetRegister(val, r); err != nil {
		fmt.Println(err)
		return
	}
}
func SHIFTR(m *machine.Machine, r int32, n int32) {
	valR, err := m.GetRegister(r)
	if err != nil {
		fmt.Println(err)
		return
	}
	val := valR >> n
	if err = m.SetRegister(val, r); err != nil {
		fmt.Println(err)
		return
	}
}
func SIO(m *machine.Machine, ni int32, ta int32) {}
func SSK(m *machine.Machine, ni int32, ta int32) {}
func STA(m *machine.Machine, ni int32, ta int32) {
	addr, err := fetchStoreAddr(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	if err = m.SetWord(m.A, addr); err != nil {
		fmt.Println(err)
		return
	}
}
func STB(m *machine.Machine, ni int32, ta int32) {
	addr, err := fetchStoreAddr(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	if err = m.SetWord(m.A, addr); err != nil {
		fmt.Println(err)
		return
	}
}
func ST(m *machine.Machine, ni int32, ta int32, opcode byte) {
	var val int32
	switch opcode {
	case 0x0c:
		val = m.A
	case 0x78:
		val = m.B
	case 0x54:
		val = 0xff & m.A
	case 0x80:
		break
	case 0xd4:
		fmt.Println("not implemented yet")
		//need to implemnt store float
		return
	case 0x14:
		val = m.L
	case 0x7c:
		val = m.S
	case 0xe8:
		val = m.SW
	case 0x84:
		val = m.T
	case 0x10:
		val = m.X
	default:
		fmt.Println("invalid instruction")
	}
	addr, err := fetchStoreAddr(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := m.SetWord(val, addr); err != nil {
		fmt.Println(err)
		return
	}
}
func SUB(m *machine.Machine, ni int32, ta int32)  {}
func SUBF(m *machine.Machine, ni int32, ta int32) {}
func SUBR(m *machine.Machine, r1 int32, r2 int32) {
	valR1, valR2, err := getRegisterValues(r1, r2, m)
	if err != nil {
		fmt.Println(err)
		return
	}
	val := (valR2 - valR1) & MAX_VAL
	if err = m.SetRegister(val, r2); err != nil {
		fmt.Println(err)
		return
	}
}
func SVC(m *machine.Machine, r1 int32, r2 int32) {}
func TD(m *machine.Machine, ni int32, ta int32)  {}
func TIO(m *machine.Machine)                     {}
func TIX(m *machine.Machine, ni int32, ta int32) {
	operand, err := fetchOperand(m, ni, ta)
	if err != nil {
		fmt.Println(err)
		return
	}
	m.X++
	val := m.X - operand
	if val == 0 {
		m.SW = 0x40
	} else if val < 0 {
		m.SW = 0
	} else {
		m.SW = 0x80
	}

}
func TIXR(m *machine.Machine, r1 int32, r2 int32) {
	m.X++
	valR, _, err := getRegisterValues(r1, r2, m)
	if err != nil {
		fmt.Println(err)
		return
	}
	val := m.X - valR
	if val == 0 {
		m.SW = 0x40
	} else if val < 0 {
		m.SW = 0
	} else {
		m.SW = 0x40
	}
}
func WD(m *machine.Machine, ni int32, ta int32) {}
func RMO(m *machine.Machine, r1 int32, r2 int32) {
	valR1, _, err := getRegisterValues(r1, r2, m)
	if err != nil {
		fmt.Println(err)
		return
	}
	if err = m.SetRegister(valR1, r2); err != nil {
		fmt.Println(err)
		return
	}
}
