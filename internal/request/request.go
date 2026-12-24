// Package request implements the shared HTTP fetch, retry, and XML
// unmarshalling layer used by every GoGeek endpoint package.
package request

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	gogeek "github.com/kkjdaniel/gogeek/v3"
)

// maxBackoff caps the delay between retries, including server-supplied
// Retry-After values.
const maxBackoff = 30 * time.Second

var (
	// tokenRegex matches the parts of a response that need individual handling:
	// a whole CDATA section, or an ampersand along with the rest of the entity
	// or character reference it introduces, if any.
	tokenRegex = regexp.MustCompile(`(?s)<!\[CDATA\[.*?\]\]>|&(?:#[0-9]+;|#x[0-9a-fA-F]+;|[a-zA-Z][a-zA-Z0-9]*;)?`)
	// illegalCharRegex matches characters that XML 1.0 forbids.
	illegalCharRegex = regexp.MustCompile(`[\x00-\x08\x0B\x0C\x0E-\x1F\x{FFFE}\x{FFFF}]`)
)

// FetchAndUnmarshal performs an authenticated, rate-limited GET request to
// url and unmarshals the XML response into v. It retries on 202 (BGG still
// processing), 429, and 503, honouring Retry-After when present and
// otherwise applying exponential backoff with jitter. All other non-200
// statuses and transport errors fail immediately, as does a 200 whose body
// describes an error rather than data.
func FetchAndUnmarshal(ctx context.Context, client *gogeek.Client, url string, v any) error {
	maxRetries, baseDelay := client.RetryPolicy()

	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return fmt.Errorf("%w: %v", gogeek.ErrHTTPError, err)
		}

		if err := client.Prepare(ctx, req); err != nil {
			return err
		}

		resp, err := client.HTTPClient().Do(req)
		if err != nil {
			return fmt.Errorf("%w: %w", gogeek.ErrHTTPError, err)
		}

		if isRetryable(resp.StatusCode) {
			retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
			_ = resp.Body.Close()

			if attempt == maxRetries {
				// 202 means BGG accepted the request and is still preparing
				// it — polling again later may succeed. 429/503 mean the
				// server refused throughout.
				if resp.StatusCode == http.StatusAccepted {
					return gogeek.ErrMaxRetriesExceeded
				}
				return fmt.Errorf("%w: %d", gogeek.ErrUnexpectedStatusCode, resp.StatusCode)
			}

			if err := sleepCtx(ctx, backoffDelay(baseDelay, attempt, retryAfter)); err != nil {
				return err
			}
			continue
		}

		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("%w: %d", gogeek.ErrUnexpectedStatusCode, resp.StatusCode)
		}

		if readErr != nil {
			return fmt.Errorf("%w: failed to read response body: %w", gogeek.ErrHTTPError, readErr)
		}

		if len(body) == 0 {
			return gogeek.ErrEmptyResponse
		}

		return unmarshalXML(body, v)
	}
}

func isRetryable(statusCode int) bool {
	switch statusCode {
	case http.StatusAccepted, http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return true
	}
	return false
}

// backoffDelay computes the wait before the next attempt: the server's
// Retry-After when given, otherwise exponential backoff with equal jitter,
// both capped at maxBackoff. A base of zero disables the exponential backoff.
func backoffDelay(base time.Duration, attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		return min(retryAfter, maxBackoff)
	}
	if base <= 0 {
		return 0
	}

	delay := base << attempt
	if delay <= 0 || delay > maxBackoff {
		delay = maxBackoff
	}
	half := delay / 2
	return half + rand.N(half+1)
}

