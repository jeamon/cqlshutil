package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"

	"github.com/jeamon/cqlshutil/app"
)

// validReleaseVersionRegex is used to match any X or X.Y or X.Y.Z or X.Y.Z~rcN patterns where X,Y,Z,N are numbers.
var validReleaseVersionRegex = regexp.MustCompile(`^([0-9]\d*|[0-9]\d*\.[0-9]\d*|[0-9]\d*\.[0-9]\d*\.[0-9]\d*|[0-9]\d*\.[0-9]\d*\.[0-9]\d*~rc[0-9]\d*)$`)

// Execute parses and validates user input(s) then call relevant features for processing.
func Execute(ctx context.Context, app app.Service) error {
	if len(os.Args) < 2 {
		return fmt.Errorf("command missing. use `%s help` for usage", os.Args[0])
	}

	var (
		ltFlagValue string
		gtFlagValue string
	)

	listCommand := flag.NewFlagSet("list", flag.ExitOnError)
	listCommand.StringVar(&ltFlagValue, "lt", "", "Optional -lt flag accepted to show only versions that are less than the user-specified value. Example: cqlshutil list -lt 2025.1.5")
	listCommand.StringVar(&gtFlagValue, "gt", "", "Optional -gt flag accepted to show only versions that are greater than the user-specified value. Example: cqlshutil list -gt 2025.1.2")

	var err error
	switch strings.ToLower(os.Args[1]) {
	case "list":
		if err = listCommand.Parse(os.Args[2:]); err != nil {
			return fmt.Errorf("wrong arguments provided: %v. use `%s help` for usage", err, os.Args[0])
		}

		switch {
		case ltFlagValue == "" && gtFlagValue == "":
			return app.ListAllArchiveVersions(ctx, os.Stdout)

		case ltFlagValue == "" && gtFlagValue != "":
			if !isValidFlagValue(gtFlagValue) {
				return fmt.Errorf("provided `%s` is an invalid value. use `%s help` for usage", gtFlagValue, os.Args[0])
			}
			return app.ListArchiveVersionsGreaterThan(ctx, os.Stdout, gtFlagValue)

		case ltFlagValue != "" && gtFlagValue == "":
			if !isValidFlagValue(ltFlagValue) {
				return fmt.Errorf("provided `%s` is an invalid value. use `%s help` for usage", ltFlagValue, os.Args[0])
			}
			return app.ListArchiveVersionsLessThan(ctx, os.Stdout, ltFlagValue)

		case ltFlagValue <= gtFlagValue:
			return fmt.Errorf("-lt flag value should be strictly higher than -gt flag value. use `%s help` for usage", os.Args[0])

		case isValidFlagValue(ltFlagValue) && isValidFlagValue(gtFlagValue):
			return app.ListArchiveVersionsFromRange(ctx, os.Stdout, gtFlagValue, ltFlagValue)

		default:
			return fmt.Errorf("make sure to provide valid value(s). use `%s help` for usage", os.Args[0])
		}

	case "download":
		if len(os.Args) != 3 {
			return fmt.Errorf("invalid syntax. use `%s help` for usage", os.Args[0])
		}
		version := strings.TrimSpace(os.Args[2])
		if version == "" {
			return fmt.Errorf("archive version cannot be empty. use `%s help` for usage", os.Args[0])
		}
		if !isValidFlagValue(version) {
			return fmt.Errorf("provided `%s` is an invalid version. use `%s help` for usage", version, os.Args[0])
		}
		if err = app.DownloadArchive(ctx, os.Stdout, version, runtime.GOARCH); err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, "Download completed")

	case "help", "--help", "-h":
		help()

	default:
		return fmt.Errorf("unknow command `%s` provided. use `%s help` for usage", os.Args[1], os.Args[0])
	}

	return nil
}

// isValidFlagValue checks whether a passed flag value is empty or matches X or X.Y or X.Y.Z or X.Y.Z~rcN pattern.
func isValidFlagValue(value string) bool {
	if value == "" {
		return true
	}

	if validReleaseVersionRegex.MatchString(value) {
		return true
	}
	return false
}
