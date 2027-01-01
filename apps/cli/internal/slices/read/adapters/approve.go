package adapters

import (
	"errors"
	"io"
	"net/http"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

// changedMessage is the refusal of an approval whose document is not the version the person read.
const changedMessage = "The document changed after you opened it. Open again: ask gabo to open the document again."

// handleApprove serves the approval address of a page (intent 0049 S18). A GET shows the confirmation
// and never approves; only a POST from the same origin, with the exact version shown and the
// confirmation, writes the approval.
func (s *Server) handleApprove(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		if s.page.Approval == nil {
			writeNotice(w, http.StatusConflict, "Nothing to approve", "This document does not wait for approval.")
			return
		}
		_, _ = io.WriteString(w, s.page.RenderConfirm())
	case http.MethodPost:
		s.approvePost(w, r)
	default:
		w.Header().Set("Allow", "GET, HEAD, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) approvePost(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != s.origin {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		writeNotice(w, http.StatusBadRequest, "Not approved", "The request could not be read.")
		return
	}
	if s.page.Approval == nil {
		writeNotice(w, http.StatusConflict, "Nothing to approve", "This document does not wait for approval.")
		return
	}
	if r.PostForm.Get("confirm") != "yes" {
		writeNotice(w, http.StatusBadRequest, "Not approved yet", "Confirm the approval on the confirmation page.")
		return
	}
	if r.PostForm.Get("version") != string(s.page.Version) {
		writeNotice(w, http.StatusConflict, "Not approved", changedMessage)
		return
	}
	approved, err := s.page.Approval.Approve(s.page.Version)
	switch {
	case errors.Is(err, read.ErrChanged):
		writeNotice(w, http.StatusConflict, "Not approved", changedMessage)
	case errors.Is(err, read.ErrNotWaiting):
		writeNotice(w, http.StatusConflict, "Nothing to approve", "This document does not wait for approval.")
	case errors.Is(err, read.ErrNotOpen):
		writeNotice(w, http.StatusConflict, "Not approved", "The document is not open at this version. Open it again: ask gabo to open the document again.")
	case err != nil:
		writeNotice(w, http.StatusConflict, "Not approved", "Nothing was written.")
	default:
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, s.page.RenderDone(approved))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		s.requestClose()
	}
}

func writeNotice(w http.ResponseWriter, code int, title, message string) {
	w.WriteHeader(code)
	_, _ = io.WriteString(w, read.RenderNotice(title, message))
}
