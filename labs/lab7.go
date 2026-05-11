package labs

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Nodes struct {
	Index      int
	Bits       []int
	FinalIndex int
}

func StartLab7() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("1. Исходная битовая")
	fmt.Println("2. С ошибкой")

	fmt.Print("Выбор: ")

	input, _ := reader.ReadString('\n')

	input = strings.TrimSpace(input)

	number, _ := strconv.Atoi(input)

	switch number {
	case 1:
		rightCode()
	case 2:
		leftCode()
	default:
		fmt.Println("Error")
	}
}

func leftCode() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Нули и единицы: ")

	input, _ := reader.ReadString('\n')

	input = strings.TrimSpace(input)
	numbers := make([]int, utf8.RuneCountInString(input))
	i := 0
	for _, v := range input {
		number, _ := strconv.Atoi(string(v))
		numbers[i] = number
		i++
	}

	fmt.Println(numbers)

	array := createArrayPart2(len(numbers), numbers)

	fmt.Println(array)

	findError(array, numbers)
}

func findError(array []Nodes, numbers []int) {
	belowNumber := make([]int, len(array[0].Bits))

	for _, x := range array {
		if x.FinalIndex == 1 {
			belowNumber = plusBinary(belowNumber, x.Bits)
		}
	}

	twoY := []int{}
	for i := 0; ; i++ {
		temp := int(math.Pow(2, float64(i)))
		if temp < len(numbers) {
			twoY = append(twoY, temp)
		} else {
			break
		}
	}

	if compareBits(belowNumber, []int{0, 0, 0}) {
		fmt.Println("Ошибок нет или их много")
	} else {
		number := findNumber(belowNumber, array)
		fmt.Println(number)
		for i := 0; i < len(array); i++ {
			if array[i].Index == number {
				if array[i].FinalIndex == 0 {
					array[i].FinalIndex = 1
				} else {
					array[i].FinalIndex = 0
				}
			}
		}
		printOriginalCode(array, twoY)
	}

}

func printOriginalCode(array []Nodes, twoY []int) {
	show := []string{}
	for _, v := range array {
		if !slices.Contains(twoY, v.Index) {
			show = append(show, strconv.Itoa(v.FinalIndex))
		}
	}
	fmt.Println(strings.Join(show, ""))
}

func findNumber(bits []int, array []Nodes) int {
	for _, v := range array {
		if compareBits(bits, v.Bits) {
			return v.Index
		}
	}
	return -1
}

func compareBits(one []int, two []int) bool {
	for i := 0; i < len(one); i++ {
		if one[i] != two[i] {
			return false
		}
	}
	return true
}

func createArrayPart2(k int, numbers []int) []Nodes {
	twoY := []int{}
	for i := 0; ; i++ {
		temp := int(math.Pow(2, float64(i)))
		if temp < len(numbers) {
			twoY = append(twoY, temp)
		} else {
			break
		}
	}
	result := []Nodes{}
	count := 0
	for i := 1; i <= k; i++ {
		finalIndex := numbers[count]
		count++
		number := Nodes{
			Index:      i,
			Bits:       toBinaryFixedSize(i, len(twoY)),
			FinalIndex: finalIndex,
		}
		result = append(result, number)
	}
	return result
}

func rightCode() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Нули и единицы: ")

	input, _ := reader.ReadString('\n')

	input = strings.TrimSpace(input)
	numbers := make([]int, utf8.RuneCountInString(input))
	i := 0
	for _, v := range input {
		number, _ := strconv.Atoi(string(v))
		numbers[i] = number
		i++
	}

	fmt.Println(numbers)

	k := findK(len(numbers))

	twoY := create2yArray(k)

	array := createArray(len(numbers)+k, numbers, twoY)

	findedTwoArray := findTwoY(array)

	fmt.Println(findedTwoArray)

	number := printNumber(findedTwoArray)

	_ = number
}

func printNumber(array []Nodes) []int {
	show := []string{}
	result := []int{}
	for _, v := range array {
		show = append(show, strconv.Itoa(v.FinalIndex))
		result = append(result, v.FinalIndex)
	}
	fmt.Println(strings.Join(show, ""))
	return result
}

func findK(m int) int {
	for k := 1; ; k++ {
		target := int(math.Pow(2, float64(k)))
		if target > m+k+1 || target == m+k+1 {
			return k
		}
	}
}

func createArray(k int, numbers []int, twoY []int) []Nodes {
	result := []Nodes{}
	count := 0
	for i := 1; i <= k; i++ {
		finalIndex := -1
		if !slices.Contains(twoY, i) {
			finalIndex = numbers[count]
			count++
		}
		number := Nodes{
			Index:      i,
			Bits:       toBinaryFixedSize(i, k-len(numbers)),
			FinalIndex: finalIndex,
		}
		result = append(result, number)
	}

	return result
}

func findTwoY(array []Nodes) []Nodes {
	result := array

	belowNumber := make([]int, len(array[0].Bits))

	for _, x := range array {
		if x.FinalIndex == 1 {
			belowNumber = plusBinary(belowNumber, x.Bits)
		}
	}

	slices.Reverse(belowNumber)

	count := 0

	for i := 0; i < len(result); i++ {
		if result[i].FinalIndex == -1 {
			result[i].FinalIndex = belowNumber[count]
			count++
		}
	}
	return result
}

func plusBinary(below []int, upper []int) []int {
	result := make([]int, len(upper))
	for i := 0; i < len(upper); i++ {
		result[i] = (below[i] + upper[i]) % 2
	}
	return result
}

func create2yArray(k int) []int {
	result := []int{}
	for i := 0; i < k; i++ {
		result = append(result, int(math.Pow(2, float64(i))))
	}
	return result
}

func toBinaryFixedSize(number, size int) []int {
	if size <= 0 {
		return []int{}
	}

	bits := make([]int, size)
	for i := size - 1; i >= 0; i-- {
		bits[i] = number % 2
		number /= 2
	}

	return bits
}
