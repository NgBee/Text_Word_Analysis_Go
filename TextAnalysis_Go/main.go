package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Token struct {
	value string
	typ   string
}

var (
	tokens []Token
	pos    int
	output *os.File
)

func main() {
	fmt.Print("请输入词法分析的源程序文件名: ")
	var inputFile string
	fmt.Scan(&inputFile)

	fmt.Print("请输入输出文件名: ")
	var outputFile string
	fmt.Scan(&outputFile)

	var err error
	output, err = os.Create(outputFile)
	if err != nil {
		fmt.Println("无法创造输出文件:", err)
		return
	}
	defer output.Close()

	if err := loadTokens(inputFile); err != nil {
		fmt.Println("加载词法分析结果失败:", err)
		return
	}

	log("开始分析")
	if program() && pos == len(tokens) {
		log("分析成功.")
	} else {
		log(fmt.Sprintf("出错： %d: %+v", pos, currentToken()))
	}
}

func loadTokens(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		split := strings.Fields(line)
		if len(split) != 2 {
			continue
		}
		tokens = append(tokens, Token{value: split[0], typ: split[1]})
	}
	return scanner.Err()
}

func log(message string) {
	output.WriteString(message + "\n")
}

func currentToken() Token {
	if pos >= len(tokens) {
		return Token{"", ""}
	}
	return tokens[pos]
}

func match(expectedType string) bool {
	if currentToken().typ == expectedType {
		log(fmt.Sprintf("Matched %s (%s)", currentToken().value, currentToken().typ))
		pos++
		return true
	}
	log(fmt.Sprintf("Expected %s, but found %s (%s)", expectedType, currentToken().value, currentToken().typ))
	return false
}

// 新增：处理程序结尾的句号
func program() bool {
	log("Enter <program>")
	defer log("Exit <program>")

	// 确保遇到 program 关键字
	if !match("programsym") {
		return false
	}

	// 程序名
	if !match("ident") {
		return false
	}

	// 结束程序声明
	if !match("semicolon") {
		return false
	}

	// 开始解析块
	if !block() {
		return false
	}

	// 程序结束符
	if !match("period") {
		return false
	}

	return true
}

// 新增：添加procedure声明处理
func block() bool {
	log("Enter <block>")
	defer log("Exit <block>")

	// 处理常量声明
	if !constDeclaration() {
		return false
	}

	// 处理变量声明
	if !varDeclaration() {
		return false
	}

	// 处理过程声明
	for currentToken().typ == "proceduresym" {
		match("proceduresym")
		if !procedureDeclaration() {
			return false
		}
	}

	// 处理语句
	if !statement() {
		return false
	}

	return true
}

// 处理过程声明
func procedureDeclaration() bool {
	log("Enter <procedure-declaration>")
	defer log("Exit <procedure-declaration>")

	// 解析 procedure 关键字
	//if !match("proceduresym") {
	//	return false
	//}

	// 解析过程名称
	if !match("ident") {
		return false
	}

	// 确保遇到结束的分号
	if !match("semicolon") {
		return false
	}

	// 解析过程体（如块）
	if !block() {
		return false
	}

	if !match("semicolon") { // 过程体后面还应该有分号
		return false
	}

	return true
}

// 修改：调整statement结构
func statement() bool {
	log("Enter <statement>")
	defer log("Exit <statement>")

	switch currentToken().typ {
	case "ident":
		// 赋值语句处理
		if !match("ident") || !match("becomes") {
			return false
		}
		return expression()

	case "beginsym":
		// 复合语句处理
		match("beginsym")
		if !statement() {
			return false
		}
		// 使用分号分隔语句
		for currentToken().typ == "semicolon" {
			match("semicolon")
			if !statement() {
				return false
			}
		}
		return match("endsym")

	case "ifsym":
		match("ifsym")
		return condition() &&
			match("thensym") &&
			statement()

	case "whilesym":
		match("whilesym")
		return condition() &&
			match("dosym") &&
			statement()

	case "readsym":
		match("readsym")
		return match("lparen") &&
			match("ident") &&
			match("rparen")

	case "writesym":
		match("writesym")
		return match("lparen") &&
			expression() && // 允许写表达式
			match("rparen")

	case "callsym": // 调用语句 call
		match("callsym")
		return match("ident")
	default:
		// 空语句处理
		return true
	}
}

// 新增：表达式参数处理
func condition() bool {
	log("Enter <condition>")
	defer log("Exit <condition>")

	if match("oddsym") {
		return expression()
	}
	return expression() &&
		relOp() &&
		expression()
}

func relOp() bool {
	ok := match("eql") || match("neq") ||
		match("lss") || match("leq") ||
		match("gtr") || match("geq")
	if !ok {
		log("Expected relational operator")
	}
	return ok
}

// 修改：使用match处理符号
func expression() bool {
	log("Enter <expression>")
	defer log("Exit <expression>")

	// 处理可选符号
	if match("plus") || match("minus") {
		// 符号已处理
	}

	if !term() {
		return false
	}

	for currentToken().typ == "plus" || currentToken().typ == "minus" {
		if !match(currentToken().typ) || !term() {
			return false
		}
	}
	return true
}

func term() bool {
	log("Enter <term>")
	defer log("Exit <term>")

	if !factor() {
		return false
	}

	for currentToken().typ == "times" || currentToken().typ == "slash" {
		if !match(currentToken().typ) || !factor() {
			return false
		}
	}
	return true
}

// 修改：允许表达式作为因子
func factor() bool {
	log("Enter <factor>")
	defer log("Exit <factor>")

	switch currentToken().typ {
	case "ident", "number":
		return match(currentToken().typ)
	case "lparen":
		return match("lparen") &&
			expression() &&
			match("rparen")
	default:
		log("Expected ident, number or left parenthesis")
		return false
	}
}

// 以下辅助函数保持原样
func constDeclaration() bool {
	log("Enter <const-declaration>")
	defer log("Exit <const-declaration>")

	if !match("constsym") {
		return true // 允许空声明
	}

	if !match("ident") || !match("eql") || !match("number") {
		return false
	}

	for match("comma") {
		if !match("ident") || !match("eql") || !match("number") {
			return false
		}
	}

	return match("semicolon")
}

func varDeclaration() bool {
	log("Enter <var-declaration>")
	defer log("Exit <var-declaration>")

	if !match("varsym") {
		return true // 允许空声明
	}

	if !match("ident") {
		return false
	}

	for match("comma") {
		if !match("ident") {
			return false
		}
	}

	return match("semicolon")
}
