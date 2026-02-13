package shortcode

import (
	"regexp"
	"testing"
)

func TestGenerate(testing *testing.T) {
	regex := regexp.MustCompile(`^[a-zA-Z0-9_]{10}$`)

	for i := 0; i < 1000; i++ {
		code, err := Generate()
		if err != nil {
			testing.Fatal("Generate() return error", err)
		}
		if len(code) != 10 {
			testing.Fatal("the code should be 10 characters long:", len(code), "код:", code)
		}
		if !regex.MatchString(code) {
			testing.Fatal("there are invalid characters in the code:", code)
		}
	}
}
