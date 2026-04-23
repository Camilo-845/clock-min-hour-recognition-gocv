package main

import (
	"container/list"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"strconv"
	"time"

	"gocv.io/x/gocv"
)

func main() {
	imgFolerPath := os.Args[1]

	selectedImg := 40
	t1 := time.Now()
	filesPaths := listFiles(imgFolerPath, "*.png")
	var imgs []gocv.Mat
	t2 := time.Now()
	for _, imgPath := range filesPaths {
		imgs = append(imgs, gocv.IMRead(imgPath, gocv.IMReadGrayScale))
	}

	t3 := time.Now()
	avgImage := avgImgages(&imgs)
	t4 := time.Now()
	substractImage := imgSubsraction(imgs[selectedImg], avgImage)
	t5 := time.Now()
	centerRemoved := removeCenter(substractImage, 80)
	// imgs = []gocv.Mat{}
	t6 := time.Now()
	umralizedImg := umbralize(centerRemoved, 50, 255)
	t7 := time.Now()
	areas := findOnionAreas(umralizedImg, 800, 5000)
	t8 := time.Now()
	areaMarkImg := umralizedImg.Clone()
	for i, area := range areas {
		length := area.Len()
		firstEl := area.Front().Value.([2]int)
		lastEl := area.Back().Value.([2]int)
		areaMarkImg = markArea(areaMarkImg, area)
		degree := getDegreesByArea(area)
		var time int
		var unit string
		if length > 2000 {
			time = degreesToMin(degree)
			unit = "min"
		} else {
			time = degreesToHour(degree)
			unit = "hour"
		}
		fmt.Printf("Area %d: Len: %d | First: %v | Last: %v | degrees: %v | time: %v (%s)\n", i, length, firstEl, lastEl, degree, time, unit)
	}

	fmt.Printf("listado:  %v\n", t2.Sub(t1))
	fmt.Printf("lectura:  %f s\n", t3.Sub(t2).Seconds())
	fmt.Printf("promedio: %f s\n", t4.Sub(t3).Seconds())
	fmt.Printf("center-remove:    %f s\n", t5.Sub(t4).Seconds())
	fmt.Printf("resta:   %f s\n", t6.Sub(t5).Seconds())
	fmt.Printf("umbral:    %f s\n", t7.Sub(t6).Seconds())
	fmt.Printf("areas:    %f s\n", t8.Sub(t6).Seconds())

	// Visualization
	imgWindow := make(map[*gocv.Window]gocv.Mat)
	var windows []*gocv.Window
	for i := range 6 {
		windows = append(windows, gocv.NewWindow(strconv.Itoa(i)))
	}

	imgWindow[windows[0]] = imgs[selectedImg]
	imgWindow[windows[1]] = avgImage
	imgWindow[windows[2]] = substractImage
	imgWindow[windows[3]] = centerRemoved
	imgWindow[windows[4]] = umralizedImg
	imgWindow[windows[5]] = areaMarkImg

	for {
		for window, img := range imgWindow {
			err := window.IMShow(img)
			if err != nil {
				os.Exit(1)
			}
			if window.WaitKey(1) >= 0 {
				break
			}
		}
	}
}

func listFiles(dir string, filePatterm string) []string {
	root := os.DirFS(dir)
	findedFiles, err := fs.Glob(root, filePatterm)
	if err != nil {
		os.Exit(1)
	}
	var files []string
	for _, v := range findedFiles {
		files = append(files, path.Join(dir, v))
	}
	return files
}

func avgImgages(imgs *[]gocv.Mat) gocv.Mat {
	rows := (*imgs)[0].Rows()
	cols := (*imgs)[0].Cols()

	newImg := gocv.NewMatWithSize(rows, cols, gocv.MatTypeCV8U)
	for row := range rows {
		for col := range cols {
			acc := 0
			for _, img := range *imgs {
				acc += int(img.GetUCharAt(row, col))
			}
			avg := uint8(acc / len((*imgs)))
			newImg.SetUCharAt(row, col, avg)
		}
	}
	return newImg
}

func imgSubsraction(img1 gocv.Mat, img2 gocv.Mat) gocv.Mat {
	rows := img1.Rows()
	cols := img1.Cols()
	newImg := gocv.NewMatWithSize(rows, cols, gocv.MatTypeCV8U)
	for row := range rows {
		for col := range cols {
			pv1 := img1.GetUCharAt(row, col)
			pv2 := img2.GetUCharAt(row, col)
			val := pv1 - pv2
			newImg.SetUCharAt(row, col, val)
		}
	}
	return newImg
}

func umbralize(img gocv.Mat, inf uint8, sup uint8) gocv.Mat {
	newImg := gocv.NewMatWithSize(img.Rows(), img.Cols(), gocv.MatTypeCV8U)
	for row := range img.Rows() {
		for col := range img.Cols() {
			pixelValue := img.GetUCharAt(row, col)
			if pixelValue >= inf && pixelValue <= sup {
				newImg.SetUCharAt(row, col, 255)
			}

		}
	}
	return newImg
}

func removeCenter(img gocv.Mat, radius int) gocv.Mat {
	newImg := img.Clone()
	rows, cols := img.Rows(), img.Cols()
	cx, cy := cols/2, rows/2

	radiusSq := float64(radius * radius)
	for r := range rows {
		for c := range cols {
			dx := float64(c - cx)
			dy := float64(r - cy)
			if dx*dx+dy*dy <= radiusSq {
				newImg.SetUCharAt(r, c, 0)
			}
		}
	}
	return newImg
}

