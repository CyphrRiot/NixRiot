package config

type exitError struct {
	msg  string
	code int
}

func (e *exitError) Error() string { return e.msg }
func (e *exitError) ExitCode() int { return e.code }

func usageError() error {
	return &exitError{msg: "usage: nixriot config binds | idle [--reload] | input | lid | look | monitors", code: 1}
}

func Run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "binds":
		return runBinds()
	case "idle":
		return runIdle(args[1:])
	case "input":
		return runInput()
	case "lid":
		return runLid()
	case "look":
		return runLook()
	case "monitors":
		return runMonitors()
	default:
		return usageError()
	}
}