// parseRetryAfter handles both forms of the header: delay-seconds and HTTP-date.
func parseRetryAfter(header string) time.Duration {
	if header == "" {
		return 0
	}
	if secs, err := strconv.Atoi(header); err == nil && secs >= 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(header); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func unmarshalXML(body []byte, v any) error {
	body = fixMalformedXML(body)

	if err := findAPIError(body); err != nil {
		return err
	}

	if err := xml.Unmarshal(body, v); err != nil {
		return fmt.Errorf("%w: failed to unmarshal into %T: %v", gogeek.ErrUnmarshalError, v, err)
	}

	return nil
}

// findAPIError returns the error described by a response body, or nil when the
// body holds data. Without this check an error body would unmarshal cleanly
// into an empty result. BGG reports errors in several shapes:
//
//	<errors><error><message>Invalid username specified</message></error></errors>
//	<error message="Not Found"/>
//	<div class='messagebox error'>Invalid object or user</div>
//	<guild id="0"><error>Guild not found.</error></guild>
//
// Only the root and its first child are inspected, so the cost does not grow
// with the size of the response.
func findAPIError(body []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(body))

	for depth := 0; depth < 2; {
		token, err := decoder.Token()
		if err != nil {
			// Malformed XML is left for the caller's unmarshal to report.
			return nil
		}

		switch element := token.(type) {
		case xml.StartElement:
			if isErrorElement(element.Name.Local, depth == 0) {
				return decodeAPIError(decoder, element)
			}
			depth++
		case xml.EndElement:
			return nil
		}
	}

	return nil
}

func isErrorElement(name string, isRoot bool) bool {
	switch name {
	case "error":
		return true
	case "errors", "div", "html":
		return isRoot
	}
	return false
}

func decodeAPIError(decoder *xml.Decoder, start xml.StartElement) error {
	var detail struct {
		Attr    string `xml:"message,attr"`
		Message string `xml:"message"`
		Nested  string `xml:"error>message"`
		Text    string `xml:",chardata"`
	}
	if err := decoder.DecodeElement(&detail, &start); err != nil {
		return fmt.Errorf("%w: unreadable error body: %v", gogeek.ErrAPIError, err)
	}

	for _, message := range []string{detail.Attr, detail.Message, detail.Nested, detail.Text} {
		if message = strings.Join(strings.Fields(message), " "); message != "" {
			return fmt.Errorf("%w: %s", gogeek.ErrAPIError, message)
		}
	}
	return fmt.Errorf("%w: no message given", gogeek.ErrAPIError)
}

// fixMalformedXML repairs the parts of BGG's output that a strict XML parser
// rejects: bare ampersands, HTML entities, invalid UTF-8, and characters that
// XML forbids, whether written literally or as character references. CDATA
// sections keep their content, other than forbidden characters.
func fixMalformedXML(data []byte) []byte {
	xmlStr := strings.ToValidUTF8(string(data), "\uFFFD")
	xmlStr = tokenRegex.ReplaceAllStringFunc(xmlStr, fixToken)
	xmlStr = illegalCharRegex.ReplaceAllString(xmlStr, "")

	return []byte(xmlStr)
}

func fixToken(token string) string {
	switch token {
	case "&":
		return "&amp;"
	case "&amp;", "&lt;", "&gt;", "&apos;", "&quot;":
		return token
	}

	if strings.HasPrefix(token, "<![CDATA[") {
		return token
	}
	if strings.HasPrefix(token, "&#") {
		if isLegalCharRef(token) {
			return token
		}
		return ""
	}

	// Escaping the result keeps entities for markup characters, such as &LT;,
	// from introducing markup, and turns unknown entities into literal text.
	return html.EscapeString(html.UnescapeString(token))
}

// isLegalCharRef reports whether a numeric character reference, such as &#233;
// or &#xE9;, names a character that XML 1.0 allows.
func isLegalCharRef(ref string) bool {
	digits, base := ref[2:len(ref)-1], 10
	if digits[0] == 'x' {
		digits, base = digits[1:], 16
	}

	char, err := strconv.ParseUint(digits, base, 32)
	if err != nil {
		return false
	}

	switch {
	case char == '\t', char == '\n', char == '\r':
		return true
	case char < 0x20, char >= 0xD800 && char <= 0xDFFF, char == 0xFFFE, char == 0xFFFF:
		return false
	}
	return char <= unicode.MaxRune
}
