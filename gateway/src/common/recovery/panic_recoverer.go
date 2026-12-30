package recovery

import (
	"fmt"

	"go.uber.org/zap"
)

// PanicRecoverer keeps a panic from stopping the whole process; it only covers the goroutine that calls Run.
type PanicRecoverer struct {
	logger *zap.Logger
}

func NewPanicRecoverer(logger *zap.Logger) *PanicRecoverer {
	return &PanicRecoverer{logger: logger}
}

// Run returns the error of run; a panic is logged with its stack and returned as an error.
func (r *PanicRecoverer) Run(name string, run func() error, fields ...zap.Field) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			r.logger.Error(name+" panicked",
				append(fields, zap.Any("panic", recovered), zap.Stack("stack"))...,
			)
			err = fmt.Errorf("panicked: %v", recovered)
		}
	}()
	return run()
}
