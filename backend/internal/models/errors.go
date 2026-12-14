package models

import "net/http"

// Коды ошибок из раздела 7.1 ТЗ. Другие коды не используются.
const (
	CodeValidationError           = "validation_error"
	CodeAssigneesRequired         = "assignees_required"
	CodeInvalidAssignee           = "invalid_assignee"
	CodeInvalidPeriod             = "invalid_period"
	CodeUnauthorized              = "unauthorized"
	CodeInvalidCredentials        = "invalid_credentials"
	CodeForbidden                 = "forbidden"
	CodeCSRFInvalid               = "csrf_invalid"
	CodeNotFound                  = "not_found"
	CodeInvalidState              = "invalid_state"
	CodeTaskFinalized             = "task_finalized"
	CodeAssigneePreviouslyRemoved = "assignee_previously_removed"
	CodeVersionConflict           = "version_conflict"
	CodeTooManyAttempts           = "too_many_attempts"
	CodeInternalError             = "internal_error"
)

// AppError — доменная ошибка, которую handler сериализует в единый JSON.
type AppError struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
}

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func Validation(fields map[string]string) *AppError {
	return &AppError{
		Status:  http.StatusBadRequest,
		Code:    CodeValidationError,
		Message: "Ошибка валидации",
		Fields:  fields,
	}
}

func InvalidJSON() *AppError {
	return &AppError{
		Status:  http.StatusBadRequest,
		Code:    CodeValidationError,
		Message: "Некорректный JSON",
	}
}

func AssigneesRequired() *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: CodeAssigneesRequired, Message: "Укажите хотя бы одного исполнителя"}
}

func InvalidAssignee() *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: CodeInvalidAssignee, Message: "Указан недопустимый исполнитель"}
}

func InvalidPeriod() *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: CodeInvalidPeriod, Message: "Некорректный период"}
}

func Unauthorized() *AppError {
	return &AppError{Status: http.StatusUnauthorized, Code: CodeUnauthorized, Message: "Требуется авторизация"}
}

func InvalidCredentials() *AppError {
	return &AppError{Status: http.StatusUnauthorized, Code: CodeInvalidCredentials, Message: "Неверный логин или пароль"}
}

func Forbidden() *AppError {
	return &AppError{Status: http.StatusForbidden, Code: CodeForbidden, Message: "Недостаточно прав"}
}

func CSRFInvalid() *AppError {
	return &AppError{Status: http.StatusForbidden, Code: CodeCSRFInvalid, Message: "Недействительный CSRF-токен"}
}

func NotFound() *AppError {
	return &AppError{Status: http.StatusNotFound, Code: CodeNotFound, Message: "Не найдено"}
}

func InvalidState() *AppError {
	return &AppError{Status: http.StatusConflict, Code: CodeInvalidState, Message: "Операция недопустима в текущем состоянии"}
}

func TaskFinalized() *AppError {
	return &AppError{Status: http.StatusConflict, Code: CodeTaskFinalized, Message: "Задача уже подтверждена или отменена"}
}

func AssigneePreviouslyRemoved() *AppError {
	return &AppError{
		Status:  http.StatusConflict,
		Code:    CodeAssigneePreviouslyRemoved,
		Message: "Нельзя повторно назначить сотрудника, снятого с задачи",
	}
}

func VersionConflict() *AppError {
	return &AppError{Status: http.StatusConflict, Code: CodeVersionConflict, Message: "Задачу уже изменили"}
}

func TooManyAttempts() *AppError {
	return &AppError{
		Status:  http.StatusTooManyRequests,
		Code:    CodeTooManyAttempts,
		Message: "Слишком много неудачных попыток входа. Повторите позже",
	}
}

func Internal() *AppError {
	return &AppError{Status: http.StatusInternalServerError, Code: CodeInternalError, Message: "Внутренняя ошибка сервера"}
}
