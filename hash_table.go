package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	MAX_HASH_TABLES    = 100
	MAX_KEY_LENGTH     = 256
	MAX_VALUE_LENGTH   = 512
	INITIAL_CAPACITY   = 16
	CHAINING_THRESHOLD = 0.75
	OPENADDR_THRESHOLD = 0.7
)

type HashTableType int

const (
	CHAINING HashTableType = iota
	OPEN_ADDRESSING
)

type HashTable struct {
	name     string
	typ      HashTableType
	capacity int
	size     int
	table    interface{}
}

type ChainHashTableImpl struct {
	buckets             []*FListNode
	capacity            int
	size                int
	loadFactorThreshold float64
}

type OpenAddressingHashTableImpl struct {
	table               []string
	capacity            int
	size                int
	loadFactorThreshold float64
}

type FListNode struct {
	data string
	next *FListNode
}

type FLinkedList struct {
	head *FListNode
	tail *FListNode
	size int
	name string
}

var (
	hashTables     [MAX_HASH_TABLES]*HashTable
	hashTableCount int
)

func initHashTableSystem() {
	hashTableCount = 0
	for i := 0; i < MAX_HASH_TABLES; i++ {
		hashTables[i] = nil
	}
}

func initFList(list *FLinkedList, name string) {
	list.head = nil
	list.tail = nil
	list.size = 0
	list.name = name
}

func freeFList(list *FLinkedList) {
	current := list.head
	for current != nil {
		next := current.next
		current = next
	}
	list.head = nil
	list.tail = nil
	list.size = 0
}

func addToFrontF(list *FLinkedList, data string) {
	node := &FListNode{data: data, next: list.head}
	list.head = node
	if list.tail == nil {
		list.tail = node
	}
	list.size++
}

func addToBackF(list *FLinkedList, data string) {
	node := &FListNode{data: data}
	if list.tail == nil {
		list.head = node
		list.tail = node
	} else {
		list.tail.next = node
		list.tail = node
	}
	list.size++
}

func removeByValueF(list *FLinkedList, value string) bool {
	var prev *FListNode
	current := list.head
	for current != nil {
		if current.data == value {
			if prev != nil {
				prev.next = current.next
			} else {
				list.head = current.next
			}
			if current == list.tail {
				list.tail = prev
			}
			list.size--
			return true
		}
		prev = current
		current = current.next
	}
	return false
}

func (cht *ChainHashTableImpl) hash(key string, tableSize int) int {
	hash := 5381
	for _, ch := range key {
		hash = ((hash << 5) + hash) + int(ch)
	}
	return hash % tableSize
}

func (cht *ChainHashTableImpl) resize() {
	newCapacity := cht.capacity * 2
	newBuckets := make([]*FListNode, newCapacity)
	for i := 0; i < newCapacity; i++ {
		newBuckets[i] = nil
	}
	for i := 0; i < cht.capacity; i++ {
		current := cht.buckets[i]
		for current != nil {
			parts := strings.SplitN(current.data, ":", 2)
			if len(parts) == 2 {
				key := parts[0]
				value := parts[1]
				newIndex := cht.hash(key, newCapacity)
				newEntry := key + ":" + value
				node := &FListNode{data: newEntry, next: newBuckets[newIndex]}
				newBuckets[newIndex] = node
			}
			current = current.next
		}
	}
	cht.buckets = newBuckets
	cht.capacity = newCapacity
	fmt.Printf("Таблица увеличена до %d\n", cht.capacity)
}

func (cht *ChainHashTableImpl) insert(key, value string) {
	if float64(cht.size)/float64(cht.capacity) >= cht.loadFactorThreshold {
		cht.resize()
	}
	index := cht.hash(key, cht.capacity)
	current := cht.buckets[index]
	for current != nil {
		parts := strings.SplitN(current.data, ":", 2)
		if len(parts) == 2 && parts[0] == key {
			current.data = key + ":" + value
			return
		}
		current = current.next
	}
	newEntry := key + ":" + value
	node := &FListNode{data: newEntry, next: cht.buckets[index]}
	cht.buckets[index] = node
	cht.size++
}

