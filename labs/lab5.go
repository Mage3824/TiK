package labs

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

const star = "*"

type Edge struct {
	From  string
	To    string
	Label []string
}

type Graph struct {
	Vertices  []string
	Edges     []Edge
	Adjacency map[string][]Edge
}

func StartLab5() {
	codeWords := readCodeWords()
	graph := buildGraph(codeWords)

	cycle, ok := findCycleThroughStar(graph)
	if ok {
		fmt.Println("Цикл:")
		for _, edge := range cycle {
			fmt.Printf("%s -> %s : %s\n", edge.From, edge.To, formatLabel(edge.Label))
		}
	} else {
		fmt.Println("Цикла нету")
	}
}

func readCodeWords() []string {
	reader := bufio.NewReader(os.Stdin)
	result := make([]string, 0)

	fmt.Println("Значения (exit - выход):")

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
			result = append(result, value)
		}
	}

	return result
}

func buildGraph(codeWords []string) Graph {
	vertices := buildVertices(codeWords)
	edges := buildEdges(vertices, codeWords)

	return Graph{
		Vertices:  vertices,
		Edges:     edges,
		Adjacency: buildAdjacency(vertices, edges),
	}
}

func buildVertices(codeWords []string) []string {
	vertices := []string{star}
	suffixSet := make(map[string]struct{})

	for _, word := range codeWords {
		for _, suffix := range properSuffixes(word) {
			suffixSet[suffix] = struct{}{}
		}
	}

	for _, word := range codeWords {
		for _, prefix := range properPrefixes(word) {
			if _, ok := suffixSet[prefix]; !ok {
				continue
			}
			if !slices.Contains(vertices, prefix) {
				vertices = append(vertices, prefix)
			}
		}
	}

	return vertices
}

func buildEdges(vertices, codeWords []string) []Edge {
	edges := make([]Edge, 0)

	for _, from := range vertices {
		for _, to := range vertices {
			pairEdges := findEdgesBetweenVertices(from, to, codeWords)
			for _, edge := range pairEdges {
				if !containsEdge(edges, edge) {
					edges = append(edges, edge)
				}
			}
		}
	}

	return edges
}

func findEdgesBetweenVertices(from, to string, codeWords []string) []Edge {
	fromValue := vertexValue(from)
	toValue := vertexValue(to)
	edges := make([]Edge, 0)

	for _, wi := range codeWords {
		middle, ok := cutWord(wi, fromValue, toValue)
		if !ok {
			continue
		}

		for _, label := range splitIntoCodeWords(middle, codeWords) {
			if from == star && to == star && len(label) == 1 && label[0] == wi {
				continue
			}

			edge := Edge{
				From:  from,
				To:    to,
				Label: label,
			}
			if !containsEdge(edges, edge) {
				edges = append(edges, edge)
			}
		}
	}

	return edges
}

func properPrefixes(word string) []string {
	result := make([]string, 0, len(word))
	for i := 1; i < len(word); i++ {
		result = append(result, word[:i])
	}
	return result
}

func properSuffixes(word string) []string {
	result := make([]string, 0, len(word))
	for i := 1; i < len(word); i++ {
		result = append(result, word[i:])
	}
	return result
}

func vertexValue(v string) string {
	if v == star {
		return ""
	}
	return v
}

func cutWord(word, prefix, suffix string) (string, bool) {
	if !strings.HasPrefix(word, prefix) {
		return "", false
	}
	if !strings.HasSuffix(word, suffix) {
		return "", false
	}
	if len(prefix)+len(suffix) > len(word) {
		return "", false
	}

	middle := word[len(prefix) : len(word)-len(suffix)]
	if middle == "" {
		return "", false
	}

	return middle, true
}

func splitIntoCodeWords(word string, codeWords []string) [][]string {
	memo := make(map[int][][]string)

	var dfs func(int) [][]string
	dfs = func(pos int) [][]string {
		if value, ok := memo[pos]; ok {
			return value
		}
		if pos == len(word) {
			return [][]string{{}}
		}

		result := make([][]string, 0)
		for _, codeWord := range codeWords {
			if !strings.HasPrefix(word[pos:], codeWord) {
				continue
			}

			for _, suffix := range dfs(pos + len(codeWord)) {
				parts := append([]string{codeWord}, suffix...)
				result = append(result, parts)
			}
		}

		memo[pos] = result
		return result
	}

	return dfs(0)
}

func containsEdge(edges []Edge, target Edge) bool {
	for _, edge := range edges {
		if edge.From == target.From && edge.To == target.To && slices.Equal(edge.Label, target.Label) {
			return true
		}
	}
	return false
}

func formatLabel(label []string) string {
	if len(label) == 0 {
		return "[]"
	}
	return strings.Join(label, " ")
}

func buildAdjacency(vertices []string, edges []Edge) map[string][]Edge {
	adj := make(map[string][]Edge, len(vertices))
	for _, vertex := range vertices {
		adj[vertex] = make([]Edge, 0)
	}
	for _, edge := range edges {
		adj[edge.From] = append(adj[edge.From], edge)
	}
	return adj
}

func findCycleThroughStar(graph Graph) ([]Edge, bool) {
	visited := make(map[string]bool, len(graph.Vertices))

	for _, startEdge := range graph.Adjacency[star] {
		path := []Edge{startEdge}
		if startEdge.To == star {
			return path, true
		}

		visited[star] = true
		if cycle, ok := dfsCycle(graph.Adjacency, startEdge.To, visited, path); ok {
			return cycle, true
		}
		visited[star] = false
	}

	return nil, false
}

func dfsCycle(adjacency map[string][]Edge, vertex string, visited map[string]bool, path []Edge) ([]Edge, bool) {
	visited[vertex] = true
	defer func() {
		visited[vertex] = false
	}()

	for _, edge := range adjacency[vertex] {
		if edge.To == star {
			return append(append([]Edge(nil), path...), edge), true
		}
		if visited[edge.To] {
			continue
		}

		nextPath := append(path, edge)
		if cycle, ok := dfsCycle(adjacency, edge.To, visited, nextPath); ok {
			return cycle, true
		}
	}

	return nil, false
}
