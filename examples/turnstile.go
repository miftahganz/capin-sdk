// Run with CAPIN_API_KEY, SITEKEY, and SITEURL set in the environment.
// From a module that requires github.com/miftahganz/capin-sdk/go, or
// with a replace directive pointing at ../go for a local checkout.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	capin "github.com/miftahganz/capin-sdk/go"
)

func main() {
	client, err := capin.New(os.Getenv("CAPIN_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Turnstile(context.Background(), capin.TurnstileParams{
		Sitekey: os.Getenv("SITEKEY"),
		Siteurl: os.Getenv("SITEURL"),
	})
	if err != nil {
		log.Fatal(err)
	}
	if result.Token != "" {
		fmt.Println(result.Token)
	} else {
		fmt.Println(result.Raw)
	}
}
