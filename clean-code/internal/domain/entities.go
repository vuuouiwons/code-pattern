package domain

// User represents the core authenticated user business entity.
// Pure domain struct with zero framework or ORM dependencies.
type User struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	Password string `json:"-"`
}

// Data represents the core Data business entity.
// Pure domain struct with zero framework or ORM dependencies.
type Data struct {
	ID    uint   `json:"id"`
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
	Data3 string `json:"data3"`
}
