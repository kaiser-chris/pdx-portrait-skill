package main

import "testing"

// A command offered to the user can be pasted as it is, quotes and spaces in
// the paths and all.
func TestCommandLine(t *testing.T) {
	for _, test := range []struct{ system, program, file, want string }{
		{"windows", `C:\My Tools\creator.exe`, `D:\o'brien.json`, `& 'C:\My Tools\creator.exe' 'D:\o''brien.json'`},
		{"linux", "/opt/creator", "/home/me/o'brien.json", `'/opt/creator' '/home/me/o'\''brien.json'`},
	} {
		if got := commandLine(test.system, test.program, test.file); got != test.want {
			t.Errorf("%s: %s, want %s", test.system, got, test.want)
		}
	}
}
