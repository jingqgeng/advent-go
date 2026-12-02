
package aoc

import (
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"
    "strconv"
    "strings"
    "time"
)

// Input returns the puzzle input, downloading it
// only if the local cache does not exist.
func Input(year, day int) (string, error) {
    if year < 2015 || day < 1 || day > 25 {
        return "", fmt.Errorf("invalid puzzle: %d/%d", year, day)
    }

    path := fmt.Sprintf(
        "%d/day%02d/input.txt", year, day,
    )

    // Try local cache first.
    data, err := os.ReadFile(path)
    if err == nil {
        return string(data), nil
    }
    if !os.IsNotExist(err) {
        return "", err
    }

    session := os.Getenv("AOC_SESSION")
    if session == "" {
        return "", fmt.Errorf("AOC_SESSION is not set")
    }

    url := fmt.Sprintf(
        "https://adventofcode.com/%d/day/%d/input",
        year, day,
    )

    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return "", err
    }

    req.AddCookie(&http.Cookie{
        Name:  "session",
        Value: session,
    })
    req.Header.Set("User-Agent",
        "personal-advent-go-learning/1.0",
    )

    client := &http.Client{
        Timeout: 15 * time.Second,
    }

    resp, err := client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf(
            "input download failed: HTTP %d",
            resp.StatusCode,
        )
    }

    data, err = io.ReadAll(
        io.LimitReader(resp.Body, 10<<20),
    )
    if err != nil {
        return "", err
    }

    if err := os.MkdirAll(
        filepath.Dir(path), 0755,
    ); err != nil {
        return "", err
    }

    if err := os.WriteFile(path, data, 0600); err != nil {
        return "", err
    }

    return string(data), nil
}

// Lines splits input into lines.
func Lines(input string) []string {
    input = strings.TrimSpace(input)
    if input == "" {
        return []string{}
    }
    return strings.Split(input, "\n")
}

// Ints parses one integer per line.
func Ints(input string) ([]int, error) {
    nums := []int{}

    for _, line := range Lines(input) {
        n, err := strconv.Atoi(strings.TrimSpace(line))
        if err != nil {
            return nil, fmt.Errorf(
                "invalid integer %q: %w", line, err,
            )
        }
        nums = append(nums, n)
    }

    return nums, nil
}
