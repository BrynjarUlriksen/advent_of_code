package helpers

import (
	"bufio"
	"math"
	"os"
	"strconv"
	"strings"
)

func ReadFileReturnLines(filename string) []string {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}
	return lines
}

func StringLineToNumberArray(line, separator string) []int {
	var numbers []int
	parts := strings.Split(line, separator)
	for _, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, number)
	}
	return numbers
}

func IntArrayToString(numbers []int) string {
	var strNumbers []string
	for _, number := range numbers {
		strNumbers = append(strNumbers, strconv.Itoa(number))
	}
	return strings.Join(strNumbers, "")
}

type Point2D struct {
	X int
	Y int
}

func (p Point2D) String() string {
	return "(" + strconv.Itoa(p.X) + ", " + strconv.Itoa(p.Y) + ")"
}

func (p Point2D) EuclideanDistance(otherPoint Point2D) float64 {

	dx := float64(otherPoint.X - p.X)
	dy := float64(otherPoint.Y - p.Y)
	distance := (dx * dx) + (dy * dy)
	squaredDistance := math.Sqrt(distance)
	return squaredDistance
}

type Point3D struct {
	X int
	Y int
	Z int
}

func ReadFileReturnMap(filename string) (maps map[Point2D]string, x int, y int) {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	resultMap := make(map[Point2D]string)
	y = 0
	x = 0
	for scanner.Scan() {
		line := scanner.Text()
		splitted := strings.Split(line, "")
		x = len(splitted)
		for x, char := range splitted {
			point := Point2D{X: x, Y: y}
			resultMap[point] = char
		}
		y++
	}
	return resultMap, x, y
}
func PrintBoolMap(m map[Point2D]bool) {
	if len(m) == 0 {
		return
	}
	// find bounds
	minX, maxX := 0, 0
	minY, maxY := 0, 0
	for point := range m {
		if point.X < minX {
			minX = point.X
		}
		if point.X > maxX {
			maxX = point.X
		}
		if point.Y < minY {
			minY = point.Y
		}
		if point.Y > maxY {
			maxY = point.Y
		}
	}
	// print map
	for y := minY; y <= maxY; y++ {
		var line strings.Builder
		for x := minX; x <= maxX; x++ {
			point := Point2D{X: x, Y: y}
			val, exists := m[point]
			if exists && val {
				line.WriteString("#")
			} else {
				line.WriteString(".")
			}
		}
		println(line.String())
	}
}

func PrintMap(m map[Point2D]string) {
	if len(m) == 0 {
		return
	}
	// find bounds
	minX, maxX := 0, 0
	minY, maxY := 0, 0
	for point := range m {
		if point.X < minX {
			minX = point.X
		}
		if point.X > maxX {
			maxX = point.X
		}
		if point.Y < minY {
			minY = point.Y
		}
		if point.Y > maxY {
			maxY = point.Y
		}
	}
	// print map
	for y := minY; y <= maxY; y++ {
		var line strings.Builder
		for x := minX; x <= maxX; x++ {
			point := Point2D{X: x, Y: y}
			char, exists := m[point]
			if exists {
				line.WriteString(char)
			} else {
				line.WriteString(" ")
			}
		}
		println(line.String())
	}
}

func FindPositionInMap(m map[Point2D]string, target string) Point2D {
	for point, char := range m {
		if char == target {
			return point
		}
	}
	return Point2D{X: -1, Y: -1} // not found
}

func ParseDataToPoints(data []string, dimension string) any {
	switch dimension {
	case "2D":
		var points2D []Point2D
		for _, line := range data {
			coords := StringLineToNumberArray(line, ",")
			point := Point2D{
				X: coords[0],
				Y: coords[1],
			}
			points2D = append(points2D, point)
		}
		return points2D
	case "3D":
		var points3D []Point3D
		for _, line := range data {
			coords := StringLineToNumberArray(line, ",")
			point := Point3D{
				X: coords[0],
				Y: coords[1],
				Z: coords[2],
			}
			points3D = append(points3D, point)
		}
		return points3D
	default:
		panic("Unsupported dimension")
	}
}

func (n *Node) PrintGraphFromNode() {
	for _, child := range n.Children {
		println(n.Value + " -> " + child.Value)
		child.PrintGraphFromNode()
	}
}

type Node struct {
	Value    string
	Children []*Node
	Parents  []*Node
	Depth    int
}

func CreateMapFromLines(lines []string) (map[Point2D]string, int, int) {
	resultMap := make(map[Point2D]string)
	y := 0
	x := 0
	for _, line := range lines {
		splitted := strings.Split(line, "")
		x = len(splitted)
		for x, char := range splitted {
			point := Point2D{X: x, Y: y}
			resultMap[point] = char
		}
		y++
	}
	return resultMap, x, y
}

func SortSlice[T any](slice []T, less func(a, b T) bool) []T {
	n := len(slice)
	for i := 0; i < n; i++ {
		for j := 0; j < n-i-1; j++ {
			if !less(slice[j], slice[j+1]) {
				slice[j], slice[j+1] = slice[j+1], slice[j]
			}
		}
	}
	return slice
}
