package debuger

import (
	"log"
	"runtime"
	"socialbiz3/internal/config"
)

func PrintError(err error, str string) {
	if config.LoadConfig().DebugMode == true {
		_, file, line, ok := runtime.Caller(1)
		if !ok {
			log.Print(
				"===========================\n",
				">> ", str, " : ", err,
				"\n===========================")
		}
		log.Print(
			"===========================\n",
			">> ", str, " : ", err,
			"\n>> AT: ", file, ":", line,
			"\n===========================")
	}
}
