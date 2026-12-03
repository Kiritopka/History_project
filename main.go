package main

import (
	"bufio"
	"fmt"
	"os"
	"project_history/deal"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	reset = "\033[0m"
	bold  = "\033[1m"
	gold  = "\033[38;5;178m"
	cyan  = "\033[38;5;80m"
	green = "\033[38;5;114m"
	red   = "\033[38;5;167m"
	grey  = "\033[38;5;245m"
)

const width = 56

var in = bufio.NewReader(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)
	s, err := in.ReadString('\n')
	if err != nil && s == "" {
		os.Exit(0)
	}
	return strings.TrimSpace(s)
}

func askFloat(prompt string) float64 {
	for {
		s := strings.ReplaceAll(readLine(prompt), ",", ".")
		v, err := strconv.ParseFloat(s, 64)
		if err == nil && v > 0 {
			return v
		}
		fmt.Println(red + "  Введите положительное число, например 36 или 36,5" + reset)
	}
}

func askYesNo(prompt string) bool {
	for {
		switch strings.ToLower(readLine(prompt)) {
		case "да", "д", "y", "yes":
			return true
		case "нет", "н", "n", "no":
			return false
		}
		fmt.Println(red + "  Ответьте «Да» или «Нет»" + reset)
	}
}

func askYears(prompt string, def int) int {
	for {
		s := readLine(prompt)
		if s == "" {
			return def
		}
		v, err := strconv.Atoi(s)
		if err == nil && v > 0 && v <= 100 {
			return v
		}
		fmt.Println(red + "  Введите целое число лет от 1 до 100 (Enter = 49)" + reset)
	}
}

func center(s string) string {
	pad := (width - utf8.RuneCountInString(s)) / 2
	if pad < 0 {
		pad = 0
	}
	return strings.Repeat(" ", pad) + s
}

// 1234567.5 -> "1 234 567.50"
func money(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	parts := strings.Split(s, ".")
	in := parts[0]
	var out []byte
	for i := range in {
		if i > 0 && (len(in)-i)%3 == 0 {
			out = append(out, ' ')
		}
		out = append(out, in[i])
	}
	return string(out) + "." + parts[1]
}

func NewRow(name string, value float64, article string, color string) {
	fmt.Printf("  %-24s %s%s%14s р.%s   %s%s%s\n",
		name, bold, color, money(value), reset, grey, article, reset)
}

func PrintBar(loan, sum float64) {
	const n = 40
	loanBlocks := int(loan/sum*n + 0.5)
	fmt.Print("  " + cyan + strings.Repeat("█", loanBlocks) + reset)
	fmt.Println(gold + strings.Repeat("█", n-loanBlocks) + reset)
	fmt.Printf("  %s■ ссуда %.0f%%%s   %s■ свой взнос %.0f%%%s\n",
		cyan, loan/sum*100, reset, gold, (sum-loan)/sum*100, reset)
}

func PrintReport(d *deal.Deal) {
	top := gold + "╔" + strings.Repeat("═", width) + "╗" + reset
	bot := gold + "╚" + strings.Repeat("═", width) + "╝" + reset
	thin := grey + "  " + strings.Repeat("─", width-4) + reset

	fmt.Println()
	fmt.Println(top)
	fmt.Println(bold + gold + center("ВЫКУПНАЯ СДЕЛКА") + reset)
	fmt.Println(grey + center("Положение 19 февраля 1861 года") + reset)
	fmt.Println(bot)
	fmt.Println()

	NewRow("Выкупная сумма", d.GetSum(), "ст. 66", bold)
	NewRow("Ссуда правительства", d.GetLoan(), "ст. 66", cyan)
	NewRow("Свой взнос крестьянина", d.GetOwn(), "ст. 66", gold)
	fmt.Println()
	PrintBar(d.GetLoan(), d.GetSum())
	fmt.Println()
	fmt.Println(thin)
	NewRow("Ежегодный платёж", d.GetPayment(), "ст. 113", green)
	NewRow("Всего заплачено", d.GetTotal(), "ст. 114", green)
	fmt.Println(thin)

	over := d.GetTotal() - d.GetSum()
	fmt.Printf("  %sПереплата:%s %s%s р.%s  %s(×%.2f от выкупной суммы)%s\n\n",
		grey, reset, red, money(over), reset, grey, d.GetRatio(), reset)
}

func main() {
	setupConsole()
	for {
		fmt.Println(bold + gold + "\n   ⚖  Калькулятор выкупа" + reset)
		obrok := askFloat("  Годовой оброк по уставной грамоте (р.): ")
		full := askYesNo("  Надел полный? (Да/Нет): ")
		years := askYears("  Срок платежей, лет (ст. 114, Enter = 49): ", 49)

		PrintReport(deal.NewDeal(obrok, full, years))

		if !askYesNo("  Посчитать ещё? (Да/Нет): ") {
			break
		}
	}
	readLine("\n  Нажмите Enter, чтобы выйти...")
}
