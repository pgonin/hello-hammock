// Package app is the application code.
package app

import "example.com/hello-hammock/libs/greeter"

// Message returns the message of the application.
func Message() string {
	return greeter.Greet("Hammock")
}