func (cht *ChainHashTableImpl) find(key string) (string, bool) {
	index := cht.hash(key, cht.capacity)
	current := cht.buckets[index]
	for current != nil {
		parts := strings.SplitN(current.data, ":", 2)
		if len(parts) == 2 && parts[0] == key {
			return parts[1], true
		}
		current = current.next
	}
	return "", false
}

func (cht *ChainHashTableImpl) remove(key string) bool {
	index := cht.hash(key, cht.capacity)
	var prev *FListNode
	current := cht.buckets[index]
	for current != nil {
		parts := strings.SplitN(current.data, ":", 2)
		if len(parts) == 2 && parts[0] == key {
			if prev != nil {
				prev.next = current.next
			} else {
				cht.buckets[index] = current.next
			}
			cht.size--
			return true
		}
		prev = current
		current = current.next
	}
	return false
}

func (cht *ChainHashTableImpl) print() {
	for i := 0; i < cht.capacity; i++ {
		count := 0
		current := cht.buckets[i]
		for current != nil {
			count++
			current = current.next
		}
		if count > 0 {
			fmt.Printf(" Bucket %d (%d): ", i, count)
			current := cht.buckets[i]
			for current != nil {
				fmt.Print(current.data)
				if current.next != nil {
					fmt.Print(" -> ")
				}
				current = current.next
			}
			fmt.Println()
		}
	}
}

func (oaht *OpenAddressingHashTableImpl) hash(key string, tableSize int) int {
	hash := 5381
	for _, ch := range key {
		hash = ((hash << 5) + hash) + int(ch)
	}
	return hash % tableSize
}

func (oaht *OpenAddressingHashTableImpl) probe(key string, i, tableSize int) int {
	return (oaht.hash(key, tableSize) + i) % tableSize
}

func (oaht *OpenAddressingHashTableImpl) resize() {
	newCapacity := oaht.capacity * 2
	newTable := make([]string, newCapacity)
	for i := range newTable {
		newTable[i] = "EMPTY"
	}
	for i := 0; i < oaht.capacity; i++ {
		cellData := oaht.table[i]
		if strings.HasPrefix(cellData, "OCCUPIED:") {
			parts := strings.SplitN(cellData[9:], ":", 2)
			if len(parts) == 2 {
				key := parts[0]
				value := parts[1]
				j := 0
				var newIndex int
				for {
					newIndex = oaht.probe(key, j, newCapacity)
					if newTable[newIndex] == "EMPTY" {
						break
					}
					j++
				}
				newTable[newIndex] = "OCCUPIED:" + key + ":" + value
			}
		}
	}
	oaht.table = newTable
	oaht.capacity = newCapacity
	fmt.Printf("Таблица увеличена до %d\n", oaht.capacity)
}

func (oaht *OpenAddressingHashTableImpl) insert(key, value string) {
	if float64(oaht.size)/float64(oaht.capacity) >= oaht.loadFactorThreshold {
		oaht.resize()
	}
	i := 0
	var index int
	firstDeleted := -1
	for {
		index = oaht.probe(key, i, oaht.capacity)
		cellData := oaht.table[index]
		if cellData == "EMPTY" {
			break
		}
		if strings.HasPrefix(cellData, "DELETED:") {
			if firstDeleted == -1 {
				firstDeleted = index
			}
		} else if strings.HasPrefix(cellData, "OCCUPIED:") {
			parts := strings.SplitN(cellData[9:], ":", 2)
			if len(parts) == 2 && parts[0] == key {
				oaht.table[index] = "OCCUPIED:" + key + ":" + value
				return
			}
		}
		i++
		if i >= oaht.capacity {
			break
		}
	}
	if firstDeleted != -1 {
		index = firstDeleted
	}
	oaht.table[index] = "OCCUPIED:" + key + ":" + value
	oaht.size++
}

