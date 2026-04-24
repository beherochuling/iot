package test

import (
	"beesoft.ink/application/charge/app/g"
	"fmt"
	"testing"
)

func TestUser(t *testing.T) {
	user := User{Name: "Alice"}
	_, err := g.DB().Insert(&user)
	if err != nil {
		panic(err)
	}

	_, err = g.DB().ID(user.ID).Delete(&User{})
	if err != nil {
		panic(err)
	}

	var users []User
	err = g.DB().Find(&users)
	if err != nil {
		panic(err)
	}

	for _, user := range users {
		fmt.Printf("User: %s, CreatedAt: %d, DeletedAt: %d\n", user.Name, user.CreatedAt, user.DeletedAt)
	}
}
