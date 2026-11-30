package oops

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// As finds the first *Problem in err's chain.
// func As(err error) (*Problem, bool) {
// 	var p *Problem
// 	if errors.As(err, &p) && p != nil {
// 		return p, true
// 	}
// 	return nil, false
// }

// From converts err into a *Problem: nil stays nil, an error wrapping a
// *Problem yields that problem, and anything else becomes an opaque 500 that
// keeps err as its internal cause.
// func From(err error) *Problem {
// 	if err == nil {
// 		return nil
// 	}

// 	if p, ok := As(err); ok {
// 		return p
// 	}

// 	return from(err)
// }

// Wrap wraps an error adding an information message
func Wrap(err error, message string) error {
	e := Errorf("%s: %w", message, err)
	return e
}

// Wrapf wraps an error adding a formatted message
func Wrapf(err error, format string, args ...any) error {
	return errors.Join(Error(err), Errorf(format, args...))
}

func Errorf(format string, a ...any) (err error) {
	return Error(fmt.Errorf(format, a...))
}

func Error(err error) error {
	if err == nil {
		return nil
	}

	var p *Problem
	if errors.As(err, &p) && err != p {
		return err
	}

	return from(err)
}

// Handler is a handler for [Problem] errors. It writes the error to the response
// body and sets the status code to the error's status code. It also sets the
// Content-Type header to application/problem+json.
func Handler(w http.ResponseWriter, r *http.Request, err error) {
	var p *Problem
	if !errors.As(err, &p) {
		Handler(w, r, Error(err))
		return
	}

	p.Title = http.StatusText(p.GetStatus())
	p.Status = p.GetStatus()
	p.Detail = err.Error()

	if reqIDVal := r.Context().Value("RID"); reqIDVal != nil {
		if reqID, ok := reqIDVal.(string); ok && len(reqID) > 0 {
			p.Detail = fmt.Sprintf("%s [%s]", p.Detail, reqID[:6])
		}
	}

	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(p.GetStatus())

	_ = json.NewEncoder(w).Encode(p)
}
