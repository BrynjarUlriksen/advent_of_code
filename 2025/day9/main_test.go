package main

import (
	"testing"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

// helper to build borders from the current testdata
func buildBordersFromTestData(t *testing.T) (map[int][]int, map[int][]int, []helpers.Point2D) {
	t.Helper()
	data := helpers.ReadFileReturnLines("testdata.txt")
	points := helpers.ParseDataToPoints(data, "2D").([]helpers.Point2D)
	bordersX, bordersY := createBorders(points)
	return bordersX, bordersY, points
}

// helper to build borders from the current testdata
func buildBordersFromRealData(t *testing.T) (map[int][]int, map[int][]int, []helpers.Point2D) {
	t.Helper()
	data := helpers.ReadFileReturnLines("data.txt")
	points := helpers.ParseDataToPoints(data, "2D").([]helpers.Point2D)
	bordersX, bordersY := createBorders(points)
	return bordersX, bordersY, points
}

func TestRectangleInsideLegalBorders(t *testing.T) {
	bordersX, bordersY, _ := buildBordersFromTestData(t)

	testCases := []struct {
		name           string
		p1             helpers.Point2D
		p2             helpers.Point2D
		expectedInside bool
	}{
		// Inside cases
		{
			name:           "rectangle (9,5)-(2,3) should be inside",
			p1:             helpers.Point2D{X: 9, Y: 5},
			p2:             helpers.Point2D{X: 2, Y: 3},
			expectedInside: true,
		},
		{
			name:           "rectangle (9,7)-(9,5) should be inside",
			p1:             helpers.Point2D{X: 9, Y: 7},
			p2:             helpers.Point2D{X: 9, Y: 5},
			expectedInside: true,
		},
		{
			name:           "rectangle (7,3)-(11,1) should be inside",
			p1:             helpers.Point2D{X: 7, Y: 3},
			p2:             helpers.Point2D{X: 11, Y: 1},
			expectedInside: true,
		},
		// Outside cases
		{
			name:           "rectangle far outside borders should be outside",
			p1:             helpers.Point2D{X: 1000, Y: 1000},
			p2:             helpers.Point2D{X: 0, Y: 0},
			expectedInside: false,
		},
		{
			name:           "rectangle 2,3 - 7,1 should be outside",
			p1:             helpers.Point2D{X: 2, Y: 3},
			p2:             helpers.Point2D{X: 7, Y: 1},
			expectedInside: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			elem := distanceType{Point1: tc.p1, Point2: tc.p2, Areal: calculateArea(tc.p1, tc.p2)}
			result := rectangleIsInsideLegalBorders(elem, bordersX, bordersY)

			if result != tc.expectedInside {
				t.Fatalf("rectangle (%d,%d)-(%d,%d): expected inside=%v, got inside=%v",
					tc.p1.X, tc.p1.Y, tc.p2.X, tc.p2.Y, tc.expectedInside, result)
			}
		})
	}
}

func TestRectangleInsideLegalBordersRealData(t *testing.T) {
	bordersX, bordersY, _ := buildBordersFromRealData(t)

	testCases := []struct {
		name           string
		p1             helpers.Point2D
		p2             helpers.Point2D
		expectedInside bool
	}{
		// outside cases
		{
			name:           "real coordinates",
			p1:             helpers.Point2D{X: 14405, Y: 16451},
			p2:             helpers.Point2D{X: 83050, Y: 86053},
			expectedInside: false,
		},
		{
			name:           "real coordinates2",
			p1:             helpers.Point2D{X: 14625, Y: 83143},
			p2:             helpers.Point2D{X: 83551, Y: 15209},
			expectedInside: false,
		},
		{
			name:           "rectangle far outside borders should be outside",
			p1:             helpers.Point2D{X: 10000, Y: 10000},
			p2:             helpers.Point2D{X: 0, Y: 0},
			expectedInside: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			elem := distanceType{Point1: tc.p1, Point2: tc.p2, Areal: calculateArea(tc.p1, tc.p2)}
			result := rectangleIsInsideLegalBorders(elem, bordersX, bordersY)

			if result != tc.expectedInside {
				t.Fatalf("rectangle (%d,%d)-(%d,%d): expected inside=%v, got inside=%v",
					tc.p1.X, tc.p1.Y, tc.p2.X, tc.p2.Y, tc.expectedInside, result)
			}
		})
	}
}