func (oaht *OpenAddressingHashTableImpl) find(key string) (string, bool) {
	i := 0
	var index int
	for {
		index = oaht.probe(key, i, oaht.capacity)
		cellData := oaht.table[index]
		if cellData == "EMPTY" {
			break
		}
		if strings.HasPrefix(cellData, "OCCUPIED:") {
			parts := strings.SplitN(cellData[9:], ":", 2)
			if len(parts) == 2 && parts[0] == key {
				return parts[1], true
			}
		}
		i++
		if i >= oaht.capacity {
			break
		}
	}
	return "", false
}

func (oaht *OpenAddressingHashTableImpl) remove(key string) bool {
	i := 0
	var index int
	for {
		index = oaht.probe(key, i, oaht.capacity)
		cellData := oaht.table[index]
		if cellData == "EMPTY" {
			break
		}
		if strings.HasPrefix(cellData, "OCCUPIED:") {
			parts := strings.SplitN(cellData[9:], ":", 2)
			if len(parts) == 2 && parts[0] == key {
				oaht.table[index] = "DELETED:" + key + ":" + parts[1]
				oaht.size--
				return true
			}
		}
		i++
		if i >= oaht.capacity {
			break
		}
	}
	return false
}

func (oaht *OpenAddressingHashTableImpl) print() {
	for i := 0; i < oaht.capacity; i++ {
		cellData := oaht.table[i]
		if strings.HasPrefix(cellData, "OCCUPIED:") {
			fmt.Printf(" [%d]: %s\n", i, cellData)
		}
	}
}

func createHashTable(name string, typ HashTableType, capacity int) *HashTable {
	if hashTableCount >= MAX_HASH_TABLES {
		fmt.Println("Достигнуто максимальное количество хэш-таблиц")
		return nil
	}
	ht := &HashTable{
		name:     name,
		typ:      typ,
		capacity: capacity,
		size:     0,
	}
	if typ == CHAINING {
		buckets := make([]*FListNode, capacity)
		ht.table = &ChainHashTableImpl{
			buckets:             buckets,
			capacity:            capacity,
			size:                0,
			loadFactorThreshold: CHAINING_THRESHOLD,
		}
	} else {
		table := make([]string, capacity)
		for i := range table {
			table[i] = "EMPTY"
		}
		ht.table = &OpenAddressingHashTableImpl{
			table:               table,
			capacity:            capacity,
			size:                0,
			loadFactorThreshold: OPENADDR_THRESHOLD,
		}
	}
	hashTables[hashTableCount] = ht
	hashTableCount++
	return ht
}

func findHashTable(name string) *HashTable {
	for i := 0; i < hashTableCount; i++ {
		if hashTables[i] != nil && hashTables[i].name == name {
			return hashTables[i]
		}
	}
	return nil
}

func removeHashTable(name string) {
	for i := 0; i < hashTableCount; i++ {
		if hashTables[i] != nil && hashTables[i].name == name {
			hashTables[i] = nil
			for j := i; j < hashTableCount-1; j++ {
				hashTables[j] = hashTables[j+1]
			}
			hashTableCount--
			fmt.Printf("Хэш-таблица '%s' удалена\n", name)
			return
		}
	}
	fmt.Printf("Хэш-таблица '%s' не найдена\n", name)
}

func hashTableInsert(ht *HashTable, key, value string) {
	switch impl := ht.table.(type) {
	case *ChainHashTableImpl:
		impl.insert(key, value)
		ht.size = impl.size
		ht.capacity = impl.capacity
	case *OpenAddressingHashTableImpl:
		impl.insert(key, value)
		ht.size = impl.size
		ht.capacity = impl.capacity
	}
}

func hashTableFind(ht *HashTable, key string) (string, bool) {
	switch impl := ht.table.(type) {
	case *ChainHashTableImpl:
		return impl.find(key)
	case *OpenAddressingHashTableImpl:
		return impl.find(key)
	}
	return "", false
}

