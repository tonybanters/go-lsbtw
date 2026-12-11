package main

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

var (
	userCache  = make(map[string]*user.User)
	groupCache = make(map[string]*user.Group)
)

func main() {
	path := "."
	show_all, long_format := false, false

	for _, arg := range os.Args[1:] {
		if !strings.HasPrefix(arg, "-") {
			path = arg
			continue
		}
		// -l, -la, -a
		for _, char := range arg[1:] {
			switch char {
			case 'a':
				show_all = true
			case 'l':
				long_format = true
			default:
				fmt.Fprintf(os.Stderr, "usage: %s [-al] [path]\n", os.Args[0])
				os.Exit(1)
			}
		}
	}

	entries, error := os.ReadDir(path)
	if error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	var names []string
	if show_all {
		names = append(names, ".", "..")
	}

	for _, entry := range entries {
		if !show_all && strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		names = append(names, entry.Name())
	}

	for _, name := range names {
		if long_format {
			print_long(path, name)
		} else {
			fmt.Println(name)
		}
	}
}

func mode_string(mode uint32) string {
	var s [10]byte
	switch mode & syscall.S_IFMT {
	case syscall.S_IFDIR:
		s[0] = 'd'
	case syscall.S_IFLNK:
		s[0] = 'l'
	case syscall.S_IFCHR:
		s[0] = 'c'
	case syscall.S_IFBLK:
		s[0] = 'b'
	case syscall.S_IFIFO:
		s[0] = 'p'
	case syscall.S_IFSOCK:
		s[0] = 's'
	default:
		s[0] = '-'
	}
	return string(s[:1]) + os.FileMode(mode).Perm().String()[1:]
}

func lookupUser(uid int) string {
	key := strconv.Itoa(uid)
	if u, ok := userCache[key]; ok {
		return u.Username
	}
	u, err := user.LookupId(key)
	if err != nil {
		return "?"
	}
	userCache[key] = u
	return u.Username
}

func lookupGroup(gid int) string {
	key := strconv.Itoa(gid)
	if g, ok := groupCache[key]; ok {
		return g.Name
	}
	g, err := user.LookupGroupId(key)
	if err != nil {
		return "?"
	}
	groupCache[key] = g
	return g.Name
}

func print_long(dir, name string) {
	file_info, error := os.Lstat(filepath.Join(dir, name))
	if error != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, error)
		return
	}
	file_stats := file_info.Sys().(*syscall.Stat_t)
	fmt.Printf("%s %d %s %s %d %s %s\n",
		mode_string(uint32(file_stats.Mode)),
		file_stats.Nlink,
		lookupUser(int(file_stats.Uid)),
		lookupGroup(int(file_stats.Gid)),
		file_info.Size(),
		file_info.ModTime().Format("Jan _2 15:04"),
		name,
	)
}
