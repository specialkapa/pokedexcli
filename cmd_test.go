package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"pokedexcli/internal/pokeapi"
)

func captureOutput(f func(c *config) error, c *config) (string, error) {
	originalStdout := os.Stdout
	reader, writer, _ := os.Pipe()
	os.Stdout = writer

	if err := f(c); err != nil {
		return "", err
	}

	_ = writer.Close()
	os.Stdout = originalStdout

	var buffer bytes.Buffer
	_, _ = io.Copy(&buffer, reader)

	return buffer.String(), nil
}

func TestGetPaginationQuery(t *testing.T) {
	pokeClient := pokeapi.NewClient(httpClientTimeout, cacheInterval)
	testCases := []struct {
		wantErr   error
		backwards bool
		wantQuery string
		name      string
		c         *config
	}{
		{
			nil,
			false,
			"?offset=0&limit=20",
			"1st map call",
			&config{pokeClient, "", ""},
		},
		{
			nil,
			false,
			"?offset=20&limit=20",
			"2nd map call",
			&config{
				pokeClient,
				"https://pokeapi.co/api/v2/location-area/?offset=20&limit=20",
				"https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
			},
		},
		{
			nil,
			true,
			"?offset=20&limit=20",
			"backwards map call",
			&config{
				pokeClient,
				"https://pokeapi.co/api/v2/location-area/?offset=40&limit=20",
				"https://pokeapi.co/api/v2/location-area/?offset=20&limit=20",
			},
		},
		{
			fmt.Errorf("hold your mudscales, still on page 1, nothing to see before that"),
			true,
			"",
			"no more previous pages",
			&config{pokeClient, "", ""},
		},
		{
			fmt.Errorf("no more location areas to display"),
			false,
			"",
			"no more next pages",
			&config{pokeClient, "", "https://pokeapi.co/api/v2/location-area/?offset=1221&limit=20"},
		},
	}

	for _, testCase := range testCases {
		gotQuery, gotErr := testCase.c.getPaginationQuery(testCase.backwards)
		gotMsg := ""
		if gotErr != nil {
			gotMsg = gotErr.Error()
		}
		wantMsg := ""
		if testCase.wantErr != nil {
			wantMsg = testCase.wantErr.Error()
		}
		if gotMsg != wantMsg {
			t.Errorf("error mismatch: got %q, want %q", gotMsg, wantMsg)
		}
		if gotQuery != testCase.wantQuery {
			t.Errorf("test case '%s', expected query '%s', got '%s'", testCase.name, testCase.wantQuery, gotQuery)
		}
	}
}

func TestCmdHelp(t *testing.T) {
	c := &config{}
	text, err := captureOutput(cmdHelp, c)
	text = strings.TrimSpace(text)
	if err != nil {
		t.Error(err)
	}
	cmds := getCmds()
	lines := strings.Split(text, "\n")

	gotLineCount := len(lines)
	wantLineCount := len(cmds) + 3
	if gotLineCount != wantLineCount {
		t.Errorf(
			"expected gotLineCount = wantLineCount; got gotLineCount: %d, wantLineCount: %d",
			gotLineCount,
			wantLineCount,
		)
	}

	if lines[0] != "Welcome to the Pokedex!" {
		t.Errorf("first line expected to be 'Welcome to the Pokedex!', got %s", lines[0])
	}

	if lines[1] != "Usage:" {
		t.Errorf("second line expected to be 'Usage!', got %s", lines[0])
	}

	for _, cmd := range cmds {
		substr := cmd.name + ": " + cmd.description
		if !strings.Contains(text, substr) {
			t.Errorf("'%s' not in %s", substr, text)
		}
	}
}
