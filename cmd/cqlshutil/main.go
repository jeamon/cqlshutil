// cqlshutil is a cli tool to display available versions and download specific versions of the cqlsh utility.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/jeamon/cqlshutil/app"
)

func main() {
	app := app.New(http.DefaultClient)
	if err := Execute(context.Background(), app); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func help() {
	fmt.Print(usage)
}

const usage = `Usage:

	This tool helps to download specific versions of the cqlsh utility from 2025.1 and 2025.2 releases.
	It provides command to list of available versions and another command to download a given version.
	
    Commands:

	- list: shows all available versions of cqlsh for download and availability in ScyllaDB Cloud.
	  
	  * Optional -lt flag accepted to show only versions that are less than the specified value.
	  * Optional -gt flag accepted to show only versions that are greater than the user-specified value.
	  * Flags -lt and -gt could be combined to select the specified exclusive range.
	  * Flags -lt and -gt accept version values like X or X.Y or X.Y.Z or X.Y.Z~rcN. X, Y, Z, N are numbers.
	
	- download: fetches the archive of the specified version and outputs the downloaded file to STDOUT.
	
    Syntax:

	cqlshutil list [-lt <archive-version>] [-gt <archive-version>]
	cqlshutil download <archive-version>
	cqlshutil help

    Examples:
	
	$ ./cqlshutil list
	$ ./cqlshutil list -lt 2025.1.5
	$ ./cqlshutil list -gt 2025.1.0~rc0
	$ ./cqlshutil list -gt 2025.1 -lt 2025.2.0~rc1
	$ ./cqlshutil download 2025.2.1 > cqlsh.tar.gz
	
	$ ./cqlshutil help

`
