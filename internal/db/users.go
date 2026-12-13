package db

// User is a registered forum member. The password hash never leaves this package.
type User struct {
	ID       string // UUID
	Email    string
	Username string
}
