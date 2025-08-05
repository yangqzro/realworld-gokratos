package errs

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-kratos/kratos/v2/errors"
)

type HttpError struct {
	Code   int                 `json:"code"`
	Errors map[string][]string `json:"errors"`
	cause  error               `json:"-"`
}

func (e *HttpError) Error() string {
	var err string
	for k, v := range e.Errors {
		err += fmt.Sprintf("%s: %s\n", k, strings.Join(v, ","))
	}
	return fmt.Sprintf("code: %d, cause: %s, errors: \n%s", e.Code, e.cause, err)
}

func (e *HttpError) WithCause(cause error) *HttpError {
	err := Clone(e)
	err.cause = cause
	return err
}

func (e *HttpError) WithDetails(field string, messages ...string) *HttpError {
	err := Clone(e)
	if len(messages) == 0 {
		return err
	}
	err.Errors[field] = append(err.Errors[field], messages...)
	return err
}

func (e *HttpError) Unwrap() error {
	return e.cause
}

func New(code int, message string) *HttpError {
	return &HttpError{
		Code:   (code),
		Errors: map[string][]string{"reason": {message}},
	}
}

func Clone(e *HttpError) *HttpError {
	errs := make(map[string][]string, len(e.Errors))
	for k, v := range e.Errors {
		errs[k] = append([]string{}, v...)
	}
	return &HttpError{
		Code:   e.Code,
		Errors: errs,
		cause:  e.cause,
	}
}

func FromError(err error) *HttpError {
	if err == nil {
		return nil
	}
	if e := new(HttpError); errors.As(err, &e) {
		return e
	}
	if e := new(errors.Error); errors.As(err, &e) {
		errs := make(map[string][]string, len(e.Metadata)+1)
		errs["reason"] = []string{e.GetMessage()}
		for k, v := range e.GetMetadata() {
			errs[k] = []string{v}
		}
		return &HttpError{Code: int(e.GetCode()), Errors: errs}
	}
	return New(http.StatusInternalServerError, err.Error()).WithCause(err)
}