func findAreas(img gocv.Mat) []*list.List {
	visited := make(map[[2]int]bool)
	var areas []*list.List

	rows := img.Rows()
	cols := img.Cols()

	for r := range rows {
		for c := range cols {
			coord := [2]int{c, r}
			if img.GetUCharAt(r, c) != 0 && !visited[coord] {
				areaList := list.New()
				toVisit := list.New()

				toVisit.PushBack(coord)
				visited[coord] = true

				for toVisit.Len() > 0 {
					element := toVisit.Front()
					curr := toVisit.Remove(element).([2]int)
					areaList.PushBack(curr)

					nearbie := nearbies(img, curr[1], curr[0])
					for nearCoord := range nearbie {
						if !visited[nearCoord] {
							visited[nearCoord] = true
							toVisit.PushBack(nearCoord)
						}
					}
				}
				areas = append(areas, areaList)
			}
		}
	}
	return areas
}

func nearbies(img gocv.Mat, row int, col int) map[[2]int]bool {
	near := make(map[[2]int]bool)
	rows := img.Rows()
	cols := img.Cols()

	for i := -1; i <= 1; i++ {
		for j := -1; j <= 1; j++ {
			if i == 0 && j == 0 {
				continue
			}
			r, c := row+i, col+j
			if r >= 0 && r < rows && c >= 0 && c < cols {
				if img.GetUCharAt(r, c) != 0 {
					near[[2]int{c, r}] = true
				}
			}
		}
	}
	return near
}

func findOnionAreas(img gocv.Mat, minDepth int, maxDepth int) []*list.List {
	rows, cols := img.Rows(), img.Cols()
	visited := make([][]bool, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
	}
	var areas []*list.List

	minDim := rows
	if cols < minDim {
		minDim = cols
	}

	cx, cy := cols/2, rows/2
	centerCoord := [2]int{cx, cy}
	offset := minDim / 2

	for offset > 0 {
		top := cy - offset
		bottom := cy + offset
		left := cx - offset
		right := cx + offset

		if top < 0 {
			top = 0
		}
		if bottom >= rows {
			bottom = rows - 1
		}
		if left < 0 {
			left = 0
		}
		if right >= cols {
			right = cols - 1
		}

		shellCoords := getShellCoords(top, bottom, left, right)
		for _, coord := range shellCoords {
			c, r := coord[0], coord[1]
			if img.GetUCharAt(r, c) != 0 && !visited[r][c] {
				areaList := list.New()
				toVisit := list.New()
				toVisit.PushBack(coord)
				for toVisit.Len() > 0 {
					if areaList.Len() >= maxDepth {
						break
					}
					element := toVisit.Front()
					curr := toVisit.Remove(element).([2]int)
					if visited[curr[1]][curr[0]] {
						continue
					}
					visited[curr[1]][curr[0]] = true
					areaList.PushBack(curr)
					for nearCoord := range nearbies(img, curr[1], curr[0]) {
						nc, nr := nearCoord[0], nearCoord[1]
						if !visited[nr][nc] {
							toVisit.PushBack(nearCoord)
						}
					}
				}
				if areaList.Len() >= minDepth {
					areaList.PushBack(centerCoord)
					areas = append(areas, areaList)
				}
			}
		}
		offset--
	}
	return areas
}

func getShellCoords(top, bottom, left, right int) [][2]int {
	var coords [][2]int

	for i := left; i <= right; i++ {
		coords = append(coords, [2]int{i, top})
	}
	for i := top + 1; i <= bottom; i++ {
		coords = append(coords, [2]int{right, i})
	}
	if top < bottom {
		for i := right - 1; i >= left; i-- {
			coords = append(coords, [2]int{i, bottom})
		}
	}
	if left < right {
		for i := bottom - 1; i > top; i-- {
			coords = append(coords, [2]int{left, i})
		}
	}
	return coords
}

func getDegreesByArea(area *list.List) float64 {
	lastEl := area.Back().Value.([2]int)
	firstEl := area.Front().Value.([2]int)

	dx := float64(firstEl[0] - lastEl[0])
	dy := float64(firstEl[1] - lastEl[1])

	angleRad := math.Atan2(dx, -dy)

	degrees := angleRad * (180.0 / math.Pi)

	if degrees < 0 {
		degrees += 360
	}

	return degrees
}

func markArea(img gocv.Mat, area *list.List) gocv.Mat {
	newImg := img

	first := area.Front().Value.([2]int)
	last := area.Back().Value.([2]int)

	for e := area.Front(); e != nil; e = e.Next() {
		coord := e.Value.([2]int)
		if coord == first || coord == last {
			newImg.SetUCharAt(coord[1], coord[0], 255)
		} else {
			newImg.SetUCharAt(coord[1], coord[0], 150)
		}
	}
	return newImg
}

func degreesToMin(degrees float64) int {
	minutes := int(math.Round(degrees / 6.0))
	return minutes % 60
}

func degreesToHour(degrees float64) int {
	hour := int(math.Floor(degrees / 30.0))
	if hour == 0 {
		hour = 12
	}
	return hour
}
