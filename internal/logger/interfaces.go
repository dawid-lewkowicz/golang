package logger

type DataLogger interface {
	Log(state interface{}) // bierze dane i wrzuca do kolejki zapisu
	Flush() error          // zrzuca wszystko co zostało w buforze na dysk (ważne przy wyłączaniu)
}