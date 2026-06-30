package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
	"unicode"
)

// 常量定义：标识符和数字的最大长度
const (
	al   = 10
	nmax = 10
)

// Symbol 定义词法符号类型（Symbol 是一个枚举类型）
type Symbol int

// 枚举所有词法符号
const (
	nul Symbol = iota
	ident
	number
	plus
	minus
	times
	slash
	oddsym
	eql
	neq
	lss
	leq
	gtr
	geq
	lparen
	rparen
	comma
	semicolon
	period
	becomes
	beginsym
	endsym
	ifsym
	thensym
	whilesym
	writesym
	readsym
	dosym
	callsym
	constsym
	varsym
	procsym
	programsym
)

// 保留字和单字符符号的映射表
var (
	keywords = map[string]Symbol{
		"begin":     beginsym,
		"call":      callsym,
		"const":     constsym,
		"do":        dosym,
		"end":       endsym,
		"if":        ifsym,
		"odd":       oddsym,
		"procedure": procsym,
		"read":      readsym,
		"program":   programsym,
		"var":       varsym,
		"while":     whilesym,
		"write":     writesym,
		"then":      thensym,
	}
	singles = map[rune]Symbol{
		'+': plus, '-': minus, '*': times, '/': slash,
		'(': lparen, ')': rparen, '=': eql, ',': comma,
		'.': period, '#': neq, ';': semicolon,
	}
)

// Result 用来传输 (行号, 分析结果)
type Result struct {
	LineNum int
	Text    string
}

func main() {
	// 获取输入和输出文件名
	fmt.Print("请输入词法分析的源程序文件名: ")
	var inputFile string
	fmt.Scan(&inputFile)

	fmt.Print("请输入输出文件名: ")
	var outputFile string
	fmt.Scan(&outputFile)

	// 打开输入文件
	in, err := os.Open(inputFile)
	if err != nil {
		fmt.Println("无法打开输入文件:", err)
		return
	}
	defer in.Close()

	// 创建输出文件
	out, err := os.Create(outputFile)
	if err != nil {
		fmt.Println("无法创建输出文件:", err)
		return
	}
	defer out.Close()

	scanner := bufio.NewScanner(in)

	lineChan := make(chan struct {
		LineNum int
		Line    string
	}, 100)

	resultChan := make(chan Result, 100)

	var wg sync.WaitGroup
	var writeWg sync.WaitGroup

	// 启动4个分析工作线程
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range lineChan {
				result := analyzeLine(job.Line)
				resultChan <- Result{LineNum: job.LineNum, Text: result}
			}
		}()
	}

	// 写入线程
	writeWg.Add(1)
	go func() {
		defer writeWg.Done()
		results := make(map[int]string) // 暂存每行的结果
		nextLine := 0                   // 下一个应该输出的行号

		for res := range resultChan {
			results[res.LineNum] = res.Text

			// 尝试按顺序输出
			for {
				if text, ok := results[nextLine]; ok {
					out.WriteString(text)
					delete(results, nextLine)
					nextLine++
				} else {
					break
				}
			}
		}
	}()

	// 读取源文件并分发到 lineChan，带行号
	lineNum := 0
	for scanner.Scan() {
		line := scanner.Text()
		lineChan <- struct {
			LineNum int
			Line    string
		}{LineNum: lineNum, Line: line}
		lineNum++
	}
	close(lineChan)

	wg.Wait()
	close(resultChan)
	writeWg.Wait()
}

// analyzeLine：对一行源码进行词法分析，返回分析结果字符串
func analyzeLine(line string) string {
	var builder strings.Builder
	r := strings.NewReader(line)

	for {
		ch, _, err := r.ReadRune() // 读取一个字符
		if err != nil {
			break
		}
		if unicode.IsSpace(ch) {
			continue
		}

		// 分析标识符或保留字
		if unicode.IsLetter(ch) {
			var identStr strings.Builder
			for unicode.IsLetter(ch) || unicode.IsDigit(ch) {
				identStr.WriteRune(ch)
				ch, _, err = r.ReadRune()
				if err != nil {
					break
				}
			}
			r.UnreadRune()
			word := identStr.String()
			if _, ok := keywords[word]; ok {
				builder.WriteString(fmt.Sprintf("%s       %ssym\n", word, word))
			} else {
				builder.WriteString(fmt.Sprintf("%s       ident\n", word))
			}

			// 分析数字
		} else if unicode.IsDigit(ch) {
			val := 0
			count := 0
			for unicode.IsDigit(ch) {
				val = val*10 + int(ch-'0')
				count++
				if count >= nmax {
					builder.WriteString("数值太大！\n")
					break
				}
				ch, _, err = r.ReadRune()
				if err != nil {
					break
				}
			}
			r.UnreadRune()
			builder.WriteString(fmt.Sprintf("%d        number\n", val))

			// 分析 :=
		} else if ch == ':' {
			next, _, err := r.ReadRune()
			if err == nil && next == '=' {
				builder.WriteString(":=         becomes\n")
			} else {
				r.UnreadRune()
				builder.WriteString(":          nul\n")
			}

			// 分析 < 或 <=
		} else if ch == '<' {
			next, _, err := r.ReadRune()
			if err == nil && next == '=' {
				builder.WriteString("<=         leq\n")
			} else {
				r.UnreadRune()
				builder.WriteString("<          lss\n")
			}

			// 分析 > 或 >=
		} else if ch == '>' {
			next, _, err := r.ReadRune()
			if err == nil && next == '=' {
				builder.WriteString(">=         geq\n")
			} else {
				r.UnreadRune()
				builder.WriteString(">          gtr\n")
			}

			// 分析单字符符号
		} else if sym, ok := singles[ch]; ok {
			builder.WriteString(fmt.Sprintf("%c          %s\n", ch, symbolToString(sym)))

			// 未知字符
		} else {
			builder.WriteString(fmt.Sprintf("%c          nul\n", ch))
		}
	}
	return builder.String()
}

// symbolToString：将符号类型转换为字符串
func symbolToString(sym Symbol) string {
	switch sym {
	case plus:
		return "plus"
	case minus:
		return "minus"
	case times:
		return "times"
	case slash:
		return "slash"
	case lparen:
		return "lparen"
	case rparen:
		return "rparen"
	case eql:
		return "eql"
	case comma:
		return "comma"
	case period:
		return "period"
	case neq:
		return "neq"
	case semicolon:
		return "semicolon"
	default:
		return "unknown"
	}
}
