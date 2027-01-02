package main

import "strconv"

func validMediaSettings(c Config) bool {
	if v := c["background_dim"]; v != "" {
		if n, err := strconv.Atoi(v); err != nil || n < 0 || n > 100 || strconv.Itoa(n) != v {
			return false
		}
	}
	return c["background_color"] == "" || hexRE.MatchString(c["background_color"])
}
