package transport

import "net/http"

func SetJSONHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
}
func SetNoCache(w http.ResponseWriter)                { w.Header().Set("Cache-Control", "no-store") }
func SetLocation(w http.ResponseWriter, value string) { w.Header().Set("Location", value) }
func SetAllow(w http.ResponseWriter, methods string)  { w.Header().Set("Allow", methods) }
func IsJSON(r *http.Request) bool                     { return r.Header.Get("Content-Type") == "application/json" }
