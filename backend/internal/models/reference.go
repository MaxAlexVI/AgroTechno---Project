package models

// NamedRef — элемент справочника участков или типов работ.
type NamedRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// WorkerRef — сотрудник с ролью работника для формы назначения.
type WorkerRef struct {
	ID       int    `json:"id"`
	FullName string `json:"full_name"`
}

// ReferenceList — справочники. Workers заполняется только для руководителя.
type ReferenceList struct {
	Plots      []NamedRef
	WorkTypes  []NamedRef
	Workers    []WorkerRef
	ForManager bool
}
