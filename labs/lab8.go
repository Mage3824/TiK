package labs

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/fatih/color"
)

var palette = []*color.Color{
	color.New(color.FgHiRed, color.Bold),
	color.New(color.FgHiBlue, color.Bold),
	color.New(color.FgHiGreen, color.Bold),
	color.New(color.FgHiMagenta, color.Bold),
	color.New(color.FgHiYellow, color.Bold),
	color.New(color.FgHiCyan, color.Bold),
	color.New(color.FgRed),
	color.New(color.FgBlue),
	color.New(color.FgGreen),
	color.New(color.FgMagenta),
	color.New(color.FgYellow),
	color.New(color.FgCyan),
	color.New(color.FgHiWhite, color.Bold),
	color.New(color.FgWhite),
	color.New(color.FgHiRed, color.Underline),
	color.New(color.FgHiBlue, color.Underline),
}

type Row struct {
	index int
	name  string
	vars  []int
	data  []int
}

func generateCombs(n, k int) [][]int {
	if k == 0 {
		return [][]int{{}}
	}
	if n < k {
		return nil
	}
	var local [][]int
	for v := k; v <= n; v++ {
		sub := generateCombs(v-1, k-1)
		for _, s := range sub {
			c := make([]int, len(s), len(s)+1)
			copy(c, s)
			c = append(c, v)
			local = append(local, c)
		}
	}
	return local
}

func StartLab8() {
	reader := bufio.NewReader(os.Stdin)

	var m int
	for {
		fmt.Print("m: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if val, err := strconv.Atoi(input); err == nil && val > 0 {
			m = val
			break
		}
		color.Red("Ошибка: m должно быть целым положительным числом.\n")
	}

	var r int
	for {
		fmt.Print("r: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if val, err := strconv.Atoi(input); err == nil && val >= 0 && val <= m {
			r = val
			break
		}
		color.Red("Ошибка: r должно быть числом в диапазоне от 0 до %d.\n", m)
	}

	n := 1 << m

	var rows []Row
	rowIndex := 0

	for deg := 0; deg <= r; deg++ {
		combs := generateCombs(m, deg)
		for _, vars := range combs {
			name := "1"
			if len(vars) > 0 {
				var sb strings.Builder
				for _, v := range vars {
					sb.WriteString(fmt.Sprintf("x%d", v))
				}
				name = sb.String()
			}

			data := make([]int, n)
			for col := 0; col < n; col++ {
				val := 1
				for _, v := range vars {
					bitShift := m - v
					bitVal := (col >> bitShift) & 1
					val &= bitVal
				}
				data[col] = val
			}

			rows = append(rows, Row{
				index: rowIndex,
				name:  name,
				vars:  vars,
				data:  data,
			})
			rowIndex++
		}
	}

	fmt.Print("\nПорождающая матрица:\n")
	fmt.Println(strings.Repeat("-", n*2+10))
	for _, row := range rows {
		fmt.Printf("%-6s | ", row.name)
		for _, val := range row.data {
			fmt.Printf("%d ", val)
		}
		fmt.Println()
	}
	fmt.Println(strings.Repeat("-", n*2+10))

	defaultRow := "1"
	if len(rows) > 1 {
		defaultRow = rows[len(rows)-1].name
	}

	fmt.Println("Введите номер строки или 'exit' для завершения.")

	for {
		fmt.Print("\nСтрока (exit): ")

		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		input = strings.TrimSpace(input)

		lowerInput := strings.ToLower(input)
		if lowerInput == "exit" {
			break
		}

		selectedRow := -1
		if input == "" {
			input = defaultRow
		}

		if idx, err := strconv.Atoi(input); err == nil && idx >= 0 && idx < len(rows) {
			selectedRow = idx
		} else {
			for i, rObj := range rows {
				if strings.EqualFold(rObj.name, input) {
					selectedRow = i
					break
				}
			}
		}

		if selectedRow == -1 {
			fmt.Println("Строка не найдена.")
			selectedRow = 0
		}

		visualizeChecksums(rows[selectedRow], m, n)
		fmt.Println(strings.Repeat("-", 40))
	}
}

func visualizeChecksums(row Row, m, n int) {
	outMask := n - 1
	for _, v := range row.vars {
		outMask &^= (1 << (m - v))
	}

	groups := make(map[int][]int)
	var groupOrder []int

	for col := 0; col < n; col++ {
		gID := col & outMask
		if _, exists := groups[gID]; !exists {
			groupOrder = append(groupOrder, gID)
		}
		groups[gID] = append(groups[gID], col)
	}

	fmt.Print("Строка в матрице: ")
	for col := 0; col < n; col++ {
		gID := col & outMask
		colorIdx := 0
		for i, id := range groupOrder {
			if id == gID {
				colorIdx = i
				break
			}
		}

		c := palette[colorIdx%len(palette)]
		c.Printf("%d", row.data[col])
		fmt.Print(" ")
	}

	fmt.Println()

	for i, gID := range groupOrder {
		c := palette[i%len(palette)]
		indices := groups[gID]

		var strIndices []string
		for _, idx := range indices {
			strIndices = append(strIndices, fmt.Sprintf("y%d", idx))
		}

		c.Printf("• S%-2d", i+1)
		fmt.Printf(": %s\n", strings.Join(strIndices, " | "))
	}
}
