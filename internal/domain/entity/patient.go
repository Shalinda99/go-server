package entity

// Patient represents a simplified patient structure
type Patient struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// NewPatient creates a new patient with the given ID, name, and age
func NewPatient(id, name string, age int) *Patient {
	return &Patient{
		ID:   id,
		Name: name,
		Age:  age,
	}
}
