package utils

import (
	"github.com/sirupsen/logrus"
)

type ContextHook struct {
	Entrykey string
}

func (hook *ContextHook) Fire(entry *logrus.Entry) error {
	if entry.Context != nil {
		entry.Data[hook.Entrykey] = entry.Context.Value(hook.Entrykey)
	}
	return nil
}

func (hook *ContextHook) Levels() []logrus.Level {
	return logrus.AllLevels

}

//func LoggerWithContext(ctx context.Context) *logrus.Entry {
//	traceID, _ := ctx.Value("traceid").(string)
//	return logrus.WithField("traceid", traceID)
//}
