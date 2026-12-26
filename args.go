package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// What a command was given, once its flags are told from its arguments.
type ctx struct {
	args  []string
	flags map[string]string
	usage string
	api   *client
}

// A mistake in how the command was typed. kodo answers it with the usage line.
type usageError string

func (e usageError) Error() string { return string(e) }

func contains(list []string, name string) bool {
	for _, item := range list {
		if item == name {
			return true
		}
	}
	return false
}

// parse tells flags from arguments. A flag in bools takes no value, one in
// values takes the next argument or what follows its "=".
func parse(args []string, bools []string, values []string) (*ctx, error) {
	c := &ctx{flags: map[string]string{}}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			c.args = append(c.args, args[i+1:]...)
			break
		}
		if arg == "-y" {
			arg = "--yes"
		}
		if arg == "-f" {
			arg = "--follow"
		}
		if arg == "-h" {
			arg = "--help"
		}
		if !strings.HasPrefix(arg, "--") {
			c.args = append(c.args, arg)
			continue
		}
		name := strings.TrimPrefix(arg, "--")
		value := ""
		inline := false
		if at := strings.Index(name, "="); at >= 0 {
			value = name[at+1:]
			name = name[:at]
			inline = true
		}
		if contains(bools, name) {
			if inline {
				return nil, fmt.Errorf("--%s takes no value", name)
			}
			c.flags[name] = "true"
			continue
		}
		if !contains(values, name) {
			return nil, fmt.Errorf("no such flag: --%s", name)
		}
		if !inline {
			if i+1 >= len(args) {
				return nil, fmt.Errorf("--%s needs a value", name)
			}
			i++
			value = args[i]
		}
		c.flags[name] = value
	}
	return c, nil
}

func (c *ctx) has(name string) bool {
	_, ok := c.flags[name]
	return ok
}

func (c *ctx) flag(name string) string {
	return c.flags[name]
}

// need refuses the command unless it has at least this many arguments.
func (c *ctx) need(count int) error {
	if len(c.args) < count {
		return usageError("not enough arguments")
	}
	return nil
}

// exactly refuses the command unless it has this many arguments.
func (c *ctx) exactly(count int) error {
	if len(c.args) < count {
		return usageError("not enough arguments")
	}
	if len(c.args) > count {
		return usageError("too many arguments")
	}
	return nil
}

// confirm asks before something that cannot be taken back. --yes answers it.
func (c *ctx) confirm(question string) bool {
	if c.has("yes") {
		return true
	}
	fmt.Fprintf(os.Stderr, "%s [y/N] ", question)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes"
}

// limit is what --limit was given: the most a list command prints.
func (c *ctx) limit() (int, error) {
	if !c.has("limit") {
		return pageSize, nil
	}
	most, err := strconv.Atoi(c.flag("limit"))
	if err != nil || most < 1 {
		return 0, usageError("--limit is a number above zero")
	}
	return most, nil
}
