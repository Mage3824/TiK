package labs

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Node struct {
	Index    string
	Symbol   string
	Weight   float64
	Children []*Node
	Parent   *Node
	IsDummy  bool
}

func StartLab6() {
	reader := bufio.NewReader(os.Stdin)

	weights := readInputs(reader)
	alphabetSize := readAlphabetSize(reader)

	tree := createTree(weights)
	root := buildTree(tree, alphabetSize)

	//fmt.Println("Дерево:")
	//printTree(root, 0)

	codes := buildCodeArray(root, len(weights))
	fmt.Println("Коды:")
	printCodeArray(codes)

	fmt.Printf("Средняя длина: %.2f\n", averageCodeLength(weights, codes))
	fmt.Println(math.Pow(float64(alphabetSize), float64(len(weights))) > averageCodeLength(weights, codes))
}

func averageCodeLength(weights []float64, codes []string) float64 {
	result := 0.0
	for i := 0; i < len(codes) && i < len(weights); i++ {
		result += float64(len(codes[i])) * weights[i]
	}
	return math.Round(result*100) / 100
}

func buildTree(tree []*Node, alphabetSize int) *Node {
	if len(tree) == 0 {
		return nil
	}
	if len(tree) == 1 {
		return tree[0]
	}

	tree = sortNodesByWeight(tree)
	tree = padWithDummyNodes(tree, alphabetSize)

	for len(tree) > 1 {
		childCount := min(alphabetSize, len(tree))
		children := make([]*Node, childCount)
		copy(children, tree[:childCount])
		tree = tree[childCount:]

		newNode := &Node{
			Weight:   0,
			Children: make([]*Node, 0, childCount),
		}

		for i, child := range children {
			child.Symbol = alphabetDigit(childCount - 1 - i)
			child.Parent = newNode
			newNode.Weight += child.Weight
			newNode.Children = append(newNode.Children, child)
		}

		tree = insertNodeByWeight(tree, newNode)
	}

	return tree[0]
}

func padWithDummyNodes(nodes []*Node, alphabetSize int) []*Node {
	if alphabetSize <= 1 {
		return nodes
	}

	remainder := (len(nodes) - 1) % (alphabetSize - 1)
	if remainder == 0 {
		return nodes
	}

	toAdd := (alphabetSize - 1) - remainder
	for i := 0; i < toAdd; i++ {
		nodes = insertNodeByWeight(nodes, &Node{
			Weight:  0,
			IsDummy: true,
		})
	}

	return nodes
}

func insertNodeByWeight(nodes []*Node, newNode *Node) []*Node {
	insertAt := len(nodes)
	for i, node := range nodes {
		if newNode.Weight <= node.Weight {
			insertAt = i
			break
		}
	}

	nodes = append(nodes, nil)
	copy(nodes[insertAt+1:], nodes[insertAt:])
	nodes[insertAt] = newNode
	return nodes
}

func sortNodesByWeight(nodes []*Node) []*Node {
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Weight < nodes[j].Weight
	})
	return nodes
}

func readInputs(reader *bufio.Reader) []float64 {
	result := make([]float64, 0)

	fmt.Println("Введите вероятности (exit - выход):")

	for i := 1; ; i++ {
		fmt.Printf("A%d: ", i)
		value, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		value = strings.TrimSpace(value)
		switch value {
		case "":
			continue
		case "exit":
			return result
		default:
			value = strings.ReplaceAll(value, ",", ".")
			x, err := strconv.ParseFloat(value, 64)
			if err != nil {
				fmt.Println("Некорректное число, попробуйте ещё раз")
				i--
				continue
			}
			result = append(result, x)
		}
	}

	return result
}

func readAlphabetSize(reader *bufio.Reader) int {
	for {
		fmt.Print("Введите количество символов выходного алфавита: ")
		value, err := reader.ReadString('\n')
		if err != nil {
			return 2
		}

		value = strings.TrimSpace(value)
		n, err := strconv.Atoi(value)
		if err == nil && n >= 2 && n <= 36 {
			return n
		}

		fmt.Println("Нужно ввести целое число от 2 до 36")
	}
}

func createTree(inputs []float64) []*Node {
	result := make([]*Node, 0, len(inputs))
	for i, x := range inputs {
		result = append(result, &Node{
			Index:    fmt.Sprintf("a%d", i+1),
			Weight:   x,
			Children: nil,
		})
	}
	return result
}

func buildCodeArray(root *Node, count int) []string {
	result := make([]string, count)
	leaves := make([]*Node, 0, count)

	var collectLeaves func(node *Node)
	collectLeaves = func(node *Node) {
		if node == nil {
			return
		}
		if len(node.Children) == 0 {
			if node.Index != "" && !node.IsDummy {
				leaves = append(leaves, node)
			}
			return
		}

		for _, child := range node.Children {
			collectLeaves(child)
		}
	}

	collectLeaves(root)

	for _, leaf := range leaves {
		n, err := strconv.Atoi(strings.TrimPrefix(leaf.Index, "a"))
		if err != nil || n <= 0 || n > count {
			continue
		}

		code := make([]string, 0)
		for node := leaf; node != nil && node.Parent != nil; node = node.Parent {
			code = append(code, node.Symbol)
		}
		reverseStrings(code)
		result[n-1] = strings.Join(code, "")
	}

	return result
}

func reverseStrings(values []string) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func printCodeArray(codes []string) {
	for i, code := range codes {
		fmt.Printf("a%d = %s\n", i+1, code)
	}
}

func printTree(node *Node, level int) {
	if node == nil {
		return
	}

	for i := len(node.Children) - 1; i >= 0; i-- {
		printTree(node.Children[i], level+1)
	}

	for i := 0; i < level; i++ {
		fmt.Print("    ")
	}

	label := "root"
	if node.Symbol != "" {
		label = node.Symbol
	}

	switch {
	case node.IsDummy:
		fmt.Printf("%s [dummy] %.2f\n", label, node.Weight)
	case node.Index != "":
		fmt.Printf("%s [%s] %.2f\n", label, node.Index, node.Weight)
	default:
		fmt.Printf("%s %.2f\n", label, node.Weight)
	}
}

func alphabetDigit(i int) string {
	const digits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if i >= 0 && i < len(digits) {
		return string(digits[i])
	}
	return strconv.Itoa(i)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
