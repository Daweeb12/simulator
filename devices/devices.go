package devices

import (
	"fmt"
	"os"
)

type Device struct {
	number int
	fd     *os.File
}

func newDevice(num int) *Device {
	return &Device{number: num}
}
func initDevice(number int) (*os.File, error) {
	if number == 0 {
		return os.Stdin, nil
	}
	if number == 1 {
		return os.Stdout, nil
	}
	if number == 2 {
		return os.Stderr, nil
	}
	if number <= 255 {
		f, err := os.OpenFile(fmt.Sprintf("dev/%d.dev", number), os.O_CREATE|os.O_TRUNC|os.O_APPEND, 0644)
		if err != nil {
			return nil, err
		}
		return f, nil
	}
	return nil, fmt.Errorf("no such device")
}

var Devices []*Device

type InputDevice struct {
	dev *Device
}

type OutputDevice struct {
	dev *Device
}

func (dev *Device) Read() ([]byte, error) {
	var bytes []byte
	_, err := dev.fd.Read(bytes)
	if err != nil {
		return nil, err
	}
	return bytes, nil
}

func (dev *Device) Write(bytes []byte) error {
	_, err := dev.fd.Write(bytes)
	if err != nil {
		return err
	}
	return nil
}
