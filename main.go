package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
)

// LocationCount stores a location and the number of orders sent there.
type LocationCount struct {
	Name  string
	Count int
}

func main() {
	// Open the Etsy CSV file ------------------------------------
	file, err := os.Open("EtsySoldOrders2026_noNames.csv")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	// Create a CSV reader ----------------------------------------
	reader := csv.NewReader(file)

	// Read all rows from the CSV ---------------------------------
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("Error reading CSV:", err)
		return
	}

	// The first row contains the column headers -------------------
	headers := records[0]

	// Find the column numbers we need
	orderIDColumn := findColumn(headers, "Order ID")
	cityColumn := findColumn(headers, "Ship City")
	stateColumn := findColumn(headers, "Ship State")
	countryColumn := findColumn(headers, "Ship Country")

	// Make sure all required columns were found
	if orderIDColumn == -1 ||
		cityColumn == -1 ||
		stateColumn == -1 ||
		countryColumn == -1 {
		fmt.Println("Error: Could not find one or more required columns")
		return
	}

	// Create maps to count orders by location
	countryCounts := make(map[string]int)
	stateCounts := make(map[string]int)
	cityCounts := make(map[string]int)

	// Keep track of Order IDs we have already processed
	seenOrders := make(map[string]bool)

	// Create a nested map to organize orders by country, state, and city.
	locationHierarchy := make(map[string]map[string]map[string]int)

	// Keep track of the total number of unique orders
	totalOrders := 0

	// Process each order row
	for _, record := range records[1:] {
		orderID := record[orderIDColumn]

		// If we have already processed this Order ID,
		// skip this row.
		if seenOrders[orderID] {
			continue
		}

		// Mark this Order ID as processed
		seenOrders[orderID] = true

		// Get the shipping information
		city := record[cityColumn]
		state := record[stateColumn]
		country := record[countryColumn]

		// Increase the total unique order count
		totalOrders++

		// Count the order's location
		countryCounts[country]++
		stateCounts[state]++
		cityCounts[city]++

		// Create the country map if it doesn't exist
		if locationHierarchy[country] == nil {
			locationHierarchy[country] = make(map[string]map[string]int)
		}

		// Create the state map if it doesn't exist
		if locationHierarchy[country][state] == nil {
			locationHierarchy[country][state] = make(map[string]int)
		}

		// Increase the order count for this city
		locationHierarchy[country][state][city]++
	}

	// Print total unique orders
	fmt.Println("\nTotal Unique Orders:", totalOrders)

	// Print country totals
	fmt.Println("\nOrders by Country:")
	printSortedCounts(countryCounts)

	// Print state totals
	fmt.Println("\nOrders by State:")
	printSortedCounts(stateCounts)

	// Print city totals
	fmt.Println("\nOrders by City:")
	printSortedCounts(cityCounts)

	// Print hierarchical location totals
	fmt.Println("\nOrders by Location Hierarchy:")
	printLocationHierarchy(locationHierarchy)
}

// printSortedCounts sorts a map of locations by order count
// from highest to lowest and prints the results.
func printSortedCounts(counts map[string]int) {
	// Create a slice to hold the location counts
	locationCounts := make([]LocationCount, 0, len(counts))

	// Convert the map into a slice
	for name, count := range counts {
		locationCounts = append(locationCounts, LocationCount{
			Name:  name,
			Count: count,
		})
	}

	// Sort from highest count to lowest count
	sort.Slice(locationCounts, func(i, j int) bool {
		if locationCounts[i].Count == locationCounts[j].Count {
			return locationCounts[i].Name < locationCounts[j].Name
		}
		return locationCounts[i].Count > locationCounts[j].Count
	})

	// Print the sorted results
	for _, location := range locationCounts {
		fmt.Printf("%-30s %d\n", location.Name, location.Count)
	}
}

// printlocationHierarchy prints the shipping locations
// organized by country, state, and city.
func printLocationHierarchy(locationHierarchy map[string]map[string]map[string]int) {
	// Create a slice to hold the countries and their totals.
	countries := make(map[string]int)

	// Calculate the total orders for each country
	for country, states := range locationHierarchy {
		for _, cities := range states {
			for _, count := range cities {
				countries[country] += count
			}
		}
	}
	// Convert countries to a sortable slice.
	countryCounts := make([]LocationCount, 0, len(countries))

	for country, count := range countries {
		countryCounts = append(countryCounts, LocationCount{
			Name:  country,
			Count: count,
		})
	}

	// Sort countries by order count, highest to lowest.
	// If counts are equal, sort alphabetically.
	sort.Slice(countryCounts, func(i, j int) bool {
		if countryCounts[i].Count == countryCounts[j].Count {
			return countryCounts[i].Name < countryCounts[j].Name
		}

		return countryCounts[i].Count > countryCounts[j].Count
	})

	// Print each country.
	for _, country := range countryCounts {
		fmt.Printf("\n%s — %d orders\n", country.Name, country.Count)

		// Get the states for this country.
		states := locationHierarchy[country.Name]

		// Create a slice for the states.
		stateCounts := make([]LocationCount, 0, len(states))

		// Calculate the total orders for each state.
		for state, cities := range states {
			total := 0

			for _, count := range cities {
				total += count
			}

			stateCounts = append(stateCounts, LocationCount{
				Name:  state,
				Count: total,
			})
		}

		// Sort states by order count.
		// If counts are equal, sort alphabetically.
		sort.Slice(stateCounts, func(i, j int) bool {
			if stateCounts[i].Count == stateCounts[j].Count {
				return stateCounts[i].Name < stateCounts[j].Name
			}

			return stateCounts[i].Count > stateCounts[j].Count
		})

		// Print each state.
		for _, state := range stateCounts {
			fmt.Printf("    %s — %d orders\n", state.Name, state.Count)

			// Get the cities for this state.
			cities := states[state.Name]

			// Convert cities to a sortable slice.
			cityCounts := make([]LocationCount, 0, len(cities))

			for city, count := range cities {
				cityCounts = append(cityCounts, LocationCount{
					Name:  city,
					Count: count,
				})
			}

			// Sort cities by order count.
			// If counts are equal, sort alphabetically.
			sort.Slice(cityCounts, func(i, j int) bool {
				if cityCounts[i].Count == cityCounts[j].Count {
					return cityCounts[i].Name < cityCounts[j].Name
				}

				return cityCounts[i].Count > cityCounts[j].Count
			})

			// Print each city.
			for _, city := range cityCounts {
				fmt.Printf(
					"        %s — %d orders\n",
					city.Name,
					city.Count,
				)
			}
		}
	}
}

// findColumn searches the headers for a specific column name
// and returns its position.
func findColumn(headers []string, columnName string) int {
	for i, header := range headers {
		if header == columnName {
			return i
		}
	}

	// Return -1 if the column wasn't found
	return -1
}
