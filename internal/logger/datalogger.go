package logger

import (
	"context"
	"encoding/csv"
	"os"
	"sync"
)

type CsvLogger struct {
	logChan chan []string
	file    *os.File
	writer  *csv.Writer
}

func NewCsvLogger(filepath string) *CsvLogger {
	f, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic("Błąd pliku logów")
	}
	return &CsvLogger{
		logChan: make(chan []string, 50),
		file:    f,
		writer:  csv.NewWriter(f), 
	}
}

func (l *CsvLogger) Log(data interface{}) {
	if record, ok := data.([]string); ok {
		select {
		case l.logChan <- record:
		default:
		}
	}
}

func (l *CsvLogger) Start(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			close(l.logChan)
			for record := range l.logChan {
				l.writer.Write(record)
			}
			l.Flush()
			return
			
		case record := <-l.logChan:
			l.writer.Write(record)
		}
	}
}

func (l *CsvLogger) Flush() error {
	l.writer.Flush()
	return l.file.Close()
}