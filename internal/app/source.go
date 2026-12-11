package app

import (
	"net/http"
	"os"
)

// sourceArchive serves the Corresponding Source of the running build, as AGPL
// section 13 requires for a network service. The Docker image creates the
// tarball from the compiler's checkout, so it cannot drift from the binary.
func (s *Server) sourceArchive(w http.ResponseWriter, r *http.Request) {
	if s.cfg.SourceFile == "" {
		http.NotFound(w, r)
		return
	}
	if _, err := os.Stat(s.cfg.SourceFile); err != nil {
		s.log.Error("source archive missing", "path", s.cfg.SourceFile, "err", err)
		http.Error(w, "The source archive is not available on this instance.", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="trypost-go-source.tar.gz"`)
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, s.cfg.SourceFile)
}
