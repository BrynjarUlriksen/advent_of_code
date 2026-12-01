package main

import (
	"fmt"
	"math"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	data := helpers.ReadFileReturnLines("data.txt")
	points := parseDataTo3DPoints(data)

	fmt.Println("NumberOfPoints: ", len(points))
	TOTALLENGHT := len(points)
	for i := range points {
		points[i].calculateNeighbours(points)
	}
	clusters := []cluster{}
	maxClusterSize := 0
	lastModifiedX := -1
	secondlastModifiedX := -1
	done := false
	for {
		if done {
			break
		}
		// find minimum distance neighbor
		currentNeighborDistance := -1
		currentNeighbor := neighbor{}

		for _, point := range points {
			closestNeighbor := point.neighbors[0]
			if closestNeighbor.distance < currentNeighborDistance || currentNeighborDistance == -1 {
				currentNeighborDistance = closestNeighbor.distance
				currentNeighbor = closestNeighbor
			}

		}
		fmt.Println("pointToProcess: ", currentNeighbor.point, " with neighbor: ", *currentNeighbor.neighborTo, " at distance: ", currentNeighbor.distance)
		lastModifiedX = currentNeighbor.point.X
		secondlastModifiedX = currentNeighbor.neighborTo.X
		for i := range points {
			if points[i].neighbors[0] == currentNeighbor && points[i].neighbors[0].distance == currentNeighbor.distance {
				// remove this neighbor from the list
				points[i].neighbors = points[i].neighbors[1:]
				fmt.Println("Removing neighbor from point: ", points[i].point, " index: ", i, " newLength: ", len(points[i].neighbors))

			}
			if currentNeighbor.point.X == points[i].point.X && currentNeighbor.point.Y == points[i].point.Y && currentNeighbor.point.Z == points[i].point.Z {
				// remove this neighbor from the list
				points[i].neighbors = points[i].neighbors[1:]
				fmt.Println("Removing neighbor from point: ", points[i].point, " index: ", i, " newLength: ", len(points[i].neighbors))
			}
		}

		// is point in a cluster already?
		pointInCluster := false
		neighborInCluster := false
		var pointClusterIndex int
		var neighborClusterIndex int
		for ci, c := range clusters {
			for _, p := range c.points {
				if p == *currentNeighbor.neighborTo {
					pointInCluster = true
					pointClusterIndex = ci
				}
				if p == currentNeighbor.point {
					neighborInCluster = true
					neighborClusterIndex = ci
				}
			}
		}
		if !pointInCluster && !neighborInCluster {
			// create new cluster
			newCluster := cluster{
				points: []helpers.Point3D{*currentNeighbor.neighborTo, currentNeighbor.point},
			}
			maxClusterSize += 1
			clusters = append(clusters, newCluster)
		} else if pointInCluster && !neighborInCluster {
			// add neighbor to point's cluster
			clusters[pointClusterIndex].points = append(clusters[pointClusterIndex].points, currentNeighbor.point)
		} else if !pointInCluster && neighborInCluster {
			// add point to neighbor's cluster
			clusters[neighborClusterIndex].points = append(clusters[neighborClusterIndex].points, *currentNeighbor.neighborTo)
		} else if pointInCluster && neighborInCluster && pointClusterIndex != neighborClusterIndex {
			// merge clusters
			clusters[pointClusterIndex].points = append(clusters[pointClusterIndex].points, clusters[neighborClusterIndex].points...)
			// remove neighbor cluster
			clusters = append(clusters[:neighborClusterIndex], clusters[neighborClusterIndex+1:]...)
		}
		fmt.Println("clusterLength: ", len(clusters[0].points))
		if len(clusters) == 1 && maxClusterSize > 1 && len(clusters[0].points) == TOTALLENGHT {
			done = true
		}
		fmt.Println("Number of clusters:", len(clusters))

	}
	fmt.Println("lastx", lastModifiedX)
	fmt.Println("secondlastx", secondlastModifiedX)
	fmt.Println(lastModifiedX * secondlastModifiedX)
	//clustersSorted := sortClustersBySize(clusters)

}

