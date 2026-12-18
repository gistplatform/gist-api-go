//go:build go1.23

package gist_test

import (
	"context"
	"fmt"

	gist "github.com/gistplatform/gist-api-go"
)

func ExamplePage_All() {
	client, closeServer := exampleClient(examplePagedContactsHandler)
	defer closeServer()
	ctx := context.Background()

	page, err := client.Contacts.List(ctx, gist.ContactListParams{PerPage: 1})
	if err != nil {
		panic(err)
	}
	for record, err := range page.All(ctx) {
		if err != nil {
			panic(err)
		}
		fmt.Println(record["id"])
	}
	// Output:
	// 1
	// 2
}

func ExamplePager_All() {
	client, closeServer := exampleClient(examplePagedContactsHandler)
	defer closeServer()
	ctx := context.Background()

	page, err := client.Contacts.List(ctx, gist.ContactListParams{PerPage: 1})
	if err != nil {
		panic(err)
	}
	for record, err := range page.Pager().All(ctx) {
		if err != nil {
			panic(err)
		}
		fmt.Println(record["id"])
	}
	// Output:
	// 1
	// 2
}
