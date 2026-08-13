package logger

import (
	"github.com/sirupsen/logrus"
)

var instance *logrus.Logger = defaultLogger()

// конфигурация нового логгера
func New(serviceName string, jsonFormat bool, debug bool) *logrus.Logger {
	return newLogger(serviceName, jsonFormat, debug)
}

// вывод сообщения
func Log(pkg, fn string) *logrus.Entry {
	return instance.WithField("@caller", pkg).WithField("@func", fn)
}

func Raw() *logrus.Logger {
	return instance
}

func defaultLogger() *logrus.Logger {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{
		//задаем формат вывода для elk
		TimestampFormat: "01/02/2006 15:04:05",
	})
	return logger
}

func newLogger(serviceName string, jsonFormat bool, debug bool) *logrus.Logger {
	//переименовываем ключевы поля для elk
	fieldMap := logrus.FieldMap{
		logrus.FieldKeyTime:  "@timestamp",
		logrus.FieldKeyLevel: "@level",
		logrus.FieldKeyMsg:   "@message",
		logrus.FieldKeyFunc:  "@caller",
	}

	//создаем логгер
	logger := instance
	if jsonFormat {
		logger.SetFormatter(&logrus.JSONFormatter{
			//задаем формат вывода для elk
			TimestampFormat: "01/02/2006 15:04:05",
			//передаем мапу с неймингом полей
			FieldMap: fieldMap,
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{})
	}

	//уровень логов
	if debug {
		logger.Level = logrus.DebugLevel
	}

	//записываем название сервиса
	logger.AddHook(&MetaHook{Name: serviceName})

	return logger
}
