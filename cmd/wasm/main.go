package main

import (
	"syscall/js" // Used to interact with the Javascript DOM

	"github.com/Shuddown/albhed-translator/pkg/albhed" // Import your logic package
)

func main() {
	// Create a channel to keep the Go program running
	c := make(chan struct{})

	// 1. Create the wrapper function
	// This function adapts JS types to Go types
	jsFunc := js.FuncOf(func(this js.Value, args []js.Value) any {
		// Safety check: Ensure we have enough arguments
		if len(args) < 3 {
			return "Error: Missing arguments"
		}

		// 2. Extract arguments from JS
		input := args[0].String()
		fromLang := albhed.Lang(args[1].Int()) // Cast JS int to your Lang type
		toLang := albhed.Lang(args[2].Int())

		// 3. Call your Pure Business Logic
		result := albhed.Translate(input, fromLang, toLang)

		// 4. Return the result back to JS
		return result
	})

	// 5. Expose the function to the Global Window object
	js.Global().Set("doTranslation", jsFunc)

	// Keep the Wasm alive
	<-c
}
