package gogeek

import "errors"

// Errors wrapped by those that queries return. Check for them with errors.Is.
// Cancelled and timed out queries wrap context.Canceled and
// context.DeadlineExceeded.
var (
	// ErrInvalidOption means a query option was given an out-of-range or
	// otherwise invalid argument. No request was made.
	ErrInvalidOption = errors.New("invalid option")
	// ErrAPIError means BGG described an error in its response, such as an
	// unknown username. The wrapping error includes BGG's message.
	ErrAPIError = errors.New("BGG returned an error")
	// ErrMaxRetriesExceeded means BGG accepted the request but was still
	// preparing the response after the last retry. Trying again later may
	// succeed.
	ErrMaxRetriesExceeded = errors.New("exceeded maximum retries while waiting for BGG to process request")
	// ErrUnexpectedStatusCode means BGG answered with a status other than 200,
	// including a 429 or 503 that persisted through every retry.
	ErrUnexpectedStatusCode = errors.New("unexpected status code")
	// ErrHTTPError means the request could not be sent or its response could
	// not be read.
	ErrHTTPError = errors.New("HTTP request failed")
	// ErrEmptyResponse means BGG answered with an empty body.
	ErrEmptyResponse = errors.New("empty response body")
	// ErrUnmarshalError means the response could not be parsed.
	ErrUnmarshalError = errors.New("failed to unmarshal XML response")
)
