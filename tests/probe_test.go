package main

import "testing"

func TestValidPackageInventory(t *testing.T) {
	const exact = "P:ca-certificates\nV:1\n\nP:ca-certificates-bundle\n\nP:tzdata\n"
	cases := []struct {
		name, input string
		want        bool
	}{
		{"exact", exact, true},
		{"unordered", "P:tzdata\nP:ca-certificates-bundle\nP:ca-certificates", true},
		{"crlf", "P:ca-certificates\r\nP:tzdata\r\nP:ca-certificates-bundle\r\n", true},
		{"three duplicates", "P:ca-certificates\nP:ca-certificates\nP:ca-certificates\n", false},
		{"duplicate and missing", "P:ca-certificates\nP:tzdata\nP:tzdata\n", false},
		{"extra duplicate", exact + "P:tzdata\n", false},
		{"extra unknown", exact + "P:busybox\n", false},
		{"missing", "P:ca-certificates\nP:tzdata\n", false},
		{"empty package", exact + "P:\n", false},
		{"malformed package", "P:ca-certificates\nP:ca-certificates-bundle\nP:tzdata-custom\n", false},
		{"package in another field", "P:ca-certificates\nP:tzdata\nD:P:ca-certificates-bundle\n", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := validPackageInventory(tc.input); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestValidAlpineIdentity(t *testing.T) {
	cases := []struct {
		name, input string
		want        bool
	}{
		{"bare", "NAME=Alpine\nID=alpine\n", true},
		{"double quoted", "ID=\"alpine\"\n", true},
		{"single quoted", "ID='alpine'\n", true},
		{"crlf", "ID=alpine\r\n", true},
		{"no newline", "ID=alpine", true},
		{"suffix false positive", "ID=alpine-custom\n", false},
		{"other field false positive", "ID=other\nBUILD_ID=alpine\n", false},
		{"missing ID", "BUILD_ID=alpine\n", false},
		{"comment", "#ID=alpine\n", false},
		{"quoted suffix", "ID=\"alpine-custom\"\n", false},
		{"mismatched quote", "ID=\"alpine'\n", false},
		{"unclosed quote", "ID=\"alpine\n", false},
		{"duplicate ID", "ID=alpine\nID=alpine\n", false},
		{"conflicting ID", "ID=alpine\nID=other\n", false},
		{"garbage after quote", "ID='alpine'other\n", false},
		{"lowercase key", "id=alpine\n", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := validAlpineIdentity(tc.input); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
