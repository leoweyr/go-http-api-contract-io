package panicrecoverer


import (
	"net/http"
	"fmt"
)


type PanicRecoverer struct{}


func NewPanicRecoverer() (panicRecoverer *PanicRecoverer) {
	return &PanicRecoverer{}
}


func (recoverer *PanicRecoverer) Handle(next http.Handler) (handler http.Handler) {
	return http.HandlerFunc(func(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
		defer func() {
			var recoveredValue any = recover()

			if recoveredValue != nil {
				fmt.Printf("PANIC RECOVERED: %v\n", recoveredValue)
				httpResponseWriter.Header().Set("Connection", "close")
				http.Error(httpResponseWriter, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(httpResponseWriter, httpRequest)
	})
}
