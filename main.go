// Contoso Edge Gateway: an HTTP/2 gateway in front of the Contoso Payments
// API at customers' sites. PSM demonstration code.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/spf13/cobra"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func main() {
	var listen string

	root := &cobra.Command{
		Use:   "edge-gateway",
		Short: "Contoso Edge Gateway",
		RunE: func(cmd *cobra.Command, args []string) error {
			router := mux.NewRouter()
			router.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("X-Request-Id", uuid.NewString())
					next.ServeHTTP(w, r)
				})
			})
			router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, `{"status":"ok"}`)
			})
			router.PathPrefix("/payments").Handler(paymentsProxy())

			log.Printf("Contoso Edge Gateway listening on %s", listen)
			return http.ListenAndServe(listen, h2c.NewHandler(router, &http2.Server{}))
		},
	}

	root.Flags().StringVar(&listen, "listen", ":8443", "address to listen on")

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