func hashTableRemove(ht *HashTable, key string) bool {
	var result bool
	switch impl := ht.table.(type) {
	case *ChainHashTableImpl:
		result = impl.remove(key)
		ht.size = impl.size
	case *OpenAddressingHashTableImpl:
		result = impl.remove(key)
		ht.size = impl.size
	}
	return result
}

func hashTablePrint(ht *HashTable) {
	fmt.Printf("Хэш-таблица: %s\n", ht.name)
	typeStr := "Метод цепочек"
	if ht.typ == OPEN_ADDRESSING {
		typeStr = "Открытая адресация"
	}
	fmt.Printf("Тип: %s\n", typeStr)
	fmt.Printf("Размер: %d/%d\n", ht.size, ht.capacity)
	fmt.Println("Содержимое:")
	switch impl := ht.table.(type) {
	case *ChainHashTableImpl:
		impl.print()
	case *OpenAddressingHashTableImpl:
		impl.print()
	}
	fmt.Println("--------------------")
}

func hashTableSize(ht *HashTable) int {
	return ht.size
}

func saveHashTablesToFile(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Ошибка открытия файла")
		return
	}
	defer file.Close()
	for i := 0; i < hashTableCount; i++ {
		if hashTables[i] != nil {
			ht := hashTables[i]
			fmt.Fprintf(file, "HASH_TABLE %s %d %d\n", ht.name, ht.typ, ht.capacity)
			fmt.Fprintf(file, "END_HASH_TABLE\n")
		}
	}
	fmt.Printf("Хэш-таблицы сохранены в '%s'\n", filename)
}

func loadHashTablesFromFile(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Ошибка открытия файла")
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "HASH_TABLE ") {
			parts := strings.Split(line, " ")
			if len(parts) >= 4 {
				name := parts[1]
				typ, _ := strconv.Atoi(parts[2])
				capacity, _ := strconv.Atoi(parts[3])
				createHashTable(name, HashTableType(typ), capacity)
			}
		}
	}
	fmt.Printf("Хэш-таблицы загружены из '%s'\n", filename)
}

func convertToRoman(number int) string {
	if number <= 0 || number > 3999 {
		return "ERROR"
	}
	type RomanDigit struct {
		value   int
		numeral string
	}
	romanNumerals := []RomanDigit{
		{1000, "M"},
		{900, "CM"},
		{500, "D"},
		{400, "CD"},
		{100, "C"},
		{90, "XC"},
		{50, "L"},
		{40, "XL"},
		{10, "X"},
		{9, "IX"},
		{5, "V"},
		{4, "IV"},
		{1, "I"},
	}
	result := ""
	num := number
	for _, rd := range romanNumerals {
		for num >= rd.value {
			result += rd.numeral
			num -= rd.value
		}
	}
	return result
}

