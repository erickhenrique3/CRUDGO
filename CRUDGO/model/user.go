package model


type Role string

const (
	Admin     Role = "admin"
	Seller    Role = "seller"
	User      Role = "user"
)

type User struct {
	id   int
	name string
	age  int
	role Role
}