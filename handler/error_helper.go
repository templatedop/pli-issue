package handler

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	apierrors "gitlab.cept.gov.in/it-2.0-common/n-api-errors"
)

// func handleRepoError(err error, notFoundMsg string, internalMsg string) error {

// 	if errors.Is(err, pgx.ErrNoRows) {
// 		return apierrors.HandleErrorWithStatusCodeAndMessage(
// 			apierrors.HTTPErrorNotFound,
// 			notFoundMsg,
// 			nil,
// 		)
// 	}

//		return apierrors.HandleErrorWithStatusCodeAndMessage(
//			apierrors.HTTPErrorServerError,
//			internalMsg,
//			err,
//		)
//	}
func handleRepoError(err error, notFoundMsg string, internalMsg string) error {

	if errors.Is(err, pgx.ErrNoRows) {
		return notFound(notFoundMsg)
	}

	return serverError(internalMsg, err)
}
func badRequest(msg string) error {
	return apierrors.HandleErrorWithStatusCodeAndMessage(
		apierrors.HTTPErrorBadRequest,
		msg,
		nil,
	)
}

func notFound(msg string) error {
	return apierrors.HandleErrorWithStatusCodeAndMessage(
		apierrors.HTTPErrorNotFound,
		msg,
		nil,
	)
}

func serverError(msg string, err error) error {
	return apierrors.HandleErrorWithStatusCodeAndMessage(
		apierrors.HTTPErrorServerError,
		withErrorDetail(msg, err),
		err,
	)
}

func conflict(msg string) error {
	return apierrors.HandleErrorWithStatusCodeAndMessage(
		apierrors.HTTPErrorConflict,
		msg,
		nil,
	)
}
func invalidDate(field string) error {
	return badRequest("Invalid " + field + " format. Expected YYYY-MM-DD")
}

func withErrorDetail(msg string, err error) string {
	if err == nil {
		return msg
	}

	detail := strings.TrimSpace(rootErrorMessage(err))
	if detail == "" {
		return msg
	}

	if strings.Contains(strings.ToLower(msg), strings.ToLower(detail)) {
		return msg
	}

	return fmt.Sprintf("%s: %s", msg, detail)
}

func rootErrorMessage(err error) string {
	if err == nil {
		return ""
	}

	last := err
	for {
		next := errors.Unwrap(last)
		if next == nil {
			break
		}
		last = next
	}

	return last.Error()
}

// // finalizeHandlerError handles returned errors before the framework's global
// // request logger runs. This keeps HTTP status codes and logs aligned even when
// // the shared server middleware order is unfavorable.
// func finalizeHandlerError() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		c.Next()

// 		lastErr := c.Errors.Last()
// 		if lastErr == nil {
// 			return
// 		}

// 		// If a response is already committed, avoid attempting a second write.
// 		if c.Writer.Written() {
// 			c.Errors = nil
// 			return
// 		}

// 		apierrors.HandleCommonError(c, lastErr.Err)
// 		c.Errors = nil
// 		c.Abort()
// 	}
// }
