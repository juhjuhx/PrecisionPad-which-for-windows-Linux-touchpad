package main

import "errors"

type demoBackend struct{}

func (*demoBackend) devices() ([]Device, error) {
	return []Device{{"demo", "Preview touchpad (simulated)", "demo", true}}, nil
}
func (*demoBackend) plan(Device, Profile) ([]Change, []string, error) {
	return nil, nil, errors.New("demo")
}
func (*demoBackend) read(Device, string) (Value, error) { return Value{}, errors.New("demo") }
func (*demoBackend) write(Device, string, Value) error  { return errors.New("demo") }
func (*demoBackend) settings() error                    { return nil }
func (*demoBackend) startDrag(Profile) error            { return errors.New("demo") }
func (*demoBackend) stopDrag() error                    { return nil }
func (*demoBackend) dragStatus() string                 { return "Demo • no input capture" }