func mainPart1() {
	data := helpers.ReadFileReturnLines("data.txt")
	points := parseDataTo3DPoints(data)

	fmt.Println("NumberOfPoints: ", len(points))
	for i, _ := range points {
		points[i].calculateNeighbours(points)
	}
	clusters := []cluster{}
	index := 1000
	for {
		// find minimum distance neighbor
		currentNeighborDistance := -1
		currentNeighbor := neighbor{}

		for _, point := range points {
			closestNeighbor := point.neighbors[0]
			if closestNeighbor.distance < currentNeighborDistance || currentNeighborDistance == -1 {
				currentNeighborDistance = closestNeighbor.distance
				currentNeighbor = closestNeighbor
			}

		}

		//ERROR:  Not able to delete both points from the list of points' neighbors so i double process
		fmt.Println("pointToProcess: ", currentNeighbor.point, " with neighbor: ", *currentNeighbor.neighborTo, " at distance: ", currentNeighbor.distance)
		for i, _ := range points {
			if points[i].neighbors[0] == currentNeighbor && points[i].neighbors[0].distance == currentNeighbor.distance {
				// remove this neighbor from the list
				points[i].neighbors = points[i].neighbors[1:]
				fmt.Println("Removing neighbor from point: ", points[i].point, " index: ", i, " newLength: ", len(points[i].neighbors))

			}
			if currentNeighbor.point.X == points[i].point.X && currentNeighbor.point.Y == points[i].point.Y && currentNeighbor.point.Z == points[i].point.Z {
				// remove this neighbor from the list
				points[i].neighbors = points[i].neighbors[1:]
				fmt.Println("Removing neighbor from point: ", points[i].point, " index: ", i, " newLength: ", len(points[i].neighbors))
			}
		}

		// is point in a cluster already?
		pointInCluster := false
		neighborInCluster := false
		var pointClusterIndex int
		var neighborClusterIndex int
		for ci, c := range clusters {
			for _, p := range c.points {
				if p == *currentNeighbor.neighborTo {
					pointInCluster = true
					pointClusterIndex = ci
				}
				if p == currentNeighbor.point {
					neighborInCluster = true
					neighborClusterIndex = ci
				}
			}
		}
		if !pointInCluster && !neighborInCluster {
			// create new cluster
			newCluster := cluster{
				points: []helpers.Point3D{*currentNeighbor.neighborTo, currentNeighbor.point},
			}
			clusters = append(clusters, newCluster)
		} else if pointInCluster && !neighborInCluster {
			// add neighbor to point's cluster
			clusters[pointClusterIndex].points = append(clusters[pointClusterIndex].points, currentNeighbor.point)
		} else if !pointInCluster && neighborInCluster {
			// add point to neighbor's cluster
			clusters[neighborClusterIndex].points = append(clusters[neighborClusterIndex].points, *currentNeighbor.neighborTo)
		} else if pointInCluster && neighborInCluster && pointClusterIndex != neighborClusterIndex {
			// merge clusters
			clusters[pointClusterIndex].points = append(clusters[pointClusterIndex].points, clusters[neighborClusterIndex].points...)
			// remove neighbor cluster
			clusters = append(clusters[:neighborClusterIndex], clusters[neighborClusterIndex+1:]...)
		}
		index--
		if index == 0 {
			break
		}
	}
	fmt.Println("Number of clusters:", len(clusters))
	clustersSorted := sortClustersBySize(clusters)

	cluster1 := clustersSorted[0]
	cluster2 := clustersSorted[1]
	cluster3 := clustersSorted[2]
	fmt.Println("Largest cluster size:", len(cluster1.points))
	fmt.Println("Second largest cluster size:", len(cluster2.points))
	fmt.Println("Third largest cluster size:", len(cluster3.points))
	fmt.Println("Product of three largest clusters:", len(cluster1.points)*len(cluster2.points)*len(cluster3.points))

}

func sortClustersBySize(clusters []cluster) []cluster {
	// simple bubble sort
	for i := 0; i < len(clusters); i++ {
		for j := 0; j < len(clusters)-i-1; j++ {
			if len(clusters[j].points) < len(clusters[j+1].points) {
				clusters[j], clusters[j+1] = clusters[j+1], clusters[j]
			}
		}
	}
	return clusters
}

func parseDataTo3DPoints(data []string) []pointWithNeighbors {
	var points []pointWithNeighbors
	for _, line := range data {
		coords := helpers.StringLineToNumberArray(line, ",")
		point := helpers.Point3D{
			X: coords[0],
			Y: coords[1],
			Z: coords[2],
		}
		pointWithNeighbors := pointWithNeighbors{
			point:     point,
			neighbors: []neighbor{},
		}
		points = append(points, pointWithNeighbors)
	}
	return points
}

func getEuclidianDistance(point1, point2 helpers.Point3D) int {
	dx := point2.X - point1.X
	dy := point2.Y - point1.Y
	dz := point2.Z - point1.Z

	distance := dx*dx + dy*dy + dz*dz
	squaredDistance := math.Sqrt(float64(distance))
	return int(squaredDistance)

}

type pointWithNeighbors struct {
	point     helpers.Point3D
	neighbors []neighbor
}

type neighbor struct {
	point      helpers.Point3D
	distance   int
	neighborTo *helpers.Point3D
}

type cluster struct {
	points []helpers.Point3D
}

func (p *pointWithNeighbors) calculateNeighbours(data []pointWithNeighbors) {
	for _, otherPoint := range data {
		distance := getEuclidianDistance(p.point, otherPoint.point)
		if distance == 0 {
			continue
		}
		p.neighbors = append(p.neighbors, neighbor{
			point:      otherPoint.point,
			distance:   distance,
			neighborTo: &p.point,
		})
	}
	p.neighbors = sortNeighborsByDistance(p.neighbors)
}

func sortNeighborsByDistance(neighbor []neighbor) []neighbor {
	// simple bubble sort
	for i := 0; i < len(neighbor); i++ {
		for j := 0; j < len(neighbor)-i-1; j++ {
			if neighbor[j].distance > neighbor[j+1].distance {
				neighbor[j], neighbor[j+1] = neighbor[j+1], neighbor[j]
			}
		}
	}
	return neighbor
}
