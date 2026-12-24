// Chapter 9: Mosca's rule, for a few kinds of data.
package main

import "fmt"

func main() {
	const migrate = 4 // years to change everything
	data := []struct {
		name  string
		years float64 // how long it must stay secret
	}{
		{"medical records", 60}, {"company secrets", 15}, {"passwords for databases", 5},
		{"customer addresses", 10}, {"tomorrow's announcement", 0.01}, {"ten-minute sign-in token", 0},
	}
	fmt.Printf("%-26s", "Changing takes 4 years.")
	guesses := []float64{8, 15, 25}
	for _, z := range guesses {
		fmt.Printf("machine in %2.0f y   ", z)
	}
	fmt.Println()
	for _, d := range data {
		fmt.Printf("%-26s", d.name)
		for _, z := range guesses {
			answer := "in time"
			if late := d.years + migrate - z; late > 0 {
				answer = fmt.Sprintf("late by %.0f y", late)
			}
			fmt.Printf("%-17s", answer)
		}
		fmt.Println()
	}
}
