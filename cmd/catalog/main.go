// Export the same query registry used by runtime for offline documentation.
package main

import (
	"encoding/json"
	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/bootstrap"
	"os"
)

func main() {
	type row struct {
		commands.Family
		Queries       []string         `json:"queries"`
		Reference     []commands.Entry `json:"reference"`
		DriverVersion string           `json:"driverVersion"`
	}
	rows := []row{}
	drivers := bootstrap.Drivers()
	for _, f := range commands.Families() {
		rows = append(rows, row{f, drivers[f.ID].ReadCommands(), commands.Reference(f.ID), drivers[f.ID].Version()})
	}
	e := json.NewEncoder(os.Stdout)
	e.SetIndent("", "  ")
	if err := e.Encode(rows); err != nil {
		panic(err)
	}
}
