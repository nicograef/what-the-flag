package httpapi

import (
	"errors"
	"net/http"

	"github.com/nicograef/what-the-flag/internal/httpx"
	"github.com/nicograef/what-the-flag/internal/preview"
	"github.com/nicograef/what-the-flag/internal/quiz"
)

// errUnparsableRun answers an id that is no UUID like an unknown one.
var errUnparsableRun = errors.New("run id is not a UUID")

// errUnparsableShare answers a share id that is no UUID like an unknown one.
var errUnparsableShare = errors.New("share id is not a UUID")

// errInvalidHost refuses a preview for a Host header whose name is empty or longer than a DNS name.
var errInvalidHost = errors.New("host name is empty or longer than 253 bytes")

var errorTable = []httpx.ErrorCode{
	{Err: quiz.ErrInvalidName, Status: http.StatusBadRequest, Code: "invalid_name", Field: "name"},
	{Err: quiz.ErrRunNotFound, Status: http.StatusNotFound, Code: "run_not_found"},
	{Err: errUnparsableRun, Status: http.StatusNotFound, Code: "run_not_found"},
	{Err: quiz.ErrNotCurrentQuestion, Status: http.StatusConflict, Code: "not_current_question"},
	{Err: quiz.ErrInvalidOption, Status: http.StatusBadRequest, Code: "invalid_option", Field: "option"},
	{Err: quiz.ErrShareNotFound, Status: http.StatusNotFound, Code: "share_not_found"},
	{Err: errUnparsableShare, Status: http.StatusNotFound, Code: "share_not_found"},
	{Err: errInvalidHost, Status: http.StatusBadRequest, Code: "invalid_host"},
	{Err: preview.ErrBusy, Status: http.StatusServiceUnavailable, Code: "preview_busy"},
}
