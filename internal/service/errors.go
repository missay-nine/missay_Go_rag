package service

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"missay_Go_rag/internal/apperr"
)

func badRequest(message string) error {
	return apperr.New(apperr.KindBadRequest, message)
}

func unsupportedMedia(message string) error {
	return apperr.New(apperr.KindUnsupported, message)
}

func unauthorizedError(message string) error {
	return apperr.New(apperr.KindUnauthorized, message)
}

func forbiddenError(message string) error {
	return apperr.New(apperr.KindForbidden, message)
}

func conflictError(message string) error {
	return apperr.New(apperr.KindConflict, message)
}

func internalError(message string) error {
	return apperr.New(apperr.KindInternal, message)
}

func storageError(message string, err error) error {
	return apperr.Wrap(apperr.KindStorage, err, message)
}

func dependencyError(message string, err error) error {
	return apperr.Wrap(apperr.KindDependency, err, message)
}

func notFoundError(message string, err error) error {
	return apperr.Wrap(apperr.KindNotFound, err, message)
}

func classifyRepositoryError(message string, err error) error {
	if err == nil {
		return nil
	}
	if isNotFoundError(err) {
		return notFoundError(message, err)
	}
	return storageError(message, err)
}

func classifyParserError(err error) error {
	if err == nil {
		return nil
	}

	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "unsupported file type"):
		return unsupportedMedia(err.Error())
	case strings.Contains(lower, "empty document"):
		return badRequest(err.Error())
	case errors.Is(err, os.ErrNotExist), errors.Is(err, os.ErrPermission):
		return storageError("failed to read saved document", err)
	default:
		return storageError("failed to parse document", err)
	}
}

func classifyChunkError(err error) error {
	if err == nil {
		return nil
	}

	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, "chunk size") || strings.Contains(lower, "overlap") {
		return internalError(err.Error())
	}
	return apperr.Wrap(apperr.KindInternal, err, "failed to split document into chunks")
}

func classifyPromptError(err error) error {
	if err == nil {
		return nil
	}
	if apperr.IsKind(err, apperr.KindBadRequest) {
		return err
	}
	return apperr.Wrap(apperr.KindInternal, err, "failed to build answer prompt")
}

func isNotFoundError(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "not found")
}

func isDuplicateError(err error) bool {
	lower := strings.ToLower(strings.TrimSpace(err.Error()))
	return strings.Contains(lower, "duplicate") || strings.Contains(lower, "already exists")
}

func joinCleanupError(kind apperr.Kind, message string, cause error, cleanupErrs ...error) error {
	filtered := make([]error, 0, len(cleanupErrs)+1)
	if cause != nil {
		filtered = append(filtered, cause)
	}
	for _, cleanupErr := range cleanupErrs {
		if cleanupErr != nil {
			filtered = append(filtered, cleanupErr)
		}
	}
	if len(filtered) == 0 {
		return apperr.New(kind, message)
	}
	if len(filtered) == 1 {
		return apperr.Wrap(kind, filtered[0], message)
	}
	return apperr.Wrap(kind, errors.Join(filtered...), message)
}

func buildFailureMessage(message string, cause error) string {
	message = strings.TrimSpace(message)
	if cause == nil {
		return message
	}

	causeMessage := strings.TrimSpace(cause.Error())
	switch {
	case message == "":
		return causeMessage
	case causeMessage == "":
		return message
	case strings.Contains(causeMessage, message):
		return causeMessage
	default:
		return fmt.Sprintf("%s: %s", message, causeMessage)
	}
}
