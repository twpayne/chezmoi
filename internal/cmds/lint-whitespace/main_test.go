package main

import (
	"strconv"
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestLintData(t *testing.T) {
	for i, tc := range []struct {
		data           []byte
		expectedErrStr string
	}{
		{
			data:           nil,
			expectedErrStr: "",
		},
		{
			data:           []byte("package main\n"),
			expectedErrStr: "",
		},
		{
			data:           []byte("package main\r\n"),
			expectedErrStr: "::error file=main.go,line=1::CRLF line ending",
		},
		{
			data:           []byte("package main \n"),
			expectedErrStr: "::error file=main.go,line=1::trailing whitespace",
		},
		{
			data:           []byte("package main"),
			expectedErrStr: "::error file=main.go,line=1::no newline at end of file",
		},
		{
			data:           []byte("package main\n\nfunc main() {}"),
			expectedErrStr: "::error file=main.go,line=3::no newline at end of file",
		},
		{
			data: []byte("package main \n\r\nfunc main() {}"),
			expectedErrStr: "::error file=main.go,line=1::trailing whitespace\n" +
				"::error file=main.go,line=2::CRLF line ending\n" +
				"::error file=main.go,line=3::no newline at end of file",
		},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			actualErr := lintData("main.go", tc.data)
			if tc.expectedErrStr == "" {
				assert.NoError(t, actualErr)
			} else {
				assert.EqualError(t, actualErr, tc.expectedErrStr)
			}
		})
	}
}
