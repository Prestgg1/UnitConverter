package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

var lengthToMeter = map[string]float64{
	"mm": 0.001,
	"cm": 0.01,
	"m":  1.0,
	"km": 1000.0,
	"in": 0.0254,
	"ft": 0.3048,
	"yd": 0.9144,
	"mi": 1609.344,
}

var massToKg = map[string]float64{
	"mg": 0.000001,
	"g":  0.001,
	"kg": 1.0,
	"t":  1000.0,
	"oz": 0.0283495,
	"lb": 0.453592,
}

// Həcm (hamısı litrə çevrilir)
var volumeToLiter = map[string]float64{
	"ml":  0.001,
	"l":   1.0,
	"m3":  1000.0,
	"tsp": 0.00492892,
	"tbsp": 0.0147868,
	"cup": 0.236588,
	"pt":  0.473176,
	"qt":  0.946353,
	"gal": 3.78541,
}

var speedToMs = map[string]float64{
	"m/s":  1.0,
	"km/h": 1.0 / 3.6,
	"mph":  0.44704,
	"knot": 0.514444,
}

func convertTemp(value float64, from, to string) (float64, error) {
	var celsius float64
	switch from {
	case "c":
		celsius = value
	case "f":
		celsius = (value - 32) * 5 / 9
	case "k":
		celsius = value - 273.15
	default:
		return 0, fmt.Errorf("naməlum temperatur vahidi: %s", from)
	}
	switch to {
	case "c":
		return celsius, nil
	case "f":
		return celsius*9/5 + 32, nil
	case "k":
		return celsius + 273.15, nil
	default:
		return 0, fmt.Errorf("naməlum temperatur vahidi: %s", to)
	}
}

func convertUnit(value float64, from, to string, table map[string]float64) (float64, error) {
	fromFactor, ok1 := table[from]
	toFactor, ok2 := table[to]
	if !ok1 {
		return 0, fmt.Errorf("naməlum vahid: %s", from)
	}
	if !ok2 {
		return 0, fmt.Errorf("naməlum vahid: %s", to)
	}
	return value * fromFactor / toFactor, nil
}
func round(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}

func printSeparator() {
	fmt.Println("─────────────────────────────────────────")
}

func printHeader() {
	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════╗")
	fmt.Println("║         VAHİD ÇEVİRİCİ v1.0           ║")
	fmt.Println("╚═══════════════════════════════════════╝")
	fmt.Println()
}

func printMenu() {
	printSeparator()
	fmt.Println("  KATEQORİYA SEÇİN:")
	fmt.Println("  1. 📏 Uzunluq")
	fmt.Println("  2. ⚖️  Kütlə")
	fmt.Println("  3. 🧪 Həcm")
	fmt.Println("  4. 🌡️  Temperatur")
	fmt.Println("  5. 🚀 Sürət")
	fmt.Println("  0. 🚪 Çıxış")
	printSeparator()
}

func printUnits(category string, units map[string]float64) {
	fmt.Printf("\n  %s vahidləri:\n", category)
	keys := make([]string, 0, len(units))
	for k := range units {
		keys = append(keys, k)
	}
	fmt.Print("  ")
	for i, k := range keys {
		fmt.Printf("%-8s", k)
		if (i+1)%6 == 0 {
			fmt.Print("\n  ")
		}
	}
	fmt.Println()
}

func getInput(prompt string) string {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func processConversion(category int) {
	var categoryName string
	var unitTable map[string]float64
	isTemp := false

	switch category {
	case 1:
		categoryName = "Uzunluq"
		unitTable = lengthToMeter
	case 2:
		categoryName = "Kütlə"
		unitTable = massToKg
	case 3:
		categoryName = "Həcm"
		unitTable = volumeToLiter
	case 4:
		categoryName = "Temperatur"
		isTemp = true
	case 5:
		categoryName = "Sürət"
		unitTable = speedToMs
	}

	fmt.Printf("\n  ── %s Çeviricisi ──\n", categoryName)

	if isTemp {
		fmt.Println("\n  Temperatur vahidləri: c (Celsius) | f (Fahrenheit) | k (Kelvin)")
	} else {
		printUnits(categoryName, unitTable)
	}

	valStr := getInput("\n  Dəyəri daxil edin: ")
	value, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		fmt.Println("\n  ❌ Xəta: Düzgün rəqəm daxil edin!")
		return
	}

	from := strings.ToLower(getInput("  Mənbə vahid: "))

	to := strings.ToLower(getInput("  Hədəf vahid: "))

	var result float64
	if isTemp {
		result, err = convertTemp(value, from, to)
	} else {
		result, err = convertUnit(value, from, to, unitTable)
	}

	if err != nil {
		fmt.Printf("\n  ❌ Xəta: %v\n", err)
		return
	}

	fmt.Println()
	printSeparator()
	fmt.Printf("  ✅  %.6g %s  =  %s %s\n",
		value, strings.ToUpper(from),
		formatResult(result), strings.ToUpper(to))
	printSeparator()
}

func formatResult(v float64) string {
	abs := math.Abs(v)
	if abs != 0 && (abs >= 1e9 || abs < 1e-4) {
		return fmt.Sprintf("%.4e", v)
	}
	s := strconv.FormatFloat(round(v, 8), 'f', 8, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

func main() {
	printHeader()

	for {
		printMenu()
		choice := getInput("  Seçiminizi daxil edin: ")

		num, err := strconv.Atoi(choice)
		if err != nil || num < 0 || num > 5 {
			fmt.Println("\n  ⚠️  Zəhmət olmasa 0-5 arasında bir rəqəm seçin.")
			continue
		}

		if num == 0 {
			fmt.Println("\n  👋 Proqramdan çıxılır. Sağ olun!\n")
			break
		}

		processConversion(num)

		fmt.Println()
		again := getInput("  Başqa çevirmə etmək istəyirsiniz? (b/x): ")
		if strings.ToLower(again) == "x" {
			fmt.Println("\n  👋 Proqramdan çıxılır. Sağ olun!\n")
			break
		}
	}
}
