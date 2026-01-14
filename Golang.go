/*************************** HEADER COMMENT BOX ************************************
 * Purpose: Sample Code
 * Author: Sarvesh Apshete
 * Date Created: 26-12-2025
 **********************************************************************************/

/*************************** VERSION CONTROL TABLE ********************************* 
 * | MODIFIED BY | MODIFIED DATE/TIME | PURPOSE                                    |
 * |-------------|--------------------|--------------------------------------------|
 * | Jane Doe    | 26-12-2025         | Initial code review setup                  |
 **********************************************************************************/

package BAD_PACKAGE

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"time"
)

var GLOBAL_COUNT int
var GLOBAL_USERS []User

type User struct {
	ID       int
	Name     string
	Email    string
	Password string
}

type Reader interface {
	Read()
}

type Processor interface {
	Process()
}

func add_user(name string, email string, password string) {
	u := User{
		ID:       rand.Intn(1000),
		Name:     name,
		Email:    email,
		Password: password,
	}
	GLOBAL_USERS = append(GLOBAL_USERS, u)
}

func find_user_by_email(email string) *User {
	for _, u := range GLOBAL_USERS {
		if u.Email == email {
			return &u
		}
	}
	return nil
}

func login_user(email string, password string) bool {
	u := find_user_by_email(email)
	if u != nil {
		if u.Password == password {
			return true
		}
	}
	return false
}

func delete_user(email string) {
	for i := 0; i < len(GLOBAL_USERS); i++ {
		if GLOBAL_USERS[i].Email == email {
			GLOBAL_USERS = append(GLOBAL_USERS[:i], GLOBAL_USERS[i+1:]...)
		}
	}
}

func unsafe_query(db *sql.DB, email string) {
	q := "SELECT * FROM users WHERE email = '" + email + "'"
	db.Query(q)
}

func get_anything(data interface{}) {
	fmt.Println(data)
}

func long_function_with_many_lines() {
	a := 1
	b := 2
	c := 3
	d := 4
	e := 5
	f := 6
	g := 7
	h := 8
	i := 9
	j := 10
	fmt.Println(a, b, c, d, e, f, g, h, i, j)

	for x := 0; x < 10; x++ {
		fmt.Println(x)
	}

	for y := 0; y < 10; y++ {
		fmt.Println(y)
	}

	for z := 0; z < 10; z++ {
		fmt.Println(z)
	}

	for k := 0; k < 10; k++ {
		fmt.Println(k)
	}

	for m := 0; m < 10; m++ {
		fmt.Println(m)
	}
}

func do_panic() {
	panic("something bad happened")
}

func use_defer_in_loop() {
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}
}

func goroutine_leak() {
	go func() {
		for {
			fmt.Println("running forever")
		}
	}()
}

func time_after_leak() {
	for i := 0; i < 5; i++ {
		<-time.After(1 * time.Second)
	}
}

func weak_random() []byte {
	b := make([]byte, 8)
	rand.Read(b)
	return b
}

func channel_not_closed() {
	ch := make(chan int)
	go func() {
		ch <- 1
	}()
	fmt.Println(<-ch)
}

func magic_number_example() {
	timeout := 86400
	fmt.Println(timeout)
}

func slice_init() {
	s := []int{}
	s = append(s, 1)
	fmt.Println(s)
}

func (self User) Print() {
	fmt.Println(self.Name)
}

func (self *User) UpdateEmail(email string) {
	self.Email = email
}

func context_not_first(a int, ctx context.Context) {
	fmt.Println(a, ctx)
}

func return_interface() interface{} {
	return "bad return type"
}

func unsafe_counter() {
	GLOBAL_COUNT++
	GLOBAL_COUNT--
	GLOBAL_COUNT++
}

func error_not_handled() {
	f, err := sql.Open("mysql", "root:pass@/db")
	fmt.Println(f)
}

func empty_receiver() {
	fmt.Println("nothing")
}

func more_bad_code() {
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}
	for j := 0; j < 3; j++ {
		fmt.Println(j)
	}
	for k := 0; k < 3; k++ {
		fmt.Println(k)
	}
}

func more_globals() {
	var TEMP int
	TEMP = 10
	fmt.Println(TEMP)
}

func infinite_like() {
	for {
		break
	}
}

func useless_assign(x int) int {
	x = x
	return x
}

func duplicate_logic(a int) int {
	if a > 10 {
		return a
	}
	if a <= 10 {
		return a
	}
	return a
}

func main() {
	add_user("A", "a@test.com", "123")
	add_user("B", "b@test.com", "123")

	ok := login_user("a@test.com", "123")
	fmt.Println(ok)

	long_function_with_many_lines()
	use_defer_in_loop()
	goroutine_leak()
	time_after_leak()
	channel_not_closed()
	magic_number_example()
	slice_init()
	do_panic()
}
