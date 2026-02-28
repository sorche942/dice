package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

type token struct {
	sign   int
	isDice bool
	count  int
	sides  int
	value  int
}

type evaluatedToken struct {
	sign  int
	label string
	rolls []int
	value int
}

func main() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Dice CLI")
	fmt.Println("Enter dice expressions like d20, 2d10, 2d20+d6+3, or type help/quit.")

	for {
		fmt.Print("dice> ")
		if !scanner.Scan() {
			fmt.Println()
			return
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		switch strings.ToLower(line) {
		case "quit", "exit":
			return
		case "help":
			printHelp()
			continue
		}

		tokens, err := parseExpression(line)
		if err != nil {
			fmt.Printf("error: %v\n", err)
			continue
		}

		evaluated, total := evaluate(tokens, rng)
		fmt.Println(formatEvaluated(evaluated, total))
	}
}

func printHelp() {
	fmt.Println("Supported format:")
	fmt.Println("  - Dice: d20, 2d6, 10d4")
	fmt.Println("  - Modifiers: +3, -2")
	fmt.Println("  - Expressions: 2d20+d6+3, d8-1, 1d10+2d4-5")
	fmt.Println("Commands: help, quit, exit")
}

func parseExpression(input string) ([]token, error) {
	s := strings.ReplaceAll(strings.TrimSpace(input), " ", "")
	if s == "" {
		return nil, fmt.Errorf("empty expression")
	}

	var tokens []token
	i := 0
	n := len(s)

	for i < n {
		sign := 1
		if s[i] == '+' {
			i++
		} else if s[i] == '-' {
			sign = -1
			i++
		}

		if i >= n {
			return nil, fmt.Errorf("incomplete expression")
		}

		start := i
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		numberPart := s[start:i]

		if i < n && (s[i] == 'd' || s[i] == 'D') {
			i++
			count := 1
			if numberPart != "" {
				v, err := strconv.Atoi(numberPart)
				if err != nil || v <= 0 {
					return nil, fmt.Errorf("invalid dice count: %q", numberPart)
				}
				count = v
			}

			sidesStart := i
			for i < n && s[i] >= '0' && s[i] <= '9' {
				i++
			}
			if sidesStart == i {
				return nil, fmt.Errorf("missing sides after d")
			}

			sides, err := strconv.Atoi(s[sidesStart:i])
			if err != nil || sides <= 0 {
				return nil, fmt.Errorf("invalid dice sides: %q", s[sidesStart:i])
			}

			tokens = append(tokens, token{sign: sign, isDice: true, count: count, sides: sides})
			continue
		}

		if numberPart == "" {
			return nil, fmt.Errorf("expected dice term or integer at position %d", i+1)
		}

		value, err := strconv.Atoi(numberPart)
		if err != nil {
			return nil, fmt.Errorf("invalid number: %q", numberPart)
		}

		tokens = append(tokens, token{sign: sign, value: value})
	}

	if len(tokens) == 0 {
		return nil, fmt.Errorf("empty expression")
	}

	return tokens, nil
}

func evaluate(tokens []token, rng *rand.Rand) ([]evaluatedToken, int) {
	evaluated := make([]evaluatedToken, 0, len(tokens))
	total := 0

	for _, t := range tokens {
		if t.isDice {
			rolls := make([]int, t.count)
			sum := 0
			for i := 0; i < t.count; i++ {
				r := rng.Intn(t.sides) + 1
				rolls[i] = r
				sum += r
			}
			label := fmt.Sprintf("%dd%d", t.count, t.sides)
			if t.count == 1 {
				label = fmt.Sprintf("d%d", t.sides)
			}
			evaluated = append(evaluated, evaluatedToken{sign: t.sign, label: label, rolls: rolls, value: sum})
			total += t.sign * sum
			continue
		}

		label := strconv.Itoa(t.value)
		evaluated = append(evaluated, evaluatedToken{sign: t.sign, label: label, value: t.value})
		total += t.sign * t.value
	}

	return evaluated, total
}

func formatEvaluated(tokens []evaluatedToken, total int) string {
	var b strings.Builder

	for i, t := range tokens {
		if i > 0 {
			if t.sign >= 0 {
				b.WriteString(" + ")
			} else {
				b.WriteString(" - ")
			}
		} else if t.sign < 0 {
			b.WriteString("-")
		}

		if len(t.rolls) > 0 {
			b.WriteString(t.label)
			b.WriteString("[")
			for i, r := range t.rolls {
				if i > 0 {
					b.WriteString(",")
				}
				b.WriteString(strconv.Itoa(r))
			}
			b.WriteString("]")
		} else {
			b.WriteString(t.label)
		}
	}

	b.WriteString(" = ")
	b.WriteString(strconv.Itoa(total))
	return b.String()
}
