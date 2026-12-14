package models

import "testing"

func TestErrorCatalog(t *testing.T) {
	cases := []*AppError{
		Validation(map[string]string{"title": "Название должно содержать от 3 до 150 символов"}),
		InvalidJSON(),
		AssigneesRequired(),
		InvalidAssignee(),
		InvalidPeriod(),
		Unauthorized(),
		InvalidCredentials(),
		Forbidden(),
		CSRFInvalid(),
		NotFound(),
		InvalidState(),
		TaskFinalized(),
		AssigneePreviouslyRemoved(),
		VersionConflict(),
		TooManyAttempts(),
		Internal(),
	}
	seen := map[string]int{}
	for _, err := range cases {
		if err.Error() == "" || err.Status == 0 || err.Code == "" {
			t.Fatalf("incomplete error: %+v", err)
		}
		seen[err.Code] = err.Status
	}
	want := map[string]int{
		CodeValidationError:           400,
		CodeAssigneesRequired:         400,
		CodeInvalidAssignee:           400,
		CodeInvalidPeriod:             400,
		CodeUnauthorized:              401,
		CodeInvalidCredentials:        401,
		CodeForbidden:                 403,
		CodeCSRFInvalid:               403,
		CodeNotFound:                  404,
		CodeInvalidState:              409,
		CodeTaskFinalized:             409,
		CodeAssigneePreviouslyRemoved: 409,
		CodeVersionConflict:           409,
		CodeTooManyAttempts:           429,
		CodeInternalError:             500,
	}
	if len(seen) != len(want) {
		t.Fatalf("codes: got %d want %d", len(seen), len(want))
	}
	for code, status := range want {
		if seen[code] != status {
			t.Fatalf("%s: status %d", code, seen[code])
		}
	}
	if Validation(map[string]string{"login": "Укажите логин"}).Fields["login"] == "" {
		t.Fatal("fields")
	}
	if InvalidCredentials().Message != "Неверный логин или пароль" {
		t.Fatal(InvalidCredentials().Message)
	}
	if AssigneePreviouslyRemoved().Message != "Нельзя повторно назначить сотрудника, снятого с задачи" {
		t.Fatal(AssigneePreviouslyRemoved().Message)
	}
}
