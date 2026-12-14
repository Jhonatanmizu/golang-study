package main

import (
	"fmt"
	"net/url"
)

func main() {

	s := "postgres://user:pass@host.com:5432/path?k=v#f"

	u, err := url.Parse(s)

	if err != nil {
		panic(err)
	}

	fmt.Println(u.Scheme)

	fmt.Println(u.Opaque)

	fmt.Println(u.User)

	fmt.Println(u.Host)

	fmt.Println(u.Port)

	fmt.Println(u.Path)

	fmt.Println(u.Query)

	fmt.Println(u.Fragment)

	p, _ := u.User.Password()
	fmt.Println(p)
}
