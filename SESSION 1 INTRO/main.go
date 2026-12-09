package main

import (
	"fmt"
	"strings"
)

func checkPortalAccess(student string, database map[string] bool) string{

	student = strings.TrimSpace(strings.ToUpper(student))

	accessGranted, found := database[student]

	if found {
		if accessGranted {
			return "💹 Access Granted for " + student
		}
		return "⛔ Denied Access for " + student
	}
	return student + " not found in the database"
}


func main() {

	names := []string {
		"TOMIWA SHOAGA", "KUNLE AFOD", "ADEBAYO SALAMI", "EBENEZER OBEY",
	}

	portalAccess := map[string] bool {
		"TOMIWA SHOAGA": true,
		"AVID TOMMY": true,
		"KUNLE AFOD": false,
		"ADE BAYO": false,
	}

	for _, name := range names {
		fmt.Println(checkPortalAccess(name, portalAccess))
	}


}