func executeHashTableCommand(command string) {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return
	}
	switch parts[0] {
	case "HCREATE":
		if len(parts) >= 3 {
			name := parts[1]
			typStr := parts[2]
			var typ HashTableType
			if typStr == "CHAINING" {
				typ = CHAINING
			} else if typStr == "OPEN_ADDRESSING" {
				typ = OPEN_ADDRESSING
			} else {
				fmt.Println("Неизвестный тип. Используйте CHAINING или OPEN_ADDRESSING")
				return
			}
			if createHashTable(name, typ, INITIAL_CAPACITY) != nil {
				fmt.Printf("Хэш-таблица '%s' создана\n", name)
			}
		}
	case "HINSERT":
		if len(parts) >= 4 {
			name := parts[1]
			key := strings.Trim(parts[2], "\"")
			value := strings.Trim(parts[3], "\"")
			ht := findHashTable(name)
			if ht != nil {
				hashTableInsert(ht, key, value)
				fmt.Println("Успешно!")
			} else {
				fmt.Printf("Хэш-таблица '%s' не найдена\n", name)
			}
		}
	case "HGET":
		if len(parts) >= 3 {
			name := parts[1]
			key := strings.Trim(parts[2], "\"")
			ht := findHashTable(name)
			if ht != nil {
				if value, found := hashTableFind(ht, key); found {
					fmt.Printf("Найдено: %s\n", value)
				} else {
					fmt.Printf("Ключ '%s' не найден\n", key)
				}
			} else {
				fmt.Printf("Хэш-таблица '%s' не найдена\n", name)
			}
		}
	case "HREMOVE":
		if len(parts) >= 3 {
			name := parts[1]
			key := strings.Trim(parts[2], "\"")
			ht := findHashTable(name)
			if ht != nil {
				if hashTableRemove(ht, key) {
					fmt.Println("Успешно!")
				} else {
					fmt.Printf("Ключ '%s' не найден\n", key)
				}
			} else {
				fmt.Printf("Хэш-таблица '%s' не найдена\n", name)
			}
		}
	case "HPRINT":
		if len(parts) >= 2 {
			name := parts[1]
			ht := findHashTable(name)
			if ht != nil {
				hashTablePrint(ht)
			} else {
				fmt.Printf("Хэш-таблица '%s' не найдена\n", name)
			}
		}
	case "HDELETE":
		if len(parts) >= 2 {
			name := parts[1]
			removeHashTable(name)
		}
	case "HSIZE":
		if len(parts) >= 2 {
			name := parts[1]
			ht := findHashTable(name)
			if ht != nil {
				fmt.Printf("Размер: %d\n", hashTableSize(ht))
			} else {
				fmt.Printf("Хэш-таблица '%s' не найдена\n", name)
			}
		}
	case "HSAVE":
		if len(parts) >= 2 {
			filename := parts[1]
			saveHashTablesToFile(filename)
		}
	case "HLOAD":
		if len(parts) >= 2 {
			filename := parts[1]
			loadHashTablesFromFile(filename)
		}
	case "ROMAN":
		if len(parts) >= 2 {
			number, err := strconv.Atoi(parts[1])
			if err == nil {
				roman := convertToRoman(number)
				fmt.Printf("Число %d в римской системе: %s\n", number, roman)
			}
		}
	case "ROMAN_INSERT":
		if len(parts) >= 4 {
			name := parts[1]
			key := strings.Trim(parts[2], "\"")
			number, err := strconv.Atoi(parts[3])
			if err == nil {
				ht := findHashTable(name)
				if ht != nil {
					romanValue := convertToRoman(number)
					hashTableInsert(ht, key, romanValue)
					fmt.Printf("Успешно! Добавлено: %s -> %s\n", key, romanValue)
				} else {
					fmt.Printf("Хэш-таблица '%s' не найдена\n", name)
				}
			}
		}
	case "HELP":
		fmt.Println("Доступные команды:")
		fmt.Println(" HCREATE <name> CHAINING|OPEN_ADDRESSING")
		fmt.Println(" HINSERT <table> <key> <value>")
		fmt.Println(" HGET <table> <key>")
		fmt.Println(" HREMOVE <table> <key>")
		fmt.Println(" HPRINT <table>")
		fmt.Println(" HDELETE <table>")
		fmt.Println(" HSIZE <table>")
		fmt.Println(" HSAVE <filename>")
		fmt.Println(" HLOAD <filename>")
		fmt.Println(" ROMAN <number> - преобразовать число в римскую цифру")
		fmt.Println(" ROMAN_INSERT <table> <key> <number> - преобразовать и добавить в таблицу")
		fmt.Println(" HELP - показать справку")
		fmt.Println(" QUIT - выйти")
	default:
		fmt.Println("Неизвестная команда. Введите HELP для справки.")
	}
}

func main() {
	initHashTableSystem()
	fmt.Println("=== Система хэш-таблиц ===")
	fmt.Println("Введите команды (или 'quit' для выхода):")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("HASH> ")
		if !scanner.Scan() {
			break
		}
		command := strings.TrimSpace(scanner.Text())
		if command == "quit" || command == "exit" {
			break
		}
		executeHashTableCommand(command)
	}
}